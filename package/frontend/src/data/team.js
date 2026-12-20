// Team builds: three fixed positions, a target, and pure update helpers.
import { ITEM_SLOTS, POTENTIAL_FIELDS, combinedAffixes, potentialGrades, qualityFactor, skillLevelAt, topGrade } from './catalog.js';

const noItems = () => Object.fromEntries(ITEM_SLOTS.map((slot) => [slot, null]));

export const POSITIONS = [0, 1, 2];
export const DEFAULT_LEVEL = 90;
export const DEFAULT_QUALITY = '传奇';

/** The training dummy takes any whole level in this range. */
export const MIN_TARGET_LEVEL = 1;
export const MAX_TARGET_LEVEL = 100;
export const DEFAULT_TARGET_LEVEL = 90;
/** How the dummy's health and toughness behave. */
export const HP_MODES = ['finite', 'infinite'];
export const TOUGHNESS_MODES = ['finite', 'infinite', 'broken'];
/**
 * Dummy stats that can be set in place of its level's, in the order they are written,
 * each with the lowest and highest whole value the backend takes.
 */
export const TARGET_STATS = { hp: [1, 999999999], defense: [0, 999999999], toughness: [1, 999999999] };

/** A whole dummy level from 1 to 100: the nearest one, or the default for something that is not a number. */
export function clampTargetLevel(level) {
  const n = Math.round(Number(level));
  if (!Number.isFinite(n)) return DEFAULT_TARGET_LEVEL;
  return Math.max(MIN_TARGET_LEVEL, Math.min(MAX_TARGET_LEVEL, n));
}

/** The dummy's stat at a level, from the catalog's table (one row per level, from 1). */
export function levelStat(level, stat, catalog) {
  const row = catalog.target[level - 1];
  return (row?.level === level ? row : catalog.target.find((r) => r.level === level))?.[stat] ?? null;
}

/** The dummy's stat as it fights: its own where set, otherwise its level's. */
export const targetStat = (target, stat, catalog) => target.custom?.[stat] ?? levelStat(target.level, stat, catalog);

/** Whether the dummy has its own value for a stat. */
export const isCustomStat = (target, stat) => target.custom?.[stat] !== undefined;

// Own values in TARGET_STATS order, so the same values always make the same request.
function withCustom(target, custom) {
  const { custom: _, ...rest } = target;
  const stats = Object.keys(TARGET_STATS).filter((stat) => custom[stat] !== undefined);
  return stats.length ? { ...rest, custom: Object.fromEntries(stats.map((stat) => [stat, custom[stat]])) } : rest;
}

export function emptyTeam() {
  return {
    slots: [null, null, null],
    target: { level: DEFAULT_TARGET_LEVEL, hpMode: 'finite', toughnessMode: 'finite' },
  };
}

const preferredLevel = (levels) => (levels?.includes(DEFAULT_LEVEL) ? DEFAULT_LEVEL : (levels?.at(-1) ?? 1));

/** A character with nothing configured, as on first joining the team. */
export function newMember(character) {
  return {
    id: character.id,
    level: preferredLevel(character.levels),
    ascension: 0,
    tuning: 0,
    spirit: null,
    kibo: null,
    items: noItems(),
  };
}

/** Whether a member still has nothing configured. */
export function isUnconfigured(member, character) {
  return (
    member.level === preferredLevel(character.levels) &&
    member.ascension === 0 &&
    member.tuning === 0 &&
    !member.spirit &&
    !member.kibo &&
    ITEM_SLOTS.every((slot) => !member.items[slot])
  );
}

/** A spirit as it is picked: at 1 star. */
export function newSpirit(spirit) {
  return { id: spirit.id, level: preferredLevel(spirit.levels), stars: 1 };
}

/** A kibo as it is picked: with its first innate factor and no flash factor. */
export function newKibo(kibo) {
  return { id: kibo.id, level: preferredLevel(kibo.levels), sourceLevel: 0, skillLevel: null, initial: kibo.initialCandidates[0] ?? null, flash: null };
}

/** A spirit at another star count, kept between 1 and the most stars it reaches. */
export function setSpiritStars(build, spirit, stars) {
  const next = Math.max(1, Math.min(spirit.maxStars, Math.round(stars)));
  return next === build.stars ? build : { ...build, stars: next };
}

/**
 * A kibo with another factor in a slot: 'initial' takes one of the kibo's innate
 * candidates (it always has one), 'flash' one of its flash candidates or null for none.
 * Any other choice leaves the kibo as it was.
 */
export function setKiboFactor(build, kibo, slot, factorId) {
  const allowed = slot === 'initial' ? kibo.initialCandidates.includes(factorId) : slot === 'flash' && (factorId === null || kibo.flashCandidates.includes(factorId));
  return allowed && build[slot] !== factorId ? { ...build, [slot]: factorId } : build;
}

// A kibo's potential (潜能) is at the top grade (SSS) in all six dimensions until one is set
// lower. Only the lower ones are kept, in POTENTIAL_FIELDS order, as `potential` ({attack:
// 'F'}); a kibo at the top everywhere has none, so the same grades always make the same
// request, and a kibo saved before potential existed loads at the top everywhere.

/** The grade of each of the six dimensions, {hp: 'SSS', attack: 'F', …}. */
export function kiboPotential(build, catalog) {
  const top = topGrade(catalog);
  return Object.fromEntries(POTENTIAL_FIELDS.map((field) => [field, build?.potential?.[field] ?? top]));
}

/** Whether every dimension is at the top grade. */
export const isTopPotential = (build) => !build?.potential;

function withPotential(build, grades, top) {
  const { potential: _, ...rest } = build;
  const lower = POTENTIAL_FIELDS.filter((field) => grades[field] !== undefined && grades[field] !== top);
  return lower.length ? { ...rest, potential: Object.fromEntries(lower.map((field) => [field, grades[field]])) } : rest;
}

/**
 * A kibo with another grade in one dimension of its potential. A grade the catalog does not
 * have, or one the dimension already has, leaves the kibo as it was.
 */
export function setKiboPotential(build, field, grade, catalog) {
  if (!POTENTIAL_FIELDS.includes(field) || !potentialGrades(catalog).includes(grade)) return build;
  const grades = kiboPotential(build, catalog);
  if (grades[field] === grade) return build;
  return withPotential(build, { ...grades, [field]: grade }, topGrade(catalog));
}

/** A kibo back at the top grade in every dimension. */
export const resetKiboPotential = (build) => (build.potential ? withPotential(build, {}, null) : build);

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

/**
 * Put a character at a position, as `member` (by default with nothing configured). If
 * it already sits elsewhere, the two positions swap.
 */
export function placeCharacter(team, position, character, member = null) {
  const current = team.slots.findIndex((m) => m?.id === character.id);
  if (current === position) return team;
  return withSlots(team, (slots) => {
    if (current >= 0) {
      [slots[current], slots[position]] = [slots[position], slots[current]];
    } else {
      slots[position] = member ?? newMember(character);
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
  // An update that changes nothing leaves the team as it was.
  if (next === member) return team;
  return withSlots(team, (slots) => {
    slots[position] = next;
    return slots;
  });
}

/** The member at another rank (临阶, kept within the character's ranks), which sets their skill levels and adds to their base stats. */
export function setAscension(member, character, rank) {
  return { ...member, ascension: Math.max(0, Math.min(character.ascensions.length - 1, Math.round(rank))) };
}

/** The member at another tuning (定弦): 0, or up to the character's last tuning node. */
export function setTuning(member, character, tuning) {
  const next = Math.max(0, Math.min(character.tunings.length, Math.round(tuning)));
  return next === member.tuning ? member : { ...member, tuning: next };
}

/** Every skill the character has, at the level the member's rank sets. */
export function memberSkills(member, character) {
  return character.skillKeys.map((key) => ({ key, level: skillLevelAt(character, member.ascension, key) }));
}

export function setItem(member, slot, item) {
  return { ...member, items: { ...member.items, [slot]: item } };
}

/** The dummy at another level or mode. Its own stats stay as set. */
export function setTarget(team, patch) {
  const next = { ...team.target, ...patch };
  if ('level' in patch) next.level = clampTargetLevel(patch.level);
  return { ...team, target: next };
}

/**
 * The dummy with its own value for a stat (hp, defense or toughness): a whole number,
 * pulled into TARGET_STATS. Null, or the value its level has anyway, goes back to the
 * level's. The team is returned as it was when nothing changes.
 */
export function setTargetStat(team, stat, value, catalog) {
  const limits = TARGET_STATS[stat];
  if (!limits) return team;
  let next;
  if (value != null) {
    const n = Math.round(Number(value));
    if (!Number.isFinite(n)) return team;
    next = Math.max(limits[0], Math.min(limits[1], n));
    if (next === levelStat(team.target.level, stat, catalog)) next = undefined;
  }
  if (next === team.target.custom?.[stat]) return team;
  return { ...team, target: withCustom(team.target, { ...team.target.custom, [stat]: next }) };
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

/**
 * Every set, the ones the member already wears first (most pieces first), so the
 * pieces that complete them are at hand. The rest keep the catalog's order.
 */
export function setsByWorn(member, catalog) {
  const worn = new Map(setBonuses(member, catalog).map((set) => [set.name, set.count]));
  return [...catalog.sets].sort((a, b) => (worn.get(b.name) ?? 0) - (worn.get(a.name) ?? 0));
}

// ---------------------------------------------------------------- loading a saved team

/** Stops loading unless `ok`: the saved team holds something the editor could not make now. */
function need(ok) {
  if (!ok) throw new Error('expired team');
}

const whole = (value, low, high) => Number.isInteger(value) && value >= low && value <= high;

/**
 * The one way a team saved in this browser comes back, whether the working team or a
 * run from the history: exactly as it was saved, or null when anything in it no longer
 * fits the calculator, such as a team saved by an older version or one naming a card
 * the catalog has dropped. Nothing is repaired or filled in.
 */
export function loadTeam(saved, catalog) {
  try {
    need(Array.isArray(saved.slots) && saved.slots.length === POSITIONS.length);
    const { level, hpMode, toughnessMode, custom } = saved.target;
    need(whole(level, MIN_TARGET_LEVEL, MAX_TARGET_LEVEL) && HP_MODES.includes(hpMode) && TOUGHNESS_MODES.includes(toughnessMode));
    const slots = saved.slots.map((member) => (member === null ? null : loadMember(member, catalog)));
    const ids = slots.filter(Boolean).map((member) => member.id);
    need(new Set(ids).size === ids.length);
    return { slots, target: withCustom({ level, hpMode, toughnessMode }, custom === undefined ? {} : loadCustom(custom)) };
  } catch {
    return null;
  }
}

/**
 * A character's loadout saved in this browser (loadouts.js), exactly as saved, or null
 * when there is none or it no longer fits, for instance after a version changed its
 * fields. Unlike a saved team, a loadout that does not load is not reported: the
 * character simply joins with nothing configured.
 */
export function loadLoadout(saved, character, catalog) {
  try {
    need(saved.id === character.id);
    return loadMember(saved, catalog);
  } catch {
    return null;
  }
}

function loadMember(member, catalog) {
  const character = catalog.character[member.id];
  need(character?.levels.includes(member.level) && whole(member.ascension, 0, character.ascensions.length - 1) && whole(member.tuning, 0, character.tunings.length));
  return {
    id: member.id,
    level: member.level,
    ascension: member.ascension,
    tuning: member.tuning,
    spirit: member.spirit === null ? null : loadSpirit(member.spirit, catalog),
    kibo: member.kibo === null ? null : loadKibo(member.kibo, catalog),
    items: Object.fromEntries(ITEM_SLOTS.map((slot) => [slot, member.items[slot] === null ? null : loadPiece(member.items[slot], slot, catalog)])),
  };
}

// Own stats are present only while at least one is set, each a whole number in range.
function loadCustom(custom) {
  const stats = Object.keys(TARGET_STATS).filter((stat) => custom[stat] !== undefined);
  need(stats.length > 0 && stats.every((stat) => whole(custom[stat], ...TARGET_STATS[stat])));
  return custom;
}

function loadSpirit(spirit, catalog) {
  const card = catalog.spirit[spirit.id];
  need(card?.levels.includes(spirit.level) && whole(spirit.stars, 1, card.maxStars));
  return { id: spirit.id, level: spirit.level, stars: spirit.stars };
}

function loadKibo(kibo, catalog) {
  const card = catalog.kiboById[kibo.id];
  const sources = card?.skillLevelBySource ?? [];
  need(card?.levels.includes(kibo.level) && whole(kibo.sourceLevel, 0, sources.length - 1) && (kibo.skillLevel === null || whole(kibo.skillLevel, 1, Math.max(...sources))));
  // One innate factor whenever the kibo has any to choose from; a flash factor or null.
  need(card.initialCandidates.length ? card.initialCandidates.includes(kibo.initial) : kibo.initial === null);
  need(kibo.flash === null || card.flashCandidates.includes(kibo.flash));
  const loaded = { id: kibo.id, level: kibo.level, sourceLevel: kibo.sourceLevel, skillLevel: kibo.skillLevel, initial: kibo.initial, flash: kibo.flash };
  return kibo.potential === undefined ? loaded : withPotential(loaded, loadPotential(kibo.potential, catalog), topGrade(catalog));
}

// Present only while some dimension is below the top grade, and then only those, each a grade the catalog has.
function loadPotential(potential, catalog) {
  const fields = Object.keys(potential ?? {});
  const lower = potentialGrades(catalog).slice(0, -1);
  need(potential?.constructor === Object && fields.length > 0 && fields.every((field) => POTENTIAL_FIELDS.includes(field) && lower.includes(potential[field])));
  return potential;
}

function loadPiece(piece, slot, catalog) {
  const item = catalog.item[piece.id];
  const qualities = catalog.qualities.length ? catalog.qualities.map((q) => q.name) : [DEFAULT_QUALITY];
  need(item?.slot === slot && qualities.includes(piece.quality) && whole(piece.stars, 0, item.maxStars));
  return { id: piece.id, quality: piece.quality, stars: piece.stars };
}
