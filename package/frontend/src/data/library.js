// Team history and favorites. Every simulation the user runs is recorded with its
// team, rotation and complete result, so it comes back exactly as it was computed;
// a favorite is a run kept under a name. Both live only in this browser (db.js).
// The lists hold light entries; a result is read from the database when restored.
import { createStore } from './store.js';
import { indexedStorage, memoryStorage } from './db.js';
import { migrateEntry, TEAM_VERSION } from './migrations/index.js';

/** Runs the history keeps; past this the oldest are dropped. Favorites are kept until removed. */
export const HISTORY_LIMIT = 100;
/** Longest favorite name, in characters. */
export const NAME_LIMIT = 40;

const KINDS = ['history', 'favorites'];
const SCHEMA = 1;

/**
 * `history` and `favorites` are entries, newest first:
 * {id, version, savedAt, hash, team, sequence, summary, name?}. `failures` counts writes the
 * browser refused (full or blocked storage), for the interface to report.
 */
export const library = createStore({ status: 'loading', persistent: false, failures: 0, history: [], favorites: [] });

let storage = null;
let opening = null;
let channel = null;
let queue = Promise.resolve();

const newest = (a, b) => b.savedAt - a.savedAt;
const valid = (entry) => entry?.schema === SCHEMA && typeof entry.id === 'string' && entry.team && Array.isArray(entry.sequence) && entry.summary;

let counter = 0;
const newId = (kind) => `${kind[0]}${Date.now().toString(36)}${(counter++).toString(36)}${Math.random().toString(36).slice(2, 6)}`;

/** Open the browser database once; `storage` replaces it (tests). Falls back to this page's memory. */
export function startLibrary({ storage: given } = {}) {
  if (opening && !given) return opening;
  opening = (async () => {
    try {
      storage = given ?? (await indexedStorage());
    } catch (error) {
      console.warn('History and favorites will last only while this page is open:', error);
      storage = memoryStorage();
    }
    if (await reload()) await dropOrphans();
    if (storage.persistent) listen();
  })();
  return opening;
}

async function reload() {
  const [history, favorites] = await Promise.all(KINDS.map((kind) => storage.list(kind).catch(() => [])));
  // Older installations can already have more than the new limit. Prune results too.
  const sorted = history.filter(valid).sort(newest);
  const overflow = sorted.splice(HISTORY_LIMIT);
  const saved = !overflow.length || (await write(overflow.flatMap((entry) => removal('history', entry.id))));
  library.set((s) => ({
    ...s,
    status: 'ready',
    persistent: storage.persistent,
    history: sorted,
    favorites: favorites.filter(valid).sort(newest),
  }));
  return saved;
}

// Results whose entry is gone, e.g. cleared in another tab mid-write.
async function dropOrphans() {
  try {
    const { history, favorites } = library.get();
    const live = new Set([...history, ...favorites].map((entry) => entry.id));
    const orphans = (await storage.keys('results')).filter((id) => !live.has(id));
    if (orphans.length) await storage.apply(orphans.map((id) => ({ store: 'results', remove: id })));
  } catch {
    /* tidy-up only */
  }
}

// Other tabs of the calculator share the database: each change tells them to re-read it.
function listen() {
  if (channel || typeof BroadcastChannel !== 'function') return;
  channel = new BroadcastChannel('maple.library');
  channel.onmessage = () => {
    serial(reload).catch(() => {});
  };
}

/** Run library operations one at a time, each on the lists the previous one left. */
function serial(task) {
  const run = queue.then(() => startLibrary()).then(task);
  queue = run.catch(() => {});
  return run;
}

async function write(changes) {
  try {
    await storage.apply(changes);
  } catch (error) {
    console.warn('The browser did not save history or favorites:', error);
    library.set((s) => ({ ...s, failures: s.failures + 1 }));
    return false;
  }
  channel?.postMessage('changed');
  return true;
}

/** Publish the new lists only after all their changes have been saved together. */
async function commit(changes, update) {
  if (!(await write(changes))) return false;
  library.set((s) => ({ ...s, ...update(s) }));
  return true;
}

const entryChanges = (kind, entry, result) => [{ store: kind, put: entry }, ...(result ? [{ store: 'results', put: { id: entry.id, result } }] : [])];
const removal = (kind, id) => [{ store: kind, remove: id }, { store: 'results', remove: id }];

function makeEntry(kind, run, extra = {}) {
  return { schema: SCHEMA, version: TEAM_VERSION, id: newId(kind), savedAt: Date.now(), hash: run.hash, team: run.team, sequence: run.sequence, summary: run.summary, ...extra };
}

/**
 * What the lists show about a run: totals and each member's share. Names are kept
 * so an entry still reads correctly if the catalog later drops a character.
 */
export function summarize(team, request, result, catalog) {
  return {
    total: result.totalDamage,
    dps: result.dps,
    duration: result.durationMs,
    dungeonDuration: result.dungeonDurationMs ?? result.durationMs,
    actions: request.body.actions.length,
    target: { ...team.target },
    members: request.positions.map((position, i) => {
      const id = team.slots[position]?.id ?? null;
      return { position, id, name: catalog.character[id]?.name ?? id ?? '', damage: result.team[i]?.damage ?? 0 };
    }),
  };
}

export const defaultName = (summary) => summary.members.map((member) => member.name).join(' · ');

/** How long a listed run lasted on a timeline ('dungeon' or 'global'). Runs saved before time stops last as long on both. */
export const summaryDuration = (summary, axis) => (axis === 'dungeon' ? (summary.dungeonDuration ?? summary.duration) : summary.duration);

const cleanName = (name) => [...String(name ?? '').trim().replace(/\s+/g, ' ')].slice(0, NAME_LIMIT).join('');

/**
 * Record a finished run: {team, sequence, hash, summary, result}. A run of the same
 * team and rotation replaces its earlier entry, so each appears once, at its latest time.
 *
 * `into` ({id}) gathers runs in one entry, as automatic calculation does while it stays
 * on: the entry it names is written over in place, at the new time. Until it names one
 * (or once that entry is removed) the run is added as a new entry, which it then names.
 * Resolves to the entry, or null when the browser would not save it.
 */
export function recordRun(run, { into = null } = {}) {
  return serial(async () => {
    const kept = into?.id ? library.get().history.find((entry) => entry.id === into.id) : null;
    const entry = makeEntry('history', run, kept ? { id: kept.id } : {});
    if (!(await insertHistory([{ entry, result: run.result }]))) return null;
    if (into) into.id = entry.id;
    return entry;
  });
}

// Undo may be putting an old record into a list that filled up since it was removed.
function insertHistory(records) {
  const existing = library.get().history;
  const added = records.map(({ entry }) => entry);
  const hashes = new Set(added.map((entry) => entry.hash));
  const ids = new Set(added.map((entry) => entry.id));
  const history = [...added, ...existing.filter((entry) => !hashes.has(entry.hash) && !ids.has(entry.id))].sort(newest).slice(0, HISTORY_LIMIT);
  const keep = new Set(history.map((entry) => entry.id));
  const changes = existing.filter((entry) => !keep.has(entry.id)).flatMap((entry) => removal('history', entry.id));
  for (const { entry, result } of records) if (keep.has(entry.id)) changes.push(...entryChanges('history', entry, result));
  return commit(changes, () => ({ history }));
}

// A history run and its bookmarked copy are linked by hash. When the request changes,
// keep identical copies linked without touching unrelated entries or either replay.
function saveMigration(kind, entry, next) {
  const lists = library.get();
  const changes = [{ store: kind, put: next }];
  const updated = { [kind]: lists[kind].map((e) => (e === entry ? next : e)) };
  if (entry.hash && entry.hash !== next.hash) {
    const other = kind === 'history' ? 'favorites' : 'history';
    const copy = lists[other].find((e) => e.hash === entry.hash && e.version === entry.version);
    if (copy && JSON.stringify(copy.team) === JSON.stringify(entry.team) && JSON.stringify(copy.sequence) === JSON.stringify(entry.sequence)) {
      const linked = { ...copy, version: next.version, hash: next.hash, team: next.team, sequence: next.sequence };
      changes.push({ store: other, put: linked });
      updated[other] = lists[other].map((e) => (e === copy ? linked : e));
    }
  }
  return commit(changes, () => updated);
}

/** Migrate on demand, serialized with deletes and renames. The saved replay is never rewritten. */
export function loadEntry(kind, id, catalog) {
  return serial(async () => {
    const entry = library.get()[kind].find((e) => e.id === id);
    if (!entry) return null;
    const result = await storage.result(id).catch(() => null);
    if (!result) return null;
    if (entry.version === TEAM_VERSION) return { entry, result };
    try {
      const next = migrateEntry(entry, catalog);
      const saved = await saveMigration(kind, entry, next);
      return saved ? { entry: next, result } : { failure: 'migration' };
    } catch (error) {
      console.warn('Could not migrate the saved team:', error);
      return { failure: 'migration' };
    }
  });
}

export const favoriteFor = (hash) => (hash ? (library.get().favorites.find((f) => f.hash === hash) ?? null) : null);

/** Keep a run ({team, sequence, hash, summary, result}) as a favorite; the same run is kept once. */
export function addFavorite(run, name) {
  return serial(async () => {
    const existing = favoriteFor(run.hash);
    if (existing) return existing;
    const entry = makeEntry('favorites', run, { name: cleanName(name) || defaultName(run.summary) });
    return (await commit(entryChanges('favorites', entry, run.result), (s) => ({ favorites: [entry, ...s.favorites] }))) ? entry : null;
  });
}

/** Favorite a history entry, reading its result from the database. */
export async function favoriteHistoryEntry(id, name, catalog) {
  const loaded = await loadEntry('history', id, catalog);
  if (loaded?.failure) return loaded;
  return loaded ? addFavorite({ ...loaded.entry, result: loaded.result }, name) : null;
}

/** Remove entries; resolves to a function that puts them back, or null if nothing was removed. */
function removeWhere(kind, match) {
  return serial(async () => {
    const entries = library.get()[kind].filter(match);
    if (!entries.length) return null;
    const records = await Promise.all(entries.map(async (entry) => ({ entry, result: await storage.result(entry.id).catch(() => null) })));
    const gone = new Set(entries.map((e) => e.id));
    const ok = await commit(
      entries.flatMap((e) => removal(kind, e.id)),
      (s) => ({ [kind]: s[kind].filter((e) => !gone.has(e.id)) }),
    );
    return ok ? () => putBack(kind, records) : null;
  });
}

export const removeEntry = (kind, id) => removeWhere(kind, (e) => e.id === id);
export const removeFavoritesOf = (hash) => removeWhere('favorites', (e) => e.hash === hash);

// Undo for a removal. An entry whose run was saved again in the meantime stays out.
function putBack(kind, records) {
  return serial(async () => {
    const taken = new Set(library.get()[kind].map((e) => e.hash));
    const back = records.filter(({ entry, result }) => result && !taken.has(entry.hash));
    if (!back.length) return;
    if (kind === 'history') return insertHistory(back);
    await commit(
      back.flatMap(({ entry, result }) => entryChanges(kind, entry, result)),
      (s) => ({ [kind]: [...s[kind], ...back.map((r) => r.entry)].sort(newest) }),
    );
  });
}

export function clearHistory() {
  return serial(async () => {
    const ids = library.get().history.map((e) => e.id);
    if (!ids.length) return;
    await commit([{ store: 'history', clear: true }, ...ids.map((id) => ({ store: 'results', remove: id }))], () => ({ history: [] }));
  });
}

/** Rename a favorite; an empty name brings back the member names. */
export function renameFavorite(id, name) {
  return serial(async () => {
    const entry = library.get().favorites.find((e) => e.id === id);
    if (!entry) return;
    const next = { ...entry, name: cleanName(name) || defaultName(entry.summary) };
    if (next.name === entry.name) return;
    await commit([{ store: 'favorites', put: next }], (s) => ({ favorites: s.favorites.map((e) => (e.id === id ? next : e)) }));
  });
}
