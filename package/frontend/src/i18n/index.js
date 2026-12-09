// Interface language. Simplified Chinese is complete; any key missing from
// another locale falls back to it, so a partial translation never breaks a page.
import zhCN from './locales/zh-CN/index.js';
import en from './locales/en/index.js';

const STORAGE_KEY = 'maple.lang';
const FALLBACK = 'zh-CN';

export const LANGUAGES = [
  { code: 'zh-CN', label: '简体中文', short: '中' },
  { code: 'en', label: 'English', short: 'EN', inProgress: true },
];

const messages = { 'zh-CN': zhCN, en };
const listeners = new Set();

function detect() {
  try {
    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved && messages[saved]) return saved;
  } catch {
    /* storage unavailable */
  }
  return FALLBACK;
}

let current = typeof window === 'undefined' ? FALLBACK : detect();

export function getLanguage() {
  return current;
}

export function setLanguage(code) {
  if (!messages[code] || code === current) return;
  current = code;
  try {
    localStorage.setItem(STORAGE_KEY, code);
  } catch {
    /* storage unavailable */
  }
  if (typeof document !== 'undefined') document.documentElement.lang = code;
  listeners.forEach((fn) => fn(code));
}

export function subscribeLanguage(fn) {
  listeners.add(fn);
  return () => listeners.delete(fn);
}

function lookup(table, key) {
  let node = table;
  for (const part of key.split('.')) {
    if (node == null || typeof node !== 'object') return undefined;
    node = node[part];
  }
  return node;
}

function resolve(key) {
  const value = lookup(messages[current], key);
  if (value !== undefined && value !== '' && value !== null) return value;
  return lookup(messages[FALLBACK], key);
}

/** Translate a dotted key. `{name}` placeholders are filled from params. */
export function t(key, params) {
  const value = resolve(key);
  if (typeof value !== 'string') return value === undefined ? key : value;
  if (!params) return value;
  return value.replace(/\{(\w+)\}/g, (match, name) => (params[name] ?? match).toString());
}

/** Translate a key when it exists, otherwise return the fallback (used for data-driven labels). */
export function tOr(key, fallback, params) {
  const value = resolve(key);
  return typeof value === 'string' ? t(key, params) : fallback;
}

/** Return a raw dictionary from the locale, e.g. a glossary table. */
export function dictionary(key) {
  const own = lookup(messages[current], key);
  const base = lookup(messages[FALLBACK], key);
  if (own && typeof own === 'object' && base && typeof base === 'object') return { ...base, ...pruneEmpty(own) };
  return own ?? base ?? {};
}

function pruneEmpty(table) {
  return Object.fromEntries(Object.entries(table).filter(([, v]) => v !== '' && v != null));
}

if (typeof document !== 'undefined') document.documentElement.lang = current;
