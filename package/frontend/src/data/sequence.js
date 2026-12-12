// The rotation being edited: an ordered list of inputs and a caret between them.
export const ACTIONS = ['light', 'heavy', 'e', 'q', 'kibo'];

/** Most inputs one rotation may hold, switches included. The backend refuses longer ones. */
export const MAX_ACTIONS = 100;

export const isFull = (sequence) => sequence.items.length >= MAX_ACTIONS;

let counter = 0;
const uid = () => `a${Date.now().toString(36)}${(counter++).toString(36)}`;

export function makeInput(action, position) {
  return action === 'switch' ? { uid: uid(), action, position } : { uid: uid(), action };
}

export function emptySequence() {
  return { items: [], caret: 0 };
}

export function insert(sequence, input) {
  if (isFull(sequence)) return sequence;
  const items = [...sequence.items];
  items.splice(sequence.caret, 0, input);
  return { items, caret: sequence.caret + 1 };
}

export function removeAt(sequence, index) {
  if (index < 0 || index >= sequence.items.length) return sequence;
  const items = sequence.items.filter((_, i) => i !== index);
  const caret = sequence.caret > index ? sequence.caret - 1 : sequence.caret;
  return { items, caret: Math.min(caret, items.length) };
}

export function moveCaret(sequence, caret) {
  return { ...sequence, caret: Math.max(0, Math.min(sequence.items.length, caret)) };
}

export function move(sequence, from, to) {
  if (from === to || from < 0 || from >= sequence.items.length) return sequence;
  const items = [...sequence.items];
  const [item] = items.splice(from, 1);
  items.splice(Math.max(0, Math.min(items.length, to)), 0, item);
  return { items, caret: Math.min(sequence.caret, items.length) };
}

/** Rebuild from saved plain inputs ({action, position?}). */
export function fromSaved(saved) {
  const items = (saved ?? [])
    .filter((x) => x && (ACTIONS.includes(x.action) || (x.action === 'switch' && [0, 1, 2].includes(x.position))))
    .slice(0, MAX_ACTIONS)
    .map((x) => makeInput(x.action, x.position));
  return { items, caret: items.length };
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
