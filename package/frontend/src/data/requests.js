// Turns the editable team and rotation into backend request bodies.
//
// The interface keeps three fixed positions; the backend numbers the filled ones
// 1..n in order. `positions[slot - 1]` maps a backend slot back to a position.
import { ITEM_SLOTS } from './catalog.js';
import { DEFAULT_QUALITY, filledPositions } from './team.js';

export function memberBuild(member) {
  const build = { id: member.id, level: member.level };
  // Tuning 0 and rank 0 are the backend's defaults and are left out, like the other defaults below.
  if (member.tuning) build.tuning = member.tuning;
  if (member.ascension) build.ascension = member.ascension;
  if (member.spirit) {
    build.spirit = { id: member.spirit.id, level: member.spirit.level };
    if (member.spirit.stars > 1) build.spirit.stars = member.spirit.stars;
  }
  if (member.kibo) {
    build.kibo = { id: member.kibo.id, level: member.kibo.level };
    if (member.kibo.sourceLevel) build.kibo.sourceLevel = member.kibo.sourceLevel;
    if (member.kibo.skillLevel) build.kibo.skillLevel = member.kibo.skillLevel;
    // The innate factor is always named, so a run never depends on which candidate the backend lists first.
    if (member.kibo.initial) build.kibo.initial = member.kibo.initial;
    if (member.kibo.flash) build.kibo.flash = member.kibo.flash;
    // Only the dimensions below SSS, the backend's default for any it is not given.
    if (member.kibo.potential) build.kibo.potential = { ...member.kibo.potential };
  }
  // Pieces exist only fully reinforced (+15 gold, +12 purple weapons); leaving
  // `level` out asks the backend for exactly that tier.
  const items = ITEM_SLOTS.map((slot) => member.items?.[slot]).filter(Boolean);
  if (items.length) {
    build.items = items.map((piece) => {
      const out = { id: piece.id };
      if (piece.quality && piece.quality !== DEFAULT_QUALITY) out.quality = piece.quality;
      if (piece.stars) out.stars = piece.stars;
      return out;
    });
  }
  return build;
}

/**
 * @returns {{body: object, positions: number[], invalid: {index: number, position: number}[]}}
 * `invalid` lists switch inputs that target an empty position; they are left out of the body.
 */
export function buildRequest(team, sequence) {
  const positions = filledPositions(team);
  const slotOf = Object.fromEntries(positions.map((position, i) => [position, i + 1]));
  const actions = [];
  const invalid = [];
  const indexMap = []; // request action index -> sequence index
  sequence.items.forEach((input, index) => {
    if (input.action === 'switch') {
      const slot = slotOf[input.position];
      if (!slot) {
        invalid.push({ index, position: input.position });
        return;
      }
      actions.push({ action: 'switch', slot });
    } else {
      actions.push({ action: input.action });
    }
    indexMap.push(index);
  });
  return {
    positions,
    invalid,
    indexMap,
    body: {
      team: positions.map((p) => memberBuild(team.slots[p])),
      target: { ...team.target },
      actions,
    },
  };
}

/** Stable identity of a request, used to tell whether a result is current. */
export const requestKey = (body) => JSON.stringify(body);

/** A short fingerprint of a request key (cyrb53), to store and match runs by. */
export function hashKey(key) {
  let h1 = 0xdeadbeef;
  let h2 = 0x41c6ce57;
  for (let i = 0; i < key.length; i++) {
    const ch = key.charCodeAt(i);
    h1 = Math.imul(h1 ^ ch, 2654435761);
    h2 = Math.imul(h2 ^ ch, 1597334677);
  }
  h1 = Math.imul(h1 ^ (h1 >>> 16), 2246822507) ^ Math.imul(h2 ^ (h2 >>> 13), 3266489909);
  h2 = Math.imul(h2 ^ (h2 >>> 16), 2246822507) ^ Math.imul(h1 ^ (h1 >>> 13), 3266489909);
  return (4294967296 * (2097151 & h2) + (h1 >>> 0)).toString(36);
}
