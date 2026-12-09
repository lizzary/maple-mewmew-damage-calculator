// Display helpers for catalog numbers (presentation only).
import { FRACTION_FIELDS, isMissing } from '../../../data/catalog.js';
import { gearSkillLabel, statLabel } from '../../../data/labels.js';
import { percent, trim, number } from '../../../data/format.js';
import { t } from '../../../i18n/index.js';

export function statText(field, value) {
  if (isMissing(value)) return t('common.missing');
  if (FRACTION_FIELDS.has(field)) return percent(value, 2);
  return number(value, Number.isInteger(value) ? 0 : 1);
}

export function statRows(panel, fields, { skipZero = true } = {}) {
  return fields
    .filter((field) => panel && field in panel && !(skipZero && panel[field] === 0))
    .map((field) => ({ key: field, label: statLabel(field), value: statText(field, panel[field]), missing: isMissing(panel[field]) }));
}

export function gearValueText(key, value) {
  if (value == null) return '—';
  if (isMissing(value)) return t('common.missing');
  return `${trim(value, 2)}${gearSkillLabel(key).unit}`;
}
