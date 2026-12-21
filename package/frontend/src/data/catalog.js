// Normalises GET /api/catalog into indexed, sorted collections for the interface.
import { characterPortrait, itemPortrait, kiboPortrait, spiritPortrait } from './assets.js';

export const MISSING = -1;
export const ELEMENTS = ['light', 'wood', 'wind', 'fire', 'water', 'ice', 'earth', 'thunder', 'dark', 'none'];
export const MARK_ELEMENTS = ELEMENTS.filter((e) => e !== 'none');
export const ROLES = ['猛攻', '爆发', '破坏', '增幅', '赋予'];
/** Every character wears one weapon and one piece in each armour slot. */
export const WEAPON_SLOT = 'weapon';
export const ARMOR_SLOTS = ['upper', 'lower', 'earring', 'ring'];
export const ITEM_SLOTS = [WEAPON_SLOT, ...ARMOR_SLOTS];
export const ITEM_RARITIES = ['金色', '紫色'];
/** Skills whose level a character's rank (临阶) sets; derived attacks follow their skill. */
export const SKILL_KEYS = ['light', 'heavy', 'e', 'q', 'entry', 'exit'];
/** Base stats a rank adds to, as increments over the same level at rank 0. */
export const RANK_FIELDS = ['hp', 'attack', 'defense', 'overlimit'];
/** Tiers of an innate kibo factor (先天因子), highest first. */
export const FACTOR_RARITIES = ['卓越', '优良', '普通'];
/**
 * The six dimensions of a kibo's potential (潜能), in the order the game lists them. Each
 * takes a grade from F to SSS: the first five multiply the stat, the last adds critical rate.
 */
export const POTENTIAL_FIELDS = ['hp', 'attack', 'defense', 'breakPower', 'overlimit', 'critRate'];
/** A kibo's own panel, in reading order: the potential dimensions, then the stats it leaves alone. */
export const KIBO_STAT_FIELDS = [...POTENTIAL_FIELDS, 'critDamage', 'overlimitCritRate'];
export const STAT_FIELDS = ['hp', 'attack', 'defense', 'overlimit', 'critRate', 'critDamage'];
export const SPIRIT_FIELDS = ['hp', 'hpBonus', 'attack', 'attackBonus', 'defense', 'defenseBonus', 'overlimit', 'breakPower', 'critRate', 'critDamage'];
export const ITEM_FIELDS = ['attackFlat', 'attackBonus', 'hp', 'hpBonus', 'attack', 'defense', 'defenseBonus', 'overlimit', 'overlimitCritRate', 'breakPower', 'critRate', 'critDamage', 'healingBonus', 'cooldownReduction', 'energyRecharge'];
/** Fields stored as fractions and shown as percentages. */
export const FRACTION_FIELDS = new Set(['hpBonus', 'attackBonus', 'defenseBonus', 'critRate', 'critDamage', 'overlimitCritRate', 'healingBonus', 'cooldownReduction', 'energyRecharge']);
/**
 * Affixes whose combined level unlocks an extra effect on top of the curve value
 * (items/public/affixes.go): 累势 and 超限强度 react to hits, 生息 grants a
 * low-health shield that a passive dummy never triggers.
 */
export const AFFIX_THRESHOLDS = { 累势: 10, 超限强度: 10, 生息: 10 };

const collator = new Intl.Collator('zh-CN');
const byElementThenName = (a, b) =>
  ELEMENTS.indexOf(a.element) - ELEMENTS.indexOf(b.element) || collator.compare(a.name, b.name);
const tiersOf = (table) => Object.keys(table ?? {}).map(Number).sort((a, b) => a - b);
const numericKeys = (table) => Object.fromEntries(Object.entries(table ?? {}).map(([k, v]) => [Number(k), v]));
const stars = (rarity) => Number.parseInt(rarity, 10) || 0;

/**
 * The stat an item is chosen for: purple weapons pair a fixed +268 ATK with a
 * second stat, which tells them apart; everything else has a single main stat.
 */
function primaryStat(main) {
  const fields = ITEM_FIELDS.filter((field) => main[field]);
  return fields.find((field) => field !== 'attackFlat') ?? fields[0] ?? null;
}

// Weapon first, then the armour slots. Weapons: gold before purple, grouped by
// their main stat, then by element; armour keeps the game's id order.
function byItemOrder(a, b) {
  const slot = ITEM_SLOTS.indexOf(a.slot) - ITEM_SLOTS.indexOf(b.slot);
  if (slot || !a.weapon) return slot || a.id.localeCompare(b.id);
  return (
    ITEM_RARITIES.indexOf(a.rarity) - ITEM_RARITIES.indexOf(b.rarity) ||
    ITEM_FIELDS.indexOf(a.primary) - ITEM_FIELDS.indexOf(b.primary) ||
    ELEMENTS.indexOf(a.element ?? 'none') - ELEMENTS.indexOf(b.element ?? 'none') ||
    a.id.localeCompare(b.id)
  );
}

/**
 * A character's ranks (临阶), indexed by rank from 0. Every rank above 0 has all five
 * of its star gifts (星赐) active. A backend without ranks leaves only rank 0: nothing
 * added and every skill at level 1.
 */
function ascensionsOf(list) {
  return (list?.length ? list : [{}]).map((a, rank) => ({
    rank,
    stars: a.stars ?? 0,
    ...Object.fromEntries(RANK_FIELDS.map((field) => [field, a[field] ?? 0])),
    skillLevels: a.skillLevels ?? {},
  }));
}

/**
 * A character's tuning nodes (定弦), from 1. Tuning N applies the first N: their flat
 * stats join the base panel and the rest of each node is the card's own mechanics.
 */
function tuningsOf(list) {
  return (list ?? []).map((node, i) => ({ level: i + 1, name: node.name ?? '', description: node.description ?? '' }));
}

/**
 * Kibo factors by ID. `kind` says which slot takes them, 'initial' (先天) or 'flash' (闪光);
 * an innate factor also has its tier (`rarity`, one of FACTOR_RARITIES), flash factors none.
 * `values` holds the numbers the description quotes (percentages as shown, times in ms).
 */
function factorsOf(table, kind) {
  return Object.fromEntries(
    Object.values(table ?? {}).map((f) => [
      f.id,
      { id: f.id, kind, name: f.name, description: f.description ?? '', rarity: kind === 'initial' ? (f.rarity ?? null) : null, values: f.values ?? {} },
    ]),
  );
}

/**
 * The grades of kibo potential, lowest first: each multiplies hp, attack, defense, break
 * power and overlimit by `multiplier` and adds `critRate` to the critical rate.
 */
function potentialTiersOf(list) {
  return (list ?? []).map((tier) => ({ grade: tier.grade, multiplier: tier.multiplier ?? 1, critRate: tier.critRate ?? 0 }));
}

/** Time stops in ms from the start of a move, as {start, end}. */
const windowsOf = (list) => (list ?? []).map(([start, end]) => ({ start, end }));

/**
 * A group of equal kibo hits: each deals `percent[skillLevel - 1]`% of the kibo's attack
 * (`count` times), named after the move unless it has a name of its own; `element` null
 * deals the kibo's element. `frame` is when a joint strike's hit lands, from its start.
 */
function hitGroupOf(group) {
  return {
    name: group.name || null,
    element: group.element || null,
    percent: group.percent ?? [],
    count: Math.max(1, group.count ?? 1),
    toughnessRatio: group.toughnessRatio ?? 0,
    frame: group.frame ?? null,
  };
}

/** Strip the per-hit suffix from the first light attack: "星喵舞步·轻击1" -> "星喵舞步". */
export function familyName(actionName) {
  if (!actionName) return '';
  return actionName.split('·')[0].replace(/(普攻)?第?\d+段?$/, '') || actionName;
}

/** The kibo's own move in a joint strike: "星结合击·灵蝶舞" -> "灵蝶舞". */
export function jointStrikeMove(castName) {
  if (!castName) return castName ?? null;
  const dot = castName.indexOf('·');
  return dot >= 0 ? castName.slice(dot + 1) : castName;
}

export function buildCatalog(raw) {
  const characters = Object.values(raw.characters)
    .map((c) => {
      const actions = raw.actions?.[c.id] ?? {};
      const ascensions = ascensionsOf(c.ascensions);
      return {
        id: c.id,
        name: c.name,
        role: c.role,
        element: c.element,
        elements: c.elements ?? [c.element],
        breakPower: c.breakPower,
        levels: tiersOf(c.levels),
        panels: numericKeys(c.levels),
        ascensions,
        ranks: ascensions.map((a) => a.rank),
        tunings: tuningsOf(c.tunings),
        skills: c.skills ?? {},
        resources: c.resources ?? {},
        actions,
        normalAttack: familyName(actions.light),
        // The skills this character has, each at the level its rank sets.
        skillKeys: SKILL_KEYS.filter((key) => c.skills?.[key]?.length),
        portrait: characterPortrait(c.id),
      };
    })
    .sort(byElementThenName);

  const spirits = Object.values(raw.spirits)
    .map((s) => ({
      id: s.id,
      name: s.name,
      rarity: s.rarity,
      role: s.role ?? '',
      levels: tiersOf(s.levels),
      panels: numericKeys(s.levels),
      // Stars run from 1; each passive value is a list with one entry per star.
      maxStars: s.maxStars || 1,
      skills: s.skills ?? {},
      portrait: spiritPortrait(s.id),
    }))
    .sort((a, b) => (a.rarity === b.rarity ? 0 : a.rarity === '金色' ? -1 : 1) || (ROLES.indexOf(a.role) + 1 || 9) - (ROLES.indexOf(b.role) + 1 || 9) || collator.compare(a.name, b.name));

  const kibo = Object.values(raw.kibo)
    .map((k) => ({
      id: k.id,
      name: k.name,
      rarity: k.rarity,
      stars: stars(k.rarity),
      // The element of its own hits, and the second one it counts as having.
      element: k.kiboElement || 'none',
      secondaryElement: k.kiboSecondary || null,
      activeSkill: k.activeSkill,
      // Each member's kibo starts this cooldown when its skill is cast; null from a backend without one.
      cooldown: k.cooldownMs ?? null,
      // Its energy gauge, apart from its partner's: the skill needs it full and empties it. Null
      // from a backend without kibo energy. How fast it refills is in the panels (energyPerSecond).
      maxEnergy: k.kiboMaxEnergy ?? null,
      // The signature move (特技) runs this long beside its partner and lands every hit at its end.
      castDuration: k.castDurationMs ?? 0,
      timeStops: windowsOf(k.timeStopWindowsMs),
      signature: (k.signature ?? []).map(hitGroupOf),
      jointStrike: k.jointStrike?.name
        ? {
            name: k.jointStrike.name,
            hits: (k.jointStrike.hits ?? []).map(hitGroupOf),
            preparation: k.jointStrike.preparationMs ?? 0,
            timeStops: windowsOf(k.jointStrike.timeStopWindowsMs),
            cooldown: k.jointStrike.cooldownMs ?? null,
          }
        : null,
      traits: k.traits ?? [],
      levels: k.levelTiers ?? [],
      // The panel at each level before potential, and what each source stage adds (cumulative).
      panels: numericKeys(k.levels),
      sourceBonuses: k.sourceBonuses ?? [],
      skillLevelBySource: k.skillLevelBySource ?? [1, 1, 1, 2, 3, 4, 5],
      skills: k.skills ?? {},
      // The factors this kibo can have, by ID: one innate factor, the first unless another
      // is chosen, and at most one flash factor.
      initialCandidates: k.initialCandidates ?? [],
      flashCandidates: k.flashCandidates ?? [],
      // What each of those factors adds to the kibo's panel, by ID (none from an older backend).
      factorBonuses: { initial: raw.kiboLoadout?.[k.id]?.initial ?? {}, flash: raw.kiboLoadout?.[k.id]?.flash ?? {} },
      portrait: kiboPortrait(k.id),
    }))
    .sort((a, b) => b.stars - a.stars || collator.compare(a.name, b.name));

  const items = Object.values(raw.items)
    .map((i) => {
      // Each card carries only its fully reinforced panel: +15 gold, +12 purple.
      const level = tiersOf(i.levels).at(-1) ?? 15;
      const main = i.levels?.[level] ?? {};
      const rarity = i.rarity || ITEM_RARITIES[0];
      return {
        id: i.id,
        name: i.name,
        set: i.set || null,
        slot: i.slot,
        weapon: i.slot === WEAPON_SLOT,
        rarity,
        element: i.itemElement || null,
        elementBonus: i.itemElementBonus ?? 0,
        affixes: i.itemAffixes ?? {},
        maxStars: i.maxStars || 6,
        level,
        main,
        primary: primaryStat(main),
        portrait: itemPortrait(i.id),
      };
    })
    .sort(byItemOrder);

  const weapons = items.filter((item) => item.weapon);
  const sets = [];
  const setIndex = {};
  for (const item of items) {
    if (!item.set) continue;
    if (!setIndex[item.set]) {
      setIndex[item.set] = { name: item.set, items: [], bySlot: Object.fromEntries(ARMOR_SLOTS.map((slot) => [slot, []])) };
      sets.push(setIndex[item.set]);
    }
    setIndex[item.set].items.push(item);
    setIndex[item.set].bySlot[item.slot]?.push(item);
  }
  sets.sort((a, b) => Number(a.items[0].id) - Number(b.items[0].id));

  const index = (list) => Object.fromEntries(list.map((x) => [x.id, x]));
  return {
    characters,
    spirits,
    kibo,
    items,
    weapons,
    sets,
    character: index(characters),
    spirit: index(spirits),
    kiboById: index(kibo),
    item: index(items),
    set: setIndex,
    initialFactor: factorsOf(raw.initialFactors, 'initial'),
    flashFactor: factorsOf(raw.flashFactors, 'flash'),
    potentialTiers: potentialTiersOf(raw.kiboPotentialTiers),
    target: raw.target ?? [],
    qualities: raw.qualities ?? [],
    affixCurves: raw.affixes ?? {},
    missing: raw.missing ?? MISSING,
  };
}

/** Whether a value is the backend's "no data yet" marker. */
export const isMissing = (value) => value === MISSING;

/** A character's rank entry: its star gifts, the stats it adds and the skill levels it sets. */
export function ascensionAt(character, rank) {
  return character.ascensions[rank] ?? character.ascensions[0];
}

/** The level a character's rank sets a skill to. */
export function skillLevelAt(character, rank, key) {
  return ascensionAt(character, rank).skillLevels[key] ?? 1;
}

/** Kibo skill level for a source stage (0 = initial) unless overridden. */
export function kiboSkillLevel(kibo, sourceLevel, override) {
  if (override) return override;
  return kibo?.skillLevelBySource?.[sourceLevel ?? 0] ?? 1;
}

/** The grades of kibo potential, lowest first: ['F', …, 'SSS']. */
export const potentialGrades = (catalog) => catalog.potentialTiers.map((tier) => tier.grade);

/** The highest grade, which every dimension of a kibo's potential has unless set lower. */
export const topGrade = (catalog) => catalog.potentialTiers.at(-1)?.grade ?? null;

/** The tier of a grade; a dimension left unset is at the top grade. Null for a grade there is not. */
export function potentialTier(tiers, grade) {
  if (grade == null) return tiers.at(-1) ?? null;
  return tiers.find((tier) => tier.grade === grade) ?? null;
}

const NEUTRAL_TIER = { multiplier: 1, critRate: 0 };

/**
 * What a kibo's innate and flash factor add to its panel, as the catalog's `kiboLoadout`
 * lists them (the backend's loadout effects): fractions of the white health, attack and
 * defence (hpBonus, attackBonus, defenseBonus), flat attack, defence and overlimit, and rates.
 */
export function factorBonus(kibo, { initial = null, flash = null } = {}) {
  const parts = [kibo.factorBonuses?.initial?.[initial], kibo.factorBonuses?.flash?.[flash]].filter(Boolean);
  const sum = (field) => parts.reduce((total, part) => total + (part[field] ?? 0), 0);
  return {
    hpBonus: sum('hpBonus'),
    attackBonus: sum('attackBonus'),
    attackFlat: sum('attackFlat'),
    defenseBonus: sum('defenseBonus'),
    defenseFlat: sum('defenseFlat'),
    overlimit: sum('overlimit'),
    critRate: sum('critRate'),
    critDamage: sum('critDamage'),
    overlimitCritRate: sum('overlimitCritRate'),
  };
}

/**
 * A kibo's own panel (KIBO_STAT_FIELDS) as configured, the base the backend reads before any
 * battle (KiboBaseStats): each potential dimension scales the level's stat at single
 * precision, like the game, or adds critical rate; the factors' bonuses raise the white
 * health, attack and defence by their fractions; the source stage's flat stats and the
 * factors' flat ones come on top. `build` is the kibo as configured: `potential` holds the
 * grades below the top ({attack: 'F'}), `initial` and `flash` its factors (left out, none
 * count). Null when the kibo has no panel at that level.
 */
export function kiboStats(kibo, { level, sourceLevel = 0, potential = null, initial = null, flash = null }, tiers) {
  const base = kibo.panels[level];
  if (!base) return null;
  const tier = (field) => potentialTier(tiers, potential?.[field]) ?? NEUTRAL_TIER;
  const scale = (field) => Math.fround(Math.fround(base[field] ?? 0) * tier(field).multiplier);
  const source = sourceBonusAt(kibo, sourceLevel);
  const bonus = factorBonus(kibo, { initial, flash });
  return {
    hp: scale('hp') * (1 + bonus.hpBonus) + source.hp,
    attack: scale('attack') * (1 + bonus.attackBonus) + source.attack + bonus.attackFlat,
    defense: scale('defense') * (1 + bonus.defenseBonus) + source.defense + bonus.defenseFlat,
    breakPower: scale('breakPower') + source.breakPower,
    overlimit: scale('overlimit') + source.overlimit + bonus.overlimit,
    critRate: (base.critRate ?? 0) + tier('critRate').critRate + source.critRate + bonus.critRate,
    critDamage: (base.critDamage ?? 0) + bonus.critDamage,
    overlimitCritRate: (base.overlimitCritRate ?? 0) + source.overlimitCritRate + bonus.overlimitCritRate,
  };
}

/**
 * What a source stage adds to a kibo's panel, cumulative from the first stage: flat hp,
 * attack and defense, break power, overlimit, critical and overlimit critical rate.
 */
export function sourceBonusAt(kibo, sourceLevel) {
  const bonus = (sourceLevel > 0 && kibo.sourceBonuses[sourceLevel]) || {};
  return {
    hp: bonus.hpFlat ?? 0,
    attack: bonus.attackFlat ?? 0,
    defense: bonus.defenseFlat ?? 0,
    breakPower: bonus.breakPower ?? 0,
    overlimit: bonus.overlimit ?? 0,
    critRate: bonus.critRate ?? 0,
    critDamage: 0,
    overlimitCritRate: bonus.overlimitCritRate ?? 0,
  };
}

/** Kibo fields that list one value per level tier (`levels`) instead of per skill level: base stats. */
export const isLevelTierField = (key) => key.endsWith('ByLevelTier');

/** A kibo skill field at a skill level; per-level fields are read at the kibo's level instead. */
export function kiboFieldValue(kibo, key, skillLevel, kiboLevel) {
  const values = kibo.skills[key];
  if (!isLevelTierField(key)) return tierValue(values, skillLevel);
  const tier = kibo.levels.findLastIndex((lv) => lv <= kiboLevel);
  return values?.[Math.max(0, tier)];
}

/** The factors a kibo can have in a slot, 'initial' or 'flash', in the order the game lists them. */
export function factorChoices(kibo, slot, catalog) {
  const [ids, table] = slot === 'initial' ? [kibo.initialCandidates, catalog.initialFactor] : [kibo.flashCandidates, catalog.flashFactor];
  return ids.map((id) => table[id]).filter(Boolean);
}

/** Value at a tier in a per-level array; single-value arrays are constant. */
export function tierValue(values, level) {
  if (!values?.length) return undefined;
  return values.length === 1 ? values[0] : values[Math.min(values.length, Math.max(1, level)) - 1];
}

/** An item's affix level at a star count, clamped to the stars it can reach. */
export function affixLevelAt(item, name, stars) {
  return item.affixes[name]?.[Math.min(stars ?? 0, item.maxStars)] ?? 0;
}

/**
 * Combined affix levels for a set of equipped pieces: same-name levels add up
 * across the weapon and the armour, as the backend does. `threshold` is the
 * combined level that unlocks an extra effect, if the affix has one.
 */
export function combinedAffixes(pieces, catalog) {
  const levels = {};
  for (const piece of pieces) {
    const item = catalog.item[piece.id];
    if (!item) continue;
    for (const name of Object.keys(item.affixes)) {
      const level = affixLevelAt(item, name, piece.stars);
      if (level > 0) levels[name] = (levels[name] ?? 0) + level;
    }
  }
  return Object.entries(levels)
    .map(([name, level]) => {
      const curve = catalog.affixCurves[name] ?? [];
      const value = curve[Math.min(level, curve.length) - 1] ?? [0, 0];
      const threshold = AFFIX_THRESHOLDS[name] ?? null;
      return { name, level, capped: level > curve.length, value, threshold, unlocked: threshold != null && level >= threshold };
    })
    .sort((a, b) => collator.compare(a.name, b.name));
}

export function qualityFactor(catalog, quality) {
  return catalog.qualities.find((q) => q.name === quality)?.factor ?? 1;
}
