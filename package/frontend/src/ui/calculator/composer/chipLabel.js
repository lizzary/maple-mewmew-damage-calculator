// How a rotation input is named on its chip (presentation only).
import { t } from '../../../i18n/index.js';
import { familyName, jointStrikeMove } from '../../../data/catalog.js';

/** Short label: the resolved move without its family prefix, else the input kind. A joint strike reads as its kibo's move. */
export function chipLabel(input, step, character) {
  if (input.action === 'switch') return null;
  const cast = step?.casts?.find((c) => c.input === input.action || input.action === 'kibo') ?? step?.casts?.[0];
  const name = cast?.name;
  if (!name) return t(`action.${input.action}`);
  if (input.action === 'jointStrike') return jointStrikeMove(name);
  const family = character?.normalAttack || familyName(name);
  if (family && name.startsWith(`${family}·`)) return name.slice(family.length + 1);
  return name;
}

export function seconds(ms) {
  return ms == null ? '—' : `${(ms / 1000).toFixed(2)}s`;
}
