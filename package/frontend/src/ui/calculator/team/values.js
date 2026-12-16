// Display helpers for catalog numbers (presentation only).
import { FRACTION_FIELDS, isMissing } from '../../../data/catalog.js';
import { gearSkillUnit, gearSkillValue, isGearFlag, statLabel } from '../../../data/labels.js';
import { percent, trim, number } from '../../../data/format.js';
import { t } from '../../../i18n/index.js';

export function statText(field, value) {
  if (isMissing(value)) return t('common.missing');
  if (FRACTION_FIELDS.has(field)) return percent(value, 2);
  return number(value, Number.isInteger(value) ? 0 : 1);
}

/** What a rank adds to a base stat: "+900", or "0" when it adds nothing. */
export function rankIncrement(field, value) {
  return value > 0 ? `+${statText(field, value)}` : statText(field, value);
}

export function statRows(panel, fields, { skipZero = true } = {}) {
  return fields
    .filter((field) => panel && field in panel && !(skipZero && panel[field] === 0))
    .map((field) => ({ key: field, label: statLabel(field), value: statText(field, panel[field]), missing: isMissing(panel[field]) }));
}

export function gearValueText(key, value) {
  if (value == null) return '—';
  if (isMissing(value)) return t('common.missing');
  if (isGearFlag(key)) return t(value ? 'common.yes' : 'common.no');
  return `${trim(gearSkillValue(key, value), 2)}${gearSkillUnit(key)}`;
}
