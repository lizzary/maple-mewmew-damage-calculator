// Team builds: three fixed positions, a target, and pure update helpers.
import { ITEM_SLOTS, combinedAffixes, qualityFactor } from './catalog.js';

const noItems = () => Object.fromEntries(ITEM_SLOTS.map((slot) => [slot, null]));

export const POSITIONS = [0, 1, 2];
export const DEFAULT_LEVEL = 90;
export const DEFAULT_QUALITY = '传奇';

/** Levels the training dummy can be set to, the same tiers characters use. */
export const TARGET_LEVELS = [1, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100];
export const DEFAULT_TARGET_LEVEL = 90;

/** The nearest allowed dummy level; halfway values round up (85 -> 90). */
export function snapTargetLevel(level) {
  const n = Number(level);
  if (!Number.isFinite(n)) return DEFAULT_TARGET_LEVEL;
  return TARGET_LEVELS.reduce((best, tier) => {
    const d = Math.abs(tier - n) - Math.abs(best - n);
    return d < 0 || (d === 0 && tier > best) ? tier : best;
  });
}

export function emptyTeam() {
  return {
    slots: [null, null, null],
    target: { level: DEFAULT_TARGET_LEVEL, hpMode: 'finite', toughnessMode: 'finite' },
  };
}

const preferredLevel = (levels) => (levels?.includes(DEFAULT_LEVEL) ? DEFAULT_LEVEL : (levels?.at(-1) ?? 1));

export function newMember(character) {
  return {
    id: character.id,
    level: preferredLevel(character.levels),
    skills: {},
    spirit: null,
    kibo: null,
    items: noItems(),
  };
}

export function newSpirit(spirit) {
  return { id: spirit.id, level: preferredLevel(spirit.levels) };
}

export function newKibo(kibo) {
  return { id: kibo.id, level: preferredLevel(kibo.levels), sourceLevel: 0, skillLevel: null };
}

/**
 * A piece for a slot. Replacing a piece keeps its quality and stars, with the
 * stars capped to what the new item reaches (purple weapons stop at 3).
 */
export function newItem(item, previous = null) {
  return { id: item.id, quality: previous?.quality ?? DEFAULT_QUALITY, stars: Math.min(previous?.stars ?? 0, item.maxStars) };
}

/** A piece with new quality or stars, kept within the item's star range. */
export function tuneItem(piece, item, values) {
  const next = { ...piece, ...values };
  if (item) next.stars = Math.max(0, Math.min(item.maxStars, next.stars ?? 0));
  return next;
}

const withSlots = (team, update) => ({ ...team, slots: update([...team.slots]) });

/** Put a character at a position. If it already sits elsewhere, the two positions swap. */
export function placeCharacter(team, position, character) {
  const current = team.slots.findIndex((m) => m?.id === character.id);
  if (current === position) return team;
  return withSlots(team, (slots) => {
    if (current >= 0) {
      [slots[current], slots[position]] = [slots[position], slots[current]];
    } else {
      slots[position] = newMember(character);
    }
    return slots;
  });
}

export function removeMember(team, position) {
  return withSlots(team, (slots) => {
    slots[position] = null;
    return slots;
  });
}

export function updateMember(team, position, update) {
  const member = team.slots[position];
  if (!member) return team;
  const next = typeof update === 'function' ? update(member) : { ...member, ...update };
  return withSlots(team, (slots) => {
    slots[position] = next;
    return slots;
  });
}

export function setSkillLevel(member, key, level) {
  const skills = { ...member.skills };
  if (level <= 1) delete skills[key];
  else skills[key] = level;
  return { ...member, skills };
}

/** Every configurable skill at `level`, each capped at its own top tier. */
export function setAllSkillLevels(member, character, level) {
  return character.configurable.reduce((m, key) => setSkillLevel(m, key, Math.max(1, Math.min(level, character.skills[key].length))), member);
}

/**
 * The skill levels of a member at a glance: the lowest and highest, and the level
 * they share, or null when they differ. A skill held at its top tier counts as
 * sharing any higher level, since setting them all there would leave it as it is.
 */
export function skillSpread(member, character) {
  const keys = character.configurable;
  const levels = keys.map((key) => member.skills[key] ?? 1);
  if (!levels.length) return { low: 1, high: 1, common: 1 };
  const low = Math.min(...levels);
  const high = Math.max(...levels);
  const common = keys.every((key, i) => levels[i] === Math.min(high, character.skills[key].length)) ? high : null;
  return { low, high, common };
}

export function setItem(member, slot, item) {
  return { ...member, items: { ...member.items, [slot]: item } };
}

export function setTarget(team, patch) {
  const next = { ...team.target, ...patch };
  if ('level' in patch) next.level = snapTargetLevel(patch.level);
  return { ...team, target: next };
}

// Reordering. An order lists, for each new position, the position its member comes
// from: [1, 0, 2] swaps the first two members.

/** Members rearranged by `order`; the same team when nothing moves. */
export function reorderTeam(team, order) {
  if (order.every((from, to) => from === to)) return team;
  return { ...team, slots: order.map((from) => team.slots[from] ?? null) };
}

/** The order that takes the member at `from` to `to`, shifting the ones in between. */
export function moveOrder(from, to) {
  const order = [...POSITIONS];
  const [moved] = order.splice(from, 1);
  order.splice(to, 0, moved);
  return order;
}

/** The order that exchanges two positions. */
export function swapOrder(a, b) {
  const order = [...POSITIONS];
  [order[a], order[b]] = [order[b], order[a]];
  return order;
}

/** Where each old position ends up: the inverse of an order. */
export function destinations(order) {
  const to = [];
  order.forEach((from, position) => {
    to[from] = position;
  });
  return to;
}

export const filledPositions = (team) => POSITIONS.filter((p) => team.slots[p]);
export const isTeamEmpty = (team) => team.slots.every((m) => !m);

export function equippedPieces(member) {
  return ITEM_SLOTS.map((slot) => member?.items?.[slot]).filter(Boolean);
}

/** Active set thresholds for a member: each set counted towards 2 and 4 pieces (weapons belong to none). */
export function setBonuses(member, catalog) {
  const counts = new Map();
  for (const piece of equippedPieces(member)) {
    const set = catalog.item[piece.id]?.set;
    if (set) counts.set(set, (counts.get(set) ?? 0) + 1);
  }
  return [...counts].map(([name, count]) => ({ name, count, two: count >= 2, four: count >= 4 }));
}

/** Panel stats an equipped piece contributes, scaled by craftsmanship. */
export function itemMainStats(item, quality, catalog) {
  const factor = qualityFactor(catalog, quality);
  return Object.entries(item.main)
    .filter(([, value]) => value)
    .map(([field, value]) => ({ field, value: value * factor }));
}

/** The piece's damage bonus for its element, scaled by craftsmanship; 0 when it has none. */
export function itemElementBonus(item, quality, catalog) {
  return item.element ? item.elementBonus * qualityFactor(catalog, quality) : 0;
}

/**
 * Whether a weapon's element bonus helps this character: its element is one of
 * theirs ("none" only suits a character without an element).
 */
export function weaponFits(item, character) {
  if (!item?.element || !character) return false;
  return item.element === 'none' ? character.element === 'none' : character.elements.includes(item.element);
}

export function memberAffixes(member, catalog) {
  return combinedAffixes(equippedPieces(member), catalog);
}

/** Whether a spirit's passive works for this member (panel stats always apply). */
export function spiritPassiveActive(member, catalog) {
  if (!member?.spirit) return null;
  const spirit = catalog.spirit[member.spirit.id];
  const character = catalog.character[member.id];
  if (!spirit || !character) return null;
  return !spirit.role || spirit.role === character.role;
}

/** Remove references the catalog no longer knows (after a backend update). */
export function sanitizeTeam(team, catalog) {
  const clean = emptyTeam();
  clean.target = { ...clean.target, ...team?.target };
  clean.target.level = snapTargetLevel(clean.target.level);
  team?.slots?.forEach((member, position) => {
    const character = member && catalog.character[member.id];
    if (!character || position > 2) return;
    const level = character.levels.includes(member.level) ? member.level : preferredLevel(character.levels);
    const skills = Object.fromEntries(
      Object.entries(member.skills ?? {}).filter(([key, value]) => character.skills[key]?.length >= value && value > 1),
    );
    const spirit = member.spirit && catalog.spirit[member.spirit.id] ? member.spirit : null;
    const kibo = member.kibo && catalog.kiboById[member.kibo.id] ? member.kibo : null;
    const items = Object.fromEntries(
      ITEM_SLOTS.map((slot) => {
        const piece = member.items?.[slot];
        const item = piece && catalog.item[piece.id];
        if (!item || item.slot !== slot) return [slot, null];
        const known = !catalog.qualities.length || catalog.qualities.some((q) => q.name === piece.quality);
        const quality = known && piece.quality ? piece.quality : DEFAULT_QUALITY;
        return [slot, tuneItem({ ...piece, quality }, item, {})];
      }),
    );
    clean.slots[position] = { id: character.id, level, skills, spirit, kibo, items };
  });
  return clean;
}
