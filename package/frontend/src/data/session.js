// The working session: catalog, team, rotation, editor checks and the latest run.
// This module is the data layer's public face; the interface reads its state and
// calls the functions exported here, never the HTTP client directly.
import { createStore } from './store.js';
import { api } from './api.js';
import { buildCatalog } from './catalog.js';
import * as Team from './team.js';
import * as Seq from './sequence.js';
import { buildRequest, hashKey, requestKey } from './requests.js';
import { composerModel, readableReason } from './composer.js';
import { buildReplay } from './replay.js';
import { AXES, DEFAULT_AXIS } from './timeAxis.js';
import { sampleSequence, sampleTeam } from './presets.js';
import { loadSaved, saveLater } from './persist.js';
import { startUpdates } from './updates.js';
import * as Library from './library.js';
import * as Loadouts from './loadouts.js';
import * as Transfer from './transfer.js';

const UNDO_LIMIT = 200;
const PROBE_DELAY = 80;
const AUTORUN_DELAY = 420;

export const session = createStore({
  catalog: { status: 'loading', model: null, error: null },
  team: Team.emptyTeam(),
  sequence: Seq.emptySequence(),
  history: { past: [], future: [] },
  // The inputs last copied or cut in the editor, as saved inputs; kept for this page only.
  clipboard: null,
  composer: { status: 'idle', model: null, error: null },
  run: idleRun(0),
  // itemColumns: 1 or 2 columns in the equipment pickers; null leaves it to the screen.
  // timeAxis: the timeline every time is read on, 'dungeon' or 'global' (see timeAxis.js).
  // skillDetails / tuningDetails: whether the 角色 page opens every skill's and every tuning
  // node's description; both start folded.
  prefs: { autoRun: false, noticeSeen: false, itemColumns: null, timeAxis: DEFAULT_AXIS, skillDetails: false, tuningDetails: false },
  // Saved teams that would not load; the interface says the configuration has expired.
  loadFailures: 0,
});

/**
 * The result on screen. `snapshot` is what produced it ({team, sequence, hash, summary,
 * result}), kept so it can be saved after the editor moves on; `origin` is set when
 * the result was restored from the history or favorites rather than computed now. `cue`
 * is where a paused playhead should go when the result arrives, or null to stay put.
 */
function idleRun(id) {
  return { status: 'idle', replay: null, error: null, key: null, id, snapshot: null, origin: null, cue: null };
}

const patch = (part) => session.set((s) => ({ ...s, ...part }));

// While automatic calculation is on, the runs it records go into one history entry, kept
// up to date in place, so frequent edits do not fill the history. `autoEntry` names that
// entry ({id}, null until its first run is saved) and is kept with the session, so a reload
// goes on with the same entry. Turning automatic calculation off ends it; on starts anew.
let autoEntry = null;

// The rotation (its items) an added input produced. When automatic calculation runs that
// rotation, the result cues a paused playhead to the end of the run, where every input is done.
let addedItems = null;

// ---------------------------------------------------------------- requests

let lastRequest = { team: null, sequence: null, value: null };
/** The request for the current team and rotation (memoised by identity). */
export function currentRequest(state = session.get()) {
  if (lastRequest.team !== state.team || lastRequest.sequence !== state.sequence) {
    const value = buildRequest(state.team, state.sequence);
    value.key = requestKey(value.body);
    value.hash = hashKey(value.key);
    lastRequest = { team: state.team, sequence: state.sequence, value };
  }
  return lastRequest.value;
}

/** Whether the shown result was computed from a different team or rotation. */
export function isStale(state = session.get()) {
  return Boolean(state.run.replay) && state.run.key !== currentRequest(state).key;
}

// ---------------------------------------------------------------- lifecycle

export async function start() {
  Library.startLibrary();
  const saved = loadSaved();
  if (saved?.prefs) patch({ prefs: { ...session.get().prefs, ...saved.prefs } });
  if (session.get().prefs.autoRun) autoEntry = { id: typeof saved?.autoEntry === 'string' ? saved.autoEntry : null };
  patch({ catalog: { status: 'loading', model: null, error: null } });
  try {
    // Saved loadouts are read before the editor opens, so no character joins without theirs.
    const [raw] = await Promise.all([api.catalog(), Loadouts.startLoadouts()]);
    const model = buildCatalog(raw);
    patch({ catalog: { status: 'ready', model, error: null } });
    if (saved?.team) {
      const team = loadSavedTeam(saved.team, model);
      if (team) {
        const sequence = Seq.fromSaved(saved.sequence);
        patch({ team, sequence: { ...sequence, caret: Math.min(saved.caret ?? sequence.items.length, sequence.items.length) } });
        adoptLoadouts(team, model);
        changed({ persist: false });
      } else {
        // The editor starts empty, and saving it puts it in place of the expired team.
        patch({ team: Team.emptyTeam(), sequence: Seq.emptySequence() });
        changed();
      }
    } else {
      patch({ team: sampleTeam(model), sequence: sampleSequence() });
      adoptLoadouts(session.get().team, model);
      changed();
      // The sample shown on a first visit was not run by the user: keep it out of the history.
      compute({ record: false });
    }
    // After the first requests, so the release lookup never delays the editor.
    setTimeout(startUpdates, 1500);
  } catch (error) {
    patch({ catalog: { status: 'error', model: null, error } });
  }
}

/**
 * The one way the session takes back a team saved in this browser: the working team at
 * start-up, or a run's team from the history and favorites. Null when it no longer loads,
 * counted in `loadFailures`.
 */
function loadSavedTeam(saved, catalog) {
  const team = Team.loadTeam(saved, catalog);
  if (!team) countLoadFailure();
  return team;
}

const countLoadFailure = () => session.set((s) => ({ ...s, loadFailures: s.loadFailures + 1 }));

/**
 * Members who arrive with a whole team (the saved session, the sample, a restored run,
 * an imported file) become their character's saved loadout only where the character has
 * no usable one yet: they never replace a loadout the user configured.
 */
function adoptLoadouts(team, catalog) {
  if (!catalog) return;
  for (const member of team.slots) {
    const character = member && catalog.character[member.id];
    if (character && !Team.loadLoadout(Loadouts.recall(member.id), character, catalog)) Loadouts.remember(member);
  }
}

function persist() {
  const { team, sequence, prefs } = session.get();
  saveLater({ team, sequence: Seq.toSaved(sequence), caret: sequence.caret, prefs, ...(autoEntry?.id ? { autoEntry: autoEntry.id } : {}) });
}

let autoTimer = null;
function changed({ persist: save = true } = {}) {
  if (save) persist();
  scheduleProbe();
  if (session.get().prefs.autoRun) {
    clearTimeout(autoTimer);
    autoTimer = setTimeout(() => {
      if (isStale() || !session.get().run.replay) compute();
    }, AUTORUN_DELAY);
  }
}

// ---------------------------------------------------------------- probe

let probeTimer = null;
let probeController = null;

function scheduleProbe() {
  clearTimeout(probeTimer);
  probeTimer = setTimeout(probe, PROBE_DELAY);
}

async function probe() {
  const state = session.get();
  if (!state.catalog.model) return;
  probeController?.abort();
  if (Team.isTeamEmpty(state.team)) {
    patch({ composer: { status: 'empty', model: null, error: null } });
    return;
  }
  const request = currentRequest(state);
  const { sequence } = state;
  const invalid = new Set(request.invalid.map((x) => x.index));
  // Options are tried where the next input goes: the caret, or the start of the selection it replaces.
  const point = Seq.insertionPoint(sequence);
  let cursor = 0;
  for (let i = 0; i < point; i++) if (!invalid.has(i)) cursor++;
  const controller = new AbortController();
  probeController = controller;
  session.set((s) => ({ ...s, composer: { ...s.composer, status: 'pending' } }));
  try {
    const result = await api.probe({ ...request.body, cursor }, controller.signal);
    if (controller.signal.aborted) return;
    patch({ composer: { status: 'ready', model: composerModel(result, request, sequence), error: null } });
  } catch (error) {
    if (error?.name === 'AbortError') return;
    patch({ composer: { status: 'error', model: null, error: mapError(error, request) } });
  }
}

// ---------------------------------------------------------------- compute

let runController = null;

/**
 * Run the simulation for the current team and rotation; each finished run joins the history.
 * While automatic calculation is on, its runs share one history entry (see `autoEntry`), and
 * the run of a rotation that just had an input added cues a paused playhead to the end of the run.
 */
export async function compute({ record = true } = {}) {
  const state = session.get();
  const catalog = state.catalog.model;
  if (!catalog || Team.isTeamEmpty(state.team)) return;
  const request = currentRequest(state);
  if (request.invalid.length) {
    session.set((s) => ({ ...s, run: { ...s.run, status: 'error', error: { kind: 'invalidSlot', index: request.invalid[0].index, position: request.invalid[0].position } } }));
    return;
  }
  runController?.abort();
  const controller = new AbortController();
  runController = controller;
  const added = state.prefs.autoRun && addedItems === state.sequence.items;
  session.set((s) => ({ ...s, run: { ...s.run, status: 'running', error: null } }));
  try {
    const result = await api.simulate(request.body, controller.signal);
    if (controller.signal.aborted) return;
    const replay = buildReplay(result, { positions: request.positions, catalog, indexMap: request.indexMap, builds: request.body.team });
    const snapshot = { team: state.team, sequence: Seq.toSaved(state.sequence), hash: request.hash, summary: Library.summarize(state.team, request, result, catalog), result };
    // After every input, kibo moves included: what the step just added did to the dummy.
    const cue = added ? replay.duration : null;
    if (added) addedItems = null;
    session.set((s) => ({ ...s, run: { status: 'ready', replay, error: null, key: request.key, id: s.run.id + 1, snapshot, origin: null, cue } }));
    if (record) {
      const into = session.get().prefs.autoRun ? (autoEntry ??= { id: null }) : null;
      // Keep the entry automatic calculation writes to with the session, for a reload.
      Library.recordRun(snapshot, { into })
        .then((entry) => entry && into && into === autoEntry && persist())
        .catch(() => {});
    }
  } catch (error) {
    if (error?.name === 'AbortError') return;
    session.set((s) => ({ ...s, run: { ...s.run, status: 'error', error: mapError(error, request) } }));
  }
}

/** Server errors with the failing input or member translated to editor indices. */
function mapError(error, request) {
  const out = { kind: error?.offline ? 'offline' : 'server', message: readableReason(error?.reason ?? error?.message ?? String(error)) };
  if (error?.step != null) {
    out.kind = 'step';
    out.index = request.indexMap[error.step] ?? error.step;
  }
  if (error?.slot != null) {
    out.kind = 'member';
    out.position = request.positions[error.slot - 1] ?? null;
  }
  return out;
}

// ---------------------------------------------------------------- team

function editTeam(update) {
  const before = session.get().team;
  const team = update(before);
  if (team === before) return;
  patch({ team });
  // Every change to a member's loadout is saved for their character at once. Joining the
  // team is not a change: a character arrives with their saved loadout, or with nothing
  // set when it no longer loads, and that old record stays until something is set.
  for (const member of team.slots) {
    const was = member && before.slots.find((m) => m?.id === member.id);
    if (was && was !== member) Loadouts.remember(member);
  }
  changed();
}

/**
 * Rearrange the members (`order[newPosition] = oldPosition`). Switch inputs follow
 * their members, in the rotation and in its undo history alike.
 */
function reorder(order) {
  const state = session.get();
  const team = Team.reorderTeam(state.team, order);
  if (team === state.team) return;
  const to = Team.destinations(order);
  const remap = (sequence) => Seq.remapPositions(sequence, to);
  patch({ team, sequence: remap(state.sequence), history: { past: state.history.past.map(remap), future: state.history.future.map(remap) } });
  changed();
}

export const teamActions = {
  place: (position, characterId) => {
    const state = session.get();
    const catalog = state.catalog.model;
    const character = catalog?.character[characterId];
    if (!character) return;
    const current = state.team.slots.findIndex((m) => m?.id === characterId);
    // Picking a member who already has a position swaps the two, like dragging.
    if (current >= 0 && current !== position) reorder(Team.swapOrder(current, position));
    // A character comes back with the loadout they last had; without one that loads, with nothing set.
    else editTeam((team) => Team.placeCharacter(team, position, character, Team.loadLoadout(Loadouts.recall(characterId), character, catalog)));
  },
  /** Rearrange all three positions at once: `order[newPosition] = oldPosition`. */
  reorder,
  /** Move one member to another position, shifting the ones in between. */
  move: (from, to) => reorder(Team.moveOrder(from, to)),
  remove: (position) => editTeam((team) => Team.removeMember(team, position)),
  /** Clear everything set for a member, as if they had just joined; their saved loadout is cleared with it. */
  clearConfig: (position) =>
    editTeam((team) => {
      const character = session.get().catalog.model?.character[team.slots[position]?.id];
      return character ? Team.updateMember(team, position, () => Team.newMember(character)) : team;
    }),
  update: (position, update) => editTeam((team) => Team.updateMember(team, position, update)),
  setLevel: (position, level) => editTeam((team) => Team.updateMember(team, position, { level })),
  /** A member's rank (临阶, 0 to 12): it sets their skill levels and adds to their base stats. */
  setAscension: (position, rank) =>
    editTeam((team) => {
      const character = session.get().catalog.model?.character[team.slots[position]?.id];
      return character ? Team.updateMember(team, position, (m) => Team.setAscension(m, character, rank)) : team;
    }),
  /** A member's tuning (定弦, 0 to 6): each step adds the next of the character's tuning nodes. */
  setTuning: (position, tuning) =>
    editTeam((team) => {
      const character = session.get().catalog.model?.character[team.slots[position]?.id];
      return character ? Team.updateMember(team, position, (m) => Team.setTuning(m, character, tuning)) : team;
    }),
  setSpirit: (position, spiritId) =>
    editTeam((team) => {
      const spirit = spiritId && session.get().catalog.model?.spirit[spiritId];
      return Team.updateMember(team, position, (m) => ({ ...m, spirit: spirit ? Team.newSpirit(spirit) : null }));
    }),
  updateSpirit: (position, values) => editTeam((team) => Team.updateMember(team, position, (m) => (m.spirit ? { ...m, spirit: { ...m.spirit, ...values } } : m))),
  /** The equipped spirit's stars, 1 to its most. */
  setSpiritStars: (position, stars) =>
    editTeam((team) =>
      Team.updateMember(team, position, (m) => {
        const spirit = m.spirit && session.get().catalog.model?.spirit[m.spirit.id];
        const next = spirit ? Team.setSpiritStars(m.spirit, spirit, stars) : m.spirit;
        return next === m.spirit ? m : { ...m, spirit: next };
      }),
    ),
  setKibo: (position, kiboId) =>
    editTeam((team) => {
      const kibo = kiboId && session.get().catalog.model?.kiboById[kiboId];
      return Team.updateMember(team, position, (m) => ({ ...m, kibo: kibo ? Team.newKibo(kibo) : null }));
    }),
  updateKibo: (position, values) => editTeam((team) => Team.updateMember(team, position, (m) => (m.kibo ? { ...m, kibo: { ...m.kibo, ...values } } : m))),
  /** The equipped kibo's factor in a slot: 'initial' (one of its innate candidates) or 'flash' (one of its flash candidates, or null). */
  setKiboFactor: (position, slot, factorId) =>
    editTeam((team) =>
      Team.updateMember(team, position, (m) => {
        const kibo = m.kibo && session.get().catalog.model?.kiboById[m.kibo.id];
        const next = kibo ? Team.setKiboFactor(m.kibo, kibo, slot, factorId) : m.kibo;
        return next === m.kibo ? m : { ...m, kibo: next };
      }),
    ),
  /** One dimension of the equipped kibo's potential (潜能: hp, attack, defense, breakPower, overlimit or critRate), F to SSS. */
  setKiboPotential: (position, field, grade) =>
    editTeam((team) =>
      Team.updateMember(team, position, (m) => {
        const catalog = session.get().catalog.model;
        const next = m.kibo && catalog ? Team.setKiboPotential(m.kibo, field, grade, catalog) : m.kibo;
        return next === m.kibo ? m : { ...m, kibo: next };
      }),
    ),
  /** The equipped kibo back at SSS in every dimension of its potential. */
  resetKiboPotential: (position) =>
    editTeam((team) =>
      Team.updateMember(team, position, (m) => {
        const next = m.kibo ? Team.resetKiboPotential(m.kibo) : m.kibo;
        return next === m.kibo ? m : { ...m, kibo: next };
      }),
    ),
  setItem: (position, slot, itemId) =>
    editTeam((team) => {
      const item = itemId && session.get().catalog.model?.item[itemId];
      return Team.updateMember(team, position, (m) => Team.setItem(m, slot, item ? Team.newItem(item, m.items[slot]) : null));
    }),
  updateItem: (position, slot, values) =>
    editTeam((team) =>
      Team.updateMember(team, position, (m) => {
        const piece = m.items[slot];
        return piece ? Team.setItem(m, slot, Team.tuneItem(piece, session.get().catalog.model?.item[piece.id], values)) : m;
      }),
    ),
  setTarget: (values) => editTeam((team) => Team.setTarget(team, values)),
  /** The dummy's own HP, defense or toughness; null goes back to the value of its level. */
  setTargetStat: (stat, value) => editTeam((team) => Team.setTargetStat(team, stat, value, session.get().catalog.model)),
  loadSample: () => {
    patch({ team: sampleTeam(session.get().catalog.model), sequence: sampleSequence(), history: { past: [], future: [] } });
    adoptLoadouts(session.get().team, session.get().catalog.model);
    changed();
    compute();
  },
  clear: () => {
    runController?.abort();
    session.set((s) => ({
      ...s,
      team: Team.emptyTeam(),
      sequence: Seq.emptySequence(),
      history: { past: [], future: [] },
      run: idleRun(s.run.id),
    }));
    changed();
  },
};

// ---------------------------------------------------------------- rotation

/**
 * Apply an edit as one undo step; returns the edited sequence, or null when nothing changed.
 * `adds` marks an edit that puts new inputs in (typed, pasted, repeated or copied).
 */
function editSequence(update, { adds = false } = {}) {
  const state = session.get();
  const sequence = update(state.sequence);
  if (sequence === state.sequence) return null;
  if (adds) addedItems = sequence.items;
  patch({ sequence, history: { past: [...state.history.past, state.sequence].slice(-UNDO_LIMIT), future: [] } });
  changed();
  return sequence;
}

/** Move the caret or the selection. Not an undo step; the editor is checked again only where the next input goes moved. */
function placeCaret(next) {
  const before = session.get().sequence;
  if (next.caret === before.caret && (next.anchor ?? null) === (before.anchor ?? null)) return;
  patch({ sequence: next });
  if (next.caret !== before.caret) persist();
  if (Seq.insertionPoint(next) !== Seq.insertionPoint(before)) scheduleProbe();
}

/** The position that opens the battle: the first filled one. */
const opener = (state = session.get()) => Team.filledPositions(state.team)[0] ?? 0;

/** Undo `edited` if it is still the latest edit, so an undo offered after it never takes back a later one. */
function undoOf(edited) {
  return () => {
    if (session.get().sequence === edited) sequenceActions.undo();
  };
}

/** Remove the selection: {count, undo}, or null when nothing is selected. */
function removeSelection() {
  const range = Seq.selection(session.get().sequence);
  if (!range) return null;
  const edited = editSequence(Seq.removeSelection);
  return { count: range.end - range.start, undo: undoOf(edited) };
}

export const sequenceActions = {
  /**
   * Type one input at the caret, in place of the selection if there is one; false when
   * the rotation has no room. A switch to the member whose switch comes next steps past it.
   */
  insert: (action, position) => {
    const sequence = session.get().sequence;
    if (!Seq.fits(sequence, 1)) return false;
    const next = sequence.items[sequence.caret];
    if (action === 'switch' && !Seq.selection(sequence) && next?.action === 'switch' && next.position === position) {
      placeCaret(Seq.moveCaret(sequence, sequence.caret + 1));
      return true;
    }
    editSequence((seq) => Seq.insert(seq, Seq.makeInput(action, position)), { adds: true });
    return true;
  },
  /** Backspace: the selection ({count, undo}, as removeSelection), or else the input before the caret (null). */
  removeBefore: () => {
    const removed = removeSelection();
    if (!removed) editSequence((seq) => (seq.caret > 0 ? Seq.removeAt(seq, seq.caret - 1) : seq));
    return removed;
  },
  /** Delete: the selection ({count, undo}), or else the input after the caret (null). */
  removeAfter: () => {
    const removed = removeSelection();
    if (!removed) editSequence((seq) => Seq.removeAt(seq, seq.caret));
    return removed;
  },
  removeAt: (index) => editSequence((seq) => Seq.removeAt(seq, index)),
  removeSelection,
  move: (from, to) => editSequence((seq) => Seq.move(seq, from, to)),
  clear: () => editSequence((seq) => (seq.items.length ? Seq.emptySequence() : seq)),
  /** Place the caret; `extend` moves the selected end instead, from where the selection started. */
  setCaret: (caret, { extend = false } = {}) => placeCaret(Seq.moveCaret(session.get().sequence, caret, extend)),
  /** Select from `anchor` to `caret`. */
  select: (anchor, caret) => placeCaret(Seq.select(session.get().sequence, anchor, caret)),
  selectAll: () => placeCaret(Seq.selectAll(session.get().sequence)),
  /** Drop the selection, leaving the caret at its end (or its start). */
  collapse: (toEnd = true) => placeCaret(Seq.collapse(session.get().sequence, toEnd)),
  /**
   * Keep the selection for pasting: {count, text}, with `text` the inputs written as the
   * keys that type them, or null when nothing is selected. A copy that does not start
   * with a switch is kept behind one to the member performing it.
   */
  copy: () => {
    const state = session.get();
    const range = Seq.selection(state.sequence);
    const block = Seq.selectedBlock(state.sequence, opener(state));
    if (!range || !block) return null;
    const saved = Seq.toSaved({ items: block });
    patch({ clipboard: saved });
    return { count: range.end - range.start, text: Seq.toKeys(saved) };
  },
  /** Copy the selection, then remove it: {count, text}, or null when nothing is selected. */
  cut: () => {
    const copied = sequenceActions.copy();
    if (copied) editSequence(Seq.removeSelection);
    return copied;
  },
  /**
   * Put saved inputs ({action, position?}) at the caret, or in place of the selection; the
   * last copy when `saved` is left out. A pasted block keeps who performs the inputs around
   * it (see Seq.placeBlock). Returns {count} or {refused: 'empty' | 'full'}.
   */
  paste: (saved) => {
    const state = session.get();
    const source = saved ?? state.clipboard;
    if (!source?.length) return { refused: 'empty' };
    const placed = Seq.placeBlock(state.sequence, source.map((x) => Seq.makeInput(x.action, x.position)), opener(state));
    if (!placed) return { refused: 'full' };
    if (placed.count || Seq.selection(state.sequence)) editSequence(() => placed.sequence, { adds: placed.count > 0 });
    return { count: placed.count };
  },
  /** Repeat the selection right after itself and select the copy: {count}, or {refused: 'empty' | 'full'}. */
  repeat: () => {
    const state = session.get();
    if (!Seq.selection(state.sequence)) return { refused: 'empty' };
    const repeated = Seq.repeatSelection(state.sequence, opener(state));
    if (!repeated) return { refused: 'full' };
    if (repeated.count) editSequence(() => repeated.sequence, { adds: true });
    return { count: repeated.count };
  },
  /** Move the selection to caret position `to`, or copy it there; it stays selected. False when nothing moved. */
  moveSelection: (to, { copy = false } = {}) => {
    const state = session.get();
    const moved = Seq.moveSelection(state.sequence, to, opener(state), copy);
    if (moved) editSequence(() => moved.sequence, { adds: copy });
    return Boolean(moved);
  },
  undo: () => {
    const { history, sequence } = session.get();
    if (!history.past.length) return;
    patch({ sequence: history.past.at(-1), history: { past: history.past.slice(0, -1), future: [sequence, ...history.future] } });
    changed();
  },
  redo: () => {
    const { history, sequence } = session.get();
    if (!history.future.length) return;
    patch({ sequence: history.future[0], history: { past: [...history.past, sequence], future: history.future.slice(1) } });
    changed();
  },
};

// ---------------------------------------------------------------- preferences

export const prefActions = {
  setAutoRun: (autoRun) => {
    if (autoRun === session.get().prefs.autoRun) return;
    // Each time it is turned on, automatic calculation starts a history entry of its own.
    autoEntry = autoRun ? { id: null } : null;
    session.set((s) => ({ ...s, prefs: { ...s.prefs, autoRun } }));
    persist();
    if (autoRun && (isStale() || !session.get().run.replay)) compute();
  },
  markNoticeSeen: () => {
    session.set((s) => ({ ...s, prefs: { ...s.prefs, noticeSeen: true } }));
    persist();
  },
  /** Lay the equipment pickers out in 1 or 2 columns from now on. */
  setItemColumns: (itemColumns) => {
    session.set((s) => ({ ...s, prefs: { ...s.prefs, itemColumns } }));
    persist();
  },
  /** Read every time on the dungeon or the global timeline from now on. */
  setTimeAxis: (timeAxis) => {
    if (!AXES.includes(timeAxis)) return;
    session.set((s) => ({ ...s, prefs: { ...s.prefs, timeAxis } }));
    persist();
  },
  /** Open (true) or fold every skill description on the 角色 page from now on. */
  setSkillDetails: (open) => {
    session.set((s) => ({ ...s, prefs: { ...s.prefs, skillDetails: Boolean(open) } }));
    persist();
  },
  /** Open (true) or fold every tuning node's description from now on. */
  setTuningDetails: (open) => {
    session.set((s) => ({ ...s, prefs: { ...s.prefs, tuningDetails: Boolean(open) } }));
    persist();
  },
};

// ---------------------------------------------------------------- team files

/**
 * Put the team and rotation of a team file in the editor. Resolves to {undo}, a function
 * that brings back the editor as it was, or to {failure}: 'unreadable' when the file is
 * not a team file, 'expired' when what it holds no longer loads (counted in
 * `loadFailures`, like every saved team that does not load).
 */
async function importTeam(file) {
  const catalog = session.get().catalog.model;
  const data = catalog ? await Transfer.readTeamFile(file) : null;
  if (!data) return { failure: 'unreadable' };
  const loaded = Transfer.loadTeamFile(data, catalog);
  if (!loaded) {
    countLoadFailure();
    return { failure: 'expired' };
  }
  const before = session.get();
  patch({ team: loaded.team, sequence: loaded.sequence, history: { past: [], future: [] } });
  adoptLoadouts(loaded.team, catalog);
  changed();
  return {
    undo: () => {
      patch({ team: before.team, sequence: before.sequence, history: before.history });
      changed();
    },
  };
}

export const transferActions = {
  /** The working team and rotation as a team file ({name, text}), or null while the team is empty. */
  exportTeam: () => {
    const { team, sequence, catalog } = session.get();
    return catalog.model && !Team.isTeamEmpty(team) ? Transfer.teamFile(team, sequence, catalog.model) : null;
  },
  importTeam,
};

// ---------------------------------------------------------------- history and favorites

/**
 * Bring back a saved run: its team, its rotation and its result, without asking the
 * server again. Resolves to {undo}, a function that returns to what was there before,
 * or to {failure}: 'gone' when the entry or its result is no longer saved, 'expired'
 * when its team no longer loads, or 'migration' if an older entry could not be upgraded.
 */
async function restore(kind, id) {
  const catalog = session.get().catalog.model;
  const loaded = catalog && (await Library.loadEntry(kind, id, catalog));
  if (!loaded) return { failure: 'gone' };
  if (loaded.failure) return loaded;
  const { entry, result } = loaded;
  const team = loadSavedTeam(entry.team, catalog);
  if (!team) return { failure: 'expired' };
  const sequence = Seq.fromSaved(entry.sequence);
  const request = buildRequest(team, sequence);
  const replay = buildReplay(result, { positions: request.positions, catalog, indexMap: request.indexMap, builds: request.body.team });
  const before = session.get();
  runController?.abort();
  session.set((s) => ({
    ...s,
    team,
    sequence,
    history: { past: [], future: [] },
    run: {
      status: 'ready',
      replay,
      error: null,
      key: requestKey(request.body),
      id: s.run.id + 1,
      snapshot: { team, sequence: entry.sequence, hash: entry.hash, summary: entry.summary, result },
      origin: { kind, id, savedAt: entry.savedAt, name: entry.name ?? null },
    },
  }));
  adoptLoadouts(team, catalog);
  changed();
  return {
    undo: () => {
      runController?.abort();
      const run = before.run.status === 'running' ? { ...before.run, status: before.run.replay ? 'ready' : 'idle' } : before.run;
      // The result comes back where the playhead is; its cue was for when it first arrived.
      session.set((s) => ({ ...s, team: before.team, sequence: before.sequence, history: before.history, run: { ...run, id: s.run.id + 1, cue: null } }));
      changed();
    },
  };
}

export const libraryActions = {
  restore,
  /** Remove one entry; resolves to an undo function, or null. */
  remove: Library.removeEntry,
  clearHistory: Library.clearHistory,
  rename: Library.renameFavorite,
  /** Keep the run on screen as a favorite (it stays saved after the editor changes). */
  favoriteRun: () => {
    const { snapshot } = session.get().run;
    return snapshot ? Library.addFavorite(snapshot) : Promise.resolve(null);
  },
  /** Remove the run on screen from the favorites; resolves to an undo function, or null. */
  unfavoriteRun: () => {
    const { snapshot } = session.get().run;
    return snapshot ? Library.removeFavoritesOf(snapshot.hash) : Promise.resolve(null);
  },
  /** Add a history entry to the favorites, or take it out; resolves to an undo function when it was removed. */
  toggleFavorite: async (historyId) => {
    const entry = Library.library.get().history.find((e) => e.id === historyId);
    if (!entry) return null;
    if (Library.favoriteFor(entry.hash)) return Library.removeFavoritesOf(entry.hash);
    const favorite = await Library.favoriteHistoryEntry(historyId, undefined, session.get().catalog.model);
    return favorite?.failure ? favorite : null;
  },
};
