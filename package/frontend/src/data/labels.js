// Readable names for backend keys, resolved through the locale glossary.
import { t, tOr } from '../i18n/index.js';
import { trim } from './format.js';

export const elementLabel = (element) => tOr(`glossary.element.${element}`, element ?? '');
export const roleLabel = (role) => (role ? tOr(`glossary.role.${role}`, role) : t('editor.passiveAny'));
export const itemSlotLabel = (slot) => tOr(`glossary.itemSlot.${slot}`, slot);
export const rarityLabel = (rarity) => tOr(`glossary.rarity.${rarity}`, rarity ?? '');
/** The tier of a kibo factor: 卓越 / 优良 / 普通 for innate factors, 闪光 for flash ones. */
export const factorTierLabel = (factor) => (factor.kind === 'flash' ? t('glossary.factorTier.flash') : tOr(`glossary.factorTier.${factor.rarity}`, factor.rarity ?? ''));

/**
 * What a kibo factor does: the glossary's wording where it has one (filled in with the
 * factor's own values, so the numbers stay the backend's), else the catalog's.
 */
export function factorDescription(factor) {
  const params = {};
  for (const [key, value] of Object.entries(factor.values ?? {})) {
    params[key] = trim(value, 2);
    if (key.endsWith('Ms')) params[`${key.slice(0, -2)}Seconds`] = trim(value / 1000, 2);
  }
  return tOr(`glossary.factorDescription.${factor.id}`, factor.description, params);
}
/** "光属性伤害"; weapons whose element is "none" boost element-less hits instead. */
export const elementBonusLabel = (element) => (element === 'none' ? t('editor.noElementBonus') : t('editor.elementBonus', { element: elementLabel(element) }));
export const statLabel = (field) => tOr(`glossary.stat.${field}`, field);
export const panelLabel = (field) => tOr(`glossary.panel.${field}`, field);
export const modifierLabel = (field) => tOr(`glossary.modifier.${field}`, field);
export const actionLabel = (action) => tOr(`action.${action}`, action);
export const sourceKindLabel = (kind) => tOr(`glossary.source.${kind}`, kind);
export const targetLabel = (target) => tOr(`glossary.target.${target}`, target);

const PATTERNS = [
  [/^light(\d)$/, 'lightN'],
  [/^heavy(\d)$/, 'heavyN'],
  [/^flurry(\d)$/, 'flurryN'],
  [/^chase(\d)$/, 'chaseN'],
  [/^coffin(\d)$/, 'coffinN'],
  [/^heavyEarth(\d)$/, 'heavyEarthN'],
  [/^heavyLight(\d)$/, 'heavyLightN'],
  [/^empowered(\d)$/, 'empoweredN'],
];

/** Label for one entry of a character's skill or resource table. */
export function characterSkillLabel(characterId, key) {
  const own = tOr(`glossary.characterSkill.${characterId}.${key}`, null);
  if (own) return own;
  const suffix = key.match(/^(.+?)(Break|Ignite|Tail|First|Hit)$/);
  if (suffix) return `${characterSkillLabel(characterId, suffix[1])} · ${t(`glossary.skillSuffix.${suffix[2]}`)}`;
  const base = tOr(`glossary.skill.${key}`, null);
  if (base) return base;
  for (const [pattern, name] of PATTERNS) {
    const match = key.match(pattern);
    if (match) return t(`glossary.skillPattern.${name}`, { n: match[1] });
  }
  return humanize(key);
}

/**
 * Label for an entry of a character's resource table (回能与削韧). A key it shares with the
 * skill table can stand for only part of that skill here, such as its first hit.
 */
export function characterResourceLabel(characterId, key) {
  return tOr(`glossary.characterResource.${characterId}.${key}`, null) ?? characterSkillLabel(characterId, key);
}

// Which skill a table entry belongs to, for grouping in the codex.
const GROUP_OVERRIDES = {
  lanxiangzi: { coffin1: 'e', coffin2: 'e', coffin3: 'e', shock: 'e', summonShock: 'e' },
  abi: { vulnerability: 'q' },
  luluka: { defense: 'normal', wisdomCrit: 'e', courageCrit: 'q', arrival: 'q', bite: 'q', tear: 'q', icicle: 'q' },
  midi: { hunted: 'normal', orb: 'normal' },
  katalu: { counterShield: 'normal', vulnerability: 'e', willShield: 'q' },
  misha: { thorns: 'normal' },
  xifuliya: { lumiLight: 'normal', lumiHeavy: 'normal', lumiE: 'e', bloom: 'other' },
  xinglinzhe: { thrust: 'normal' },
  hanyouyou: { fireworks: 'other' },
  jisebeilu: { breakAttack: 'q' },
  xiaer: { spear: 'normal', spearMarked: 'normal', spearEnhanced: 'normal', combo: 'normal' },
  moyin: { follow: 'normal' },
};

export function skillGroup(characterId, key) {
  const own = GROUP_OVERRIDES[characterId]?.[key];
  if (own) return own;
  if (/^(light|heavy|bonded|special|empowered|flurry|chase|derived|chargedHeavy)/.test(key)) return 'normal';
  if (key === 'e' || /^e[A-Z0-9]/.test(key)) return 'e';
  if (key === 'q' || /^q[A-Z]/.test(key)) return 'q';
  if (/^(entry|exit)/.test(key)) return 'carry';
  return 'other';
}

/** Label and unit for a spirit or kibo skill field. A kibo may name a field its own way (glossary.kiboSkill). */
export function gearSkillLabel(key, kiboId) {
  const label = (kiboId && tOr(`glossary.kiboSkill.${kiboId}.${key}`, null)) || tOr(`glossary.gearSkill.${key}`, null) || humanize(key);
  return { label, unit: gearSkillUnit(key) };
}

// Counts of how often something happens; counts of things (水柱数量…) take no unit.
const TIMES = /^(hits|ticks|dashCount|hitCount|beamCount)$|(Hits|Ticks|BeforeFinal)$/;
// Fields that say whether something applies rather than how much.
const FLAGS = new Set(['kiboControlImmunity']);

export function gearSkillUnit(key) {
  if (/Percent/.test(key) || key === 'attack' || key === 'earthDamagePerStack') return t('glossary.unit.percent');
  if (/(Seconds|Ms)$/.test(key)) return t('glossary.unit.seconds');
  if (/Frames(PerStack)?$/.test(key)) return t('glossary.unit.frames');
  if (/Stacks$/.test(key)) return t('glossary.unit.stacks');
  if (/Marks(Consumed)?$/.test(key)) return t('glossary.unit.marks');
  if (key === 'energy') return t('glossary.unit.points');
  if (TIMES.test(key)) return t('glossary.unit.count');
  return '';
}

/** A field's value in the unit gearSkillUnit names: milliseconds read as seconds. */
export const gearSkillValue = (key, value) => (/Ms$/.test(key) ? value / 1000 : value);
export const isGearFlag = (key) => FLAGS.has(key);

function humanize(key) {
  return key.replace(/([a-z])([A-Z0-9])/g, '$1 $2');
}
