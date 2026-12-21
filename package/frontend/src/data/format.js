// Number and time formatting for the current interface language.
import { getLanguage, t } from '../i18n/index.js';

const cache = new Map();
function formatter(options) {
  const key = getLanguage() + JSON.stringify(options);
  if (!cache.has(key)) cache.set(key, new Intl.NumberFormat(getLanguage(), options));
  return cache.get(key);
}

/** Whole or fixed-precision number with grouping, e.g. 137,602.97. */
export function number(value, digits = 0) {
  if (value == null || Number.isNaN(value)) return '—';
  return formatter({ minimumFractionDigits: digits, maximumFractionDigits: digits }).format(value);
}

/** Compact number for axes and tight spaces: 13.8万 / 13.8K. */
export function compact(value) {
  if (value == null || Number.isNaN(value)) return '—';
  return formatter({ notation: 'compact', maximumFractionDigits: 1 }).format(value);
}

/** Up to `digits` decimals, trailing zeros dropped: 64.5, 12, 0.35. */
export function trim(value, digits = 2) {
  if (value == null || Number.isNaN(value)) return '—';
  return formatter({ maximumFractionDigits: digits }).format(value);
}

/** A fraction as a percentage: 0.645 -> 64.5%. */
export function percent(fraction, digits = 1) {
  if (fraction == null || Number.isNaN(fraction)) return '—';
  return `${trim(fraction * 100, digits)}%`;
}

/** A signed fraction as a percentage: +5.4% / −3%. */
export function signedPercent(fraction, digits = 1) {
  const sign = fraction < 0 ? '−' : '+';
  return `${sign}${trim(Math.abs(fraction) * 100, digits)}%`;
}

/** Milliseconds as seconds with one decimal: 7.5s. */
export function seconds(ms, digits = 1) {
  if (ms == null) return '—';
  return `${(ms / 1000).toFixed(digits)}s`;
}

/**
 * Time left on a countdown in seconds, rounded up to a tenth: 83 ms reads 0.1, so a
 * cooldown reads 0 only once it is over.
 */
export const countdown = (ms) => Math.ceil(Math.max(0, ms) / 100) / 10;

/**
 * Energy rounded down to a tenth: 99.96 is not yet the full gauge a 星决技 or a kibo's
 * signature move needs, so it never reads 100.
 */
export const floorTenth = (energy) => Math.floor(energy * 10 + 1e-6) / 10;

/** Milliseconds as a clock: 0:07.50. */
export function clock(ms) {
  const total = Math.max(0, Math.round(ms));
  const minutes = Math.floor(total / 60000);
  const secs = Math.floor((total % 60000) / 1000);
  const hundredths = Math.floor((total % 1000) / 10);
  return `${minutes}:${String(secs).padStart(2, '0')}.${String(hundredths).padStart(2, '0')}`;
}

const dateCache = new Map();
function dateFormatter(options) {
  const key = getLanguage() + JSON.stringify(options);
  if (!dateCache.has(key)) dateCache.set(key, new Intl.DateTimeFormat(getLanguage(), options));
  return dateCache.get(key);
}

/** Midnight before a moment, local time. */
export function startOfDay(ms) {
  const day = new Date(ms);
  day.setHours(0, 0, 0, 0);
  return day.getTime();
}

/** Clock time of a moment: 14:32. */
export const timeOfDay = (ms) => dateFormatter({ hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }).format(ms);

/** The day of a moment: 今天, 昨天, 12月5日周四, or 2025年12月5日 in another year. */
export function dayLabel(ms, now = Date.now()) {
  const days = Math.round((startOfDay(now) - startOfDay(ms)) / 86400000);
  if (days === 0) return t('time.today');
  if (days === 1) return t('time.yesterday');
  const sameYear = new Date(ms).getFullYear() === new Date(now).getFullYear();
  return dateFormatter(sameYear ? { month: 'long', day: 'numeric', weekday: 'short' } : { year: 'numeric', month: 'long', day: 'numeric' }).format(ms);
}

/** A moment by day and time: 今天 14:32. */
export const dayAndTime = (ms, now) => `${dayLabel(ms, now)} ${timeOfDay(ms)}`;
