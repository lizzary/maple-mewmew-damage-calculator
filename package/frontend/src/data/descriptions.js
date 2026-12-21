// The game's own descriptions of character skills, spirit passives and kibo signature moves
// and traits, read at the level a build has them. scripts/skill-texts.mjs turns the client
// tables into skillTexts.js; it loads the first time a description is wanted
// (loadSkillTexts), so the page's first load does not carry it.
import { kiboSkillLevel, kiboStats, skillLevelAt } from './catalog.js';
import { trim } from './format.js';

let texts = null;
let pending = null;
const listeners = new Set();

/** Load the descriptions once; resolves to them. */
export function loadSkillTexts() {
  pending ??= import('./skillTexts.js').then(
    (module) => {
      texts = module.SKILL_TEXTS;
      for (const listener of listeners) listener();
      return texts;
    },
    (error) => {
      pending = null;
      throw error;
    },
  );
  return pending;
}

/** The descriptions once loaded, else null. */
export const loadedSkillTexts = () => texts;

export function subscribeSkillTexts(listener) {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

// ---------------------------------------------------------------- reading a description

/**
 * A description at one level (1-based, clamped to the levels its numbers have), as
 * paragraphs to draw: {heading, gap, parts}. `heading` is the 【…】 a paragraph opens
 * with, `gap` marks the first paragraph after a blank line. Parts, in reading order:
 *   {kind: 'text', text}
 *   {kind: 'element', element, text} – damage named in an element's colour ('true' for true damage)
 *   {kind: 'mark', element, text} – a mark (印记), drawn with its icon
 *   {kind: 'value', index, text, label, steps, at, share} – a number; `steps` lists its text at
 *     every level when it changes with the level (`at` is the one shown), else null; `share`
 *     is what a kibo number that is a share of its stat comes to ({stat, statValue, percent, amount})
 *   {kind: 'result', text, value, ...} – what a kibo clause that follows its panel comes to
 * `levels` is how many levels the numbers run over.
 */
function describe(entry, level, panel = null) {
  const values = entry.values ?? [];
  const levels = Math.max(1, ...values.map((list) => list.length));
  const at = Math.min(levels, Math.max(1, level || 1));
  const computed = panel ? panelValues(entry, at, panel) : null;
  const results = new Map((computed?.results ?? []).map((result) => [result.clause.cap, result]));
  const flat = [];
  for (const token of entry.text) {
    if (typeof token === 'number') {
      const list = values[token] ?? [];
      const steps = list.length > 1 ? list : null;
      flat.push({ kind: 'value', index: token, text: (steps ? list[at - 1] : list[0]) ?? '', label: entry.labels?.[token] ?? null, steps, at, share: computed?.shares[token] ?? null });
      const result = results.get(token);
      if (result) flat.push({ kind: 'result', ...result });
    } else if (typeof token === 'string') flat.push({ kind: 'text', text: token });
    else if (token.m) flat.push({ kind: 'mark', element: token.m, text: token.t });
    else flat.push({ kind: 'element', element: token.e, text: token.t });
  }
  return { paragraphs: paragraphsOf(flat), level: at, levels };
}

/** Split on line breaks; a blank line opens a gap before the next paragraph. */
function paragraphsOf(parts) {
  const paragraphs = [];
  let current = { heading: null, gap: false, parts: [] };
  let blank = false;
  const close = () => {
    if (current.parts.length) {
      paragraphs.push(current);
      blank = false;
    } else if (paragraphs.length) blank = true;
    current = { heading: null, gap: blank, parts: [] };
  };
  for (const part of parts) {
    if (part.kind !== 'text') {
      current.parts.push(part);
      continue;
    }
    part.text.split('\n').forEach((piece, i) => {
      if (i > 0) close();
      if (!piece) return;
      // A section the game opens with 【普攻】 at the start of a line.
      const heading = !current.parts.length && piece.match(/^\s*【([^】]{1,16})】/);
      if (heading) {
        current.heading = heading[1];
        piece = piece.slice(heading[0].length);
      }
      if (piece) current.parts.push({ kind: 'text', text: piece });
    });
  }
  close();
  return paragraphs.map((p, i) => ({ ...p, gap: i > 0 && p.gap }));
}

/** "0.6%" -> {n: 0.6, decimals: 1, percent: true}; null when it is not a number. */
function shownNumber(text) {
  const match = String(text ?? '').match(/^\s*(-?\d+(?:\.(\d+))?)\s*(%?)\s*$/);
  return match ? { n: Number(match[1]), decimals: match[2]?.length ?? 0, percent: match[3] === '%' } : null;
}

const roundTo = (value, decimals) => {
  const f = 10 ** decimals;
  return Math.round(value * f + Math.sign(value) * 1e-7) / f;
};

/**
 * The numbers behind each placeholder of a kibo text, by level. The game's text rounds them;
 * where one of the backend's skill values (`skills`, the catalog's) reads the same at every
 * level once rounded alike, the backend's are taken, so a result agrees with the calculation.
 * A placeholder that is not a number has null.
 */
export function boundNumbers(values, skills = {}) {
  return values.map((list) => {
    const shown = list.map(shownNumber);
    if (shown.some((s) => !s)) return shown.map((s) => s?.n ?? null);
    let best = null;
    for (const [key, numbers] of Object.entries(skills ?? {})) {
      if (!numbers?.length || key.endsWith('ByLevelTier')) continue;
      if (shown[0].percent && !/Percent/.test(key)) continue;
      if (numbers.length > 1 && shown.length > 1 && numbers.length !== shown.length) continue;
      const levels = Math.max(numbers.length, shown.length);
      let distance = 0;
      let same = true;
      for (let l = 0; l < levels && same; l++) {
        const text = shown.length > 1 ? shown[l] : shown[0];
        const actual = numbers.length > 1 ? numbers[l] : numbers[0];
        same = Math.abs(roundTo(actual, text.decimals) - text.n) < 1e-9;
        distance += Math.abs(actual - text.n);
      }
      if (same && (!best || distance < best.distance)) best = { numbers, distance };
    }
    return best ? [...best.numbers] : shown.map((s) => s.n);
  });
}

/**
 * A kibo's numbers that follow its own panel, at a skill level. `scaled` clauses ("提高{a}，
 * 本奇波每有100点基础攻击力，额外提高{b}，上限不超过{c}") come to a + b × stat / 100, at most c,
 * as the backend's combat.ScalePercent reads KiboBaseStats; a clause marked `uncapped` adds up
 * without the cap, as its card does. `scales` are numbers that are a share of a stat.
 */
function panelValues(entry, level, { kibo, stats }) {
  const numbers = boundNumbers(entry.values ?? [], kibo.skills);
  const at = (index) => {
    const list = numbers[index] ?? [];
    return list.length > 1 ? list[level - 1] : list[0];
  };
  const results = [];
  for (const clause of entry.scaled ?? []) {
    const [base, per, cap] = [at(clause.base), at(clause.per), at(clause.cap)];
    if ([base, per, cap].some((n) => n == null)) continue;
    const statValue = stats?.[clause.stat] ?? 0;
    const raw = base + (per * statValue) / clause.step;
    const value = clause.uncapped ? raw : Math.min(cap, raw);
    results.push({ clause, value, text: `${trim(value, 2)}%`, base, per, cap, stat: clause.stat, statValue, step: clause.step, capped: !clause.uncapped && raw >= cap, uncapped: Boolean(clause.uncapped) });
  }
  const shares = {};
  for (const [index, stat] of Object.entries(entry.scales ?? {})) {
    const percent = at(Number(index));
    if (percent == null) continue;
    const statValue = stats?.[stat] ?? 0;
    shares[index] = { stat, statValue, percent, amount: (statValue * percent) / 100 };
  }
  return { results, shares };
}

// ---------------------------------------------------------------- what the editor shows

/** The game's skill groups, in its order, with the calculator's skills each one covers. */
export const SKILL_GROUPS = [
  { group: 'normal', keys: ['light', 'heavy'] },
  { group: 'e', keys: ['e'] },
  { group: 'q', keys: ['q'] },
  { group: 'swap', keys: ['entry', 'exit'] },
];

const ACTION_NAME = {
  light: (c) => c.normalAttack,
  e: (c) => c.actions.e,
  q: (c) => c.actions.q,
  entry: (c) => c.actions.entry,
  exit: (c) => c.actions.exit,
};

/**
 * A character's skills as the game groups them, each at the level the rank sets, and the
 * passive (星赐) last: [{group, key, level, name, description}]. `key` is the calculator's
 * skill a group goes by (light, e, q, entry, exit or passive); the passive has no level.
 * `description` is null until the texts load, or when the game has none.
 */
export function characterSkills(character, rank, texts) {
  const own = texts?.character?.[character.id] ?? {};
  const skills = [];
  for (const { group, keys } of SKILL_GROUPS) {
    const key = keys.find((k) => character.skillKeys.includes(k));
    if (!key) continue;
    const level = skillLevelAt(character, rank, key);
    const entry = own[group];
    skills.push({ group, key, level, name: entry?.name || ACTION_NAME[key]?.(character) || '', description: entry ? describe(entry, level) : null });
  }
  if (own.passive) skills.push({ group: 'passive', key: 'passive', level: null, name: own.passive.name, description: describe(own.passive, 1) });
  return skills;
}

/** A spirit's passive at a number of stars (1–5): {name, description}; description null until the texts load. */
export function spiritPassive(spirit, stars, texts) {
  const entry = texts?.spirit?.[spirit.id];
  return { name: entry?.name || spirit.name, description: entry ? describe(entry, stars) : null };
}

/**
 * A kibo's signature move (特技) as configured (`build`: level, sourceLevel, skillLevel,
 * potential): its name, skill level, cooldown in ms and description, where the numbers that
 * follow the kibo's panel are worked out from the panel the potential section shows.
 */
export function kiboSignature(kibo, build, catalog, texts) {
  const level = kiboSkillLevel(kibo, build.sourceLevel, build.skillLevel);
  const entry = texts?.kibo?.[kibo.id]?.signature;
  const stats = entry && (entry.scaled || entry.scales) ? kiboStats(kibo, build, catalog.potentialTiers) : null;
  return {
    name: kibo.activeSkill || entry?.name || '',
    level,
    cooldown: kibo.cooldown,
    description: entry ? describe(entry, level, stats ? { kibo, stats } : null) : null,
  };
}

/** A kibo's traits (特性) in the catalog's order, each with what it does: [{name, description}]. */
export function kiboTraits(kibo, texts) {
  const own = texts?.kibo?.[kibo.id]?.traits ?? {};
  return kibo.traits.map((name) => ({ name, description: own[name] ? describe(own[name], 1) : null }));
}
