// The rotation being edited: an ordered list of inputs, a caret between them and,
// while a range is selected, the anchor the selection was started from.

/**
 * What the member on the field can do. A joint strike (星结合击) is there only while the
 * dummy's toughness gives the chance for one (see composer.js).
 */
export const ACTIONS = ['light', 'heavy', 'e', 'q', 'kibo', 'jointStrike'];

/** The key that types each action in the editor, F for a joint strike as in the game; switches are typed with 1–3. */
export const ACTION_KEYS = { light: 'J', heavy: 'K', e: 'E', q: 'Q', kibo: 'R', jointStrike: 'F' };

/** Most inputs one rotation may hold, switches included. The backend refuses longer ones. */
export const MAX_ACTIONS = 300;

export const isFull = (sequence) => sequence.items.length >= MAX_ACTIONS;

let counter = 0;
const uid = () => `a${Date.now().toString(36)}${(counter++).toString(36)}`;

export function makeInput(action, position) {
  return action === 'switch' ? { uid: uid(), action, position } : { uid: uid(), action };
}

/** A fresh input doing the same as `input`, for copies that sit beside their original. */
const twin = (input) => makeInput(input.action, input.position);

export function emptySequence() {
  return { items: [], caret: 0, anchor: null };
}

const clamp = (value, max) => Math.max(0, Math.min(max, value));

// ---------------------------------------------------------------- selection

/**
 * The selected range as {start, end} (end exclusive), or null. A selection runs from
 * `anchor`, where it was started, to the caret, which moves as it is extended.
 */
export function selection(sequence) {
  const { anchor, caret } = sequence;
  if (anchor == null || anchor === caret) return null;
  return anchor < caret ? { start: anchor, end: caret } : { start: caret, end: anchor };
}

/** Where the next input goes: the start of the selection, which it replaces, or the caret. */
export const insertionPoint = (sequence) => selection(sequence)?.start ?? sequence.caret;

/** Whether `count` more inputs fit, the selection they would replace counted as free. */
export function fits(sequence, count = 1) {
  const range = selection(sequence);
  return sequence.items.length - (range ? range.end - range.start : 0) + count <= MAX_ACTIONS;
}

/** Move the caret. `extend` keeps the anchor, so the selection grows or shrinks with it. */
export function moveCaret(sequence, caret, extend = false) {
  const next = clamp(caret, sequence.items.length);
  return { items: sequence.items, caret: next, anchor: extend ? (sequence.anchor ?? sequence.caret) : null };
}

/** Select from `anchor` to `caret`, in either order; an empty range only places the caret. */
export function select(sequence, anchor, caret) {
  const a = clamp(anchor, sequence.items.length);
  const c = clamp(caret, sequence.items.length);
  return { items: sequence.items, caret: c, anchor: a === c ? null : a };
}

export const selectAll = (sequence) => select(sequence, 0, sequence.items.length);

/** Drop the selection, leaving the caret at its start or its end. */
export function collapse(sequence, toEnd = true) {
  const range = selection(sequence);
  if (!range) return sequence.anchor == null ? sequence : { ...sequence, anchor: null };
  return { items: sequence.items, caret: toEnd ? range.end : range.start, anchor: null };
}

// ---------------------------------------------------------------- editing

/** Replace inputs `start` to `end` with `inputs`; the caret lands after them. */
function splice(sequence, start, end, inputs) {
  const items = [...sequence.items.slice(0, start), ...inputs, ...sequence.items.slice(end)];
  return { items, caret: start + inputs.length, anchor: null };
}

/** Insert at the caret, or in place of the selection; unchanged when it would not fit. */
export function insert(sequence, input) {
  if (!fits(sequence, 1)) return sequence;
  const range = selection(sequence) ?? { start: sequence.caret, end: sequence.caret };
  return splice(sequence, range.start, range.end, [input]);
}

export function removeAt(sequence, index) {
  if (index < 0 || index >= sequence.items.length) return sequence;
  const items = sequence.items.filter((_, i) => i !== index);
  const caret = sequence.caret > index ? sequence.caret - 1 : sequence.caret;
  return { items, caret: Math.min(caret, items.length), anchor: null };
}

/** Remove the selected inputs; unchanged when nothing is selected. */
export function removeSelection(sequence) {
  const range = selection(sequence);
  return range ? splice(sequence, range.start, range.end, []) : sequence;
}

export function move(sequence, from, to) {
  if (from === to || from < 0 || from >= sequence.items.length) return sequence;
  const items = [...sequence.items];
  const [item] = items.splice(from, 1);
  items.splice(Math.max(0, Math.min(items.length, to)), 0, item);
  return { items, caret: Math.min(sequence.caret, items.length), anchor: null };
}

// ---------------------------------------------------------------- blocks
//
// Copying, pasting, repeating and dragging move whole blocks of inputs. A block keeps
// who performs it: copied, it starts with a switch to the member performing its first
// input; placed, it leaves the members before and after it as they were. Typing and
// deleting stay literal, like keys pressed in the game.

/** Who is on the field when input `index` runs; `start` opens the battle. */
export function leadAt(items, index, start) {
  let lead = start;
  for (let i = 0; i < index && i < items.length; i++) if (items[i].action === 'switch') lead = items[i].position;
  return lead;
}

/**
 * The selection as a block: the selected inputs themselves, behind a new switch to the
 * member performing the first of them unless it is a switch already. Null when nothing
 * is selected.
 */
export function selectedBlock(sequence, start) {
  const range = selection(sequence);
  if (!range) return null;
  const block = sequence.items.slice(range.start, range.end);
  return block[0].action === 'switch' ? block : [makeInput('switch', leadAt(sequence.items, range.start, start)), ...block];
}

/**
 * Put a block at the caret, or in place of the selection, without changing who performs
 * the inputs around it:
 * - a leading switch to the member already on the field is left out;
 * - when the block would leave another member on the field for the inputs after it, a
 *   switch back follows it, unless the block ends with a switch of its own;
 * - a switch right after the block that it turns into a no-op (its member is already on
 *   the field) is removed.
 * Returns {sequence, start, count, glue}: where the block landed, how many inputs it
 * became and whether the last of them is the switch back added for what follows; or
 * null when the result would not fit.
 */
export function placeBlock(sequence, block, start) {
  const { items } = sequence;
  const range = selection(sequence) ?? { start: sequence.caret, end: sequence.caret };
  const before = leadAt(items, range.start, start);
  // Who performed the inputs after the block until now.
  const resume = leadAt(items, range.end, start);
  const inputs = [...block];
  while (inputs[0]?.action === 'switch' && inputs[0].position === before) inputs.shift();
  const lead = inputs.reduce((current, input) => (input.action === 'switch' ? input.position : current), before);
  const next = items[range.end];
  let end = range.end;
  let glue = false;
  if (next && next.action !== 'switch' && lead !== resume && inputs.length && inputs.at(-1).action !== 'switch') {
    inputs.push(makeInput('switch', resume));
    glue = true;
  } else if (next?.action === 'switch' && next.position === lead && next.position !== resume) {
    end += 1;
  }
  if (items.length - (end - range.start) + inputs.length > MAX_ACTIONS) return null;
  return { sequence: splice(sequence, range.start, end, inputs), start: range.start, count: inputs.length, glue };
}

/**
 * Select what `placeBlock` put in, so it can be moved on or repeated again. The switch
 * back added for what follows belongs to where the block landed and is left out: moved
 * again, the block gets the one its next place needs.
 */
const selectPlaced = ({ sequence, start, count, glue }) => ({ sequence: select(sequence, start, start + count - (glue ? 1 : 0)), start, count });

/**
 * Lift the selection out of the rotation for a move. A switch right after it that only
 * brought back the member before it, and so would now do nothing, goes with it.
 * Returns the rest and how many inputs were removed.
 */
function liftSelection(sequence, start) {
  const range = selection(sequence);
  const next = sequence.items[range.end];
  const before = leadAt(sequence.items, range.start, start);
  const stale = next?.action === 'switch' && next.position === before && next.position !== leadAt(sequence.items, range.end, start);
  const end = range.end + (stale ? 1 : 0);
  return { rest: splice(sequence, range.start, end, []), removed: end - range.start };
}

/**
 * Repeat the selection right after itself; the copy ends up selected. {count: 0} with
 * the rotation as it was when the copy adds nothing; null when nothing is selected or
 * the copy would not fit.
 */
export function repeatSelection(sequence, start) {
  const range = selection(sequence);
  const block = selectedBlock(sequence, start);
  if (!range || !block) return null;
  const placed = placeBlock({ ...sequence, caret: range.end, anchor: null }, block.map(twin), start);
  if (!placed) return null;
  return placed.count ? selectPlaced(placed) : { sequence, start: range.end, count: 0 };
}

/** Whether selected inputs dropped at caret position `to` would go anywhere: a copy may land at either edge. */
export function canDrop(sequence, to, copy = false) {
  const range = selection(sequence);
  return Boolean(range) && (copy ? to <= range.start || to >= range.end : to < range.start || to > range.end);
}

/**
 * Move the selection to `to`, a caret position in the rotation as it is, or copy it
 * there. Inputs that move keep their identity; the block leaves as `liftSelection` lifts
 * it, lands as `placeBlock` places it and ends up selected. Null when it would go
 * nowhere (see canDrop) or not fit.
 */
export function moveSelection(sequence, to, start, copy = false) {
  const range = selection(sequence);
  if (!canDrop(sequence, to, copy)) return null;
  const block = selectedBlock(sequence, start);
  let rest = sequence;
  let at = to;
  if (!copy) {
    const lifted = liftSelection(sequence, start);
    rest = lifted.rest;
    if (to > range.end) at -= lifted.removed;
  }
  const placed = placeBlock({ ...rest, caret: at, anchor: null }, copy ? block.map(twin) : block, start);
  return placed && placed.count ? selectPlaced(placed) : null;
}

// ---------------------------------------------------------------- saved forms

/** Rebuild from saved plain inputs ({action, position?}). */
export function fromSaved(saved) {
  const items = (saved ?? [])
    .filter((x) => x && (ACTIONS.includes(x.action) || (x.action === 'switch' && [0, 1, 2].includes(x.position))))
    .slice(0, MAX_ACTIONS)
    .map((x) => makeInput(x.action, x.position));
  return { items, caret: items.length, anchor: null };
}

/**
 * Point switch inputs at the positions their members moved to. `to[oldPosition]`
 * is the new position; inputs keep their identity so the editor does not redraw them.
 */
export function remapPositions(sequence, to) {
  let changed = false;
  const items = sequence.items.map((input) => {
    if (input.action !== 'switch' || to[input.position] == null || to[input.position] === input.position) return input;
    changed = true;
    return { ...input, position: to[input.position] };
  });
  return changed ? { ...sequence, items } : sequence;
}

export const toSaved = (sequence) => sequence.items.map(({ action, position }) => (action === 'switch' ? { action, position } : { action }));

const KEY_ACTIONS = Object.fromEntries(Object.entries(ACTION_KEYS).map(([action, key]) => [key, action]));
const KEYS_ONLY = new RegExp(`^[${Object.values(ACTION_KEYS).join('')}123]+$`);

/** Saved inputs written with the keys that type them, e.g. "2 K R E Q 3 J". */
export const toKeys = (saved) => saved.map((x) => (x.action === 'switch' ? String(x.position + 1) : ACTION_KEYS[x.action])).join(' ');

/**
 * Saved inputs read back from text written with the editor's keys (J K E Q R F, 1–3 to
 * switch), in either case and full or half width. Spaces, commas and arrows between them
 * are ignored; any other character means the text is not a rotation, and gives null.
 */
export function fromKeys(text) {
  if (typeof text !== 'string' || text.length > MAX_ACTIONS * 8) return null;
  const keys = text
    .normalize('NFKC')
    .toUpperCase()
    .replace(/[\s,;|/>→、。.\-]+/g, '');
  if (!KEYS_ONLY.test(keys)) return null;
  return [...keys].map((key) => (KEY_ACTIONS[key] ? { action: KEY_ACTIONS[key] } : { action: 'switch', position: Number(key) - 1 }));
}

/**
 * Who performs each input: the lead at that point. A switch belongs to the
 * member it switches to. `start` is the position that opens the battle.
 */
export function performers(items, start) {
  let current = start;
  return items.map((input) => {
    if (input.action === 'switch') current = input.position;
    return current;
  });
}

/** Split inputs into runs led by one member, for laying out the rotation. */
export function phrases(items, start) {
  const leads = performers(items, start);
  const out = [];
  items.forEach((input, index) => {
    const lead = leads[index];
    const last = out.at(-1);
    if (!last || input.action === 'switch' || last.position !== lead) out.push({ position: lead, opener: input.action === 'switch' ? index : null, indices: [index] });
    else last.indices.push(index);
  });
  return out;
}
