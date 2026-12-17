// Small interface hooks that do not touch application data.
import { useEffect, useRef, useState, useSyncExternalStore } from 'react';
import { getLanguage, subscribeLanguage } from '../i18n/index.js';

export function useLanguage() {
  return useSyncExternalStore(subscribeLanguage, getLanguage);
}

export function useMediaQuery(query) {
  return useSyncExternalStore(
    (notify) => {
      const list = window.matchMedia(query);
      list.addEventListener('change', notify);
      return () => list.removeEventListener('change', notify);
    },
    () => window.matchMedia(query).matches,
  );
}

/** The screen's device pixel ratio; it follows browser zoom and moves between screens. */
export function useDevicePixelRatio() {
  return useSyncExternalStore(
    (notify) => {
      let list = null;
      const onChange = () => {
        watch();
        notify();
      };
      const watch = () => {
        list?.removeEventListener('change', onChange);
        list = window.matchMedia(`(resolution: ${window.devicePixelRatio}dppx)`);
        list.addEventListener('change', onChange);
      };
      watch();
      return () => list?.removeEventListener('change', onChange);
    },
    () => window.devicePixelRatio || 1,
  );
}

export const useIsMobile = () => useMediaQuery('(max-width: 759px)');
export const useIsDesktop = () => useMediaQuery('(min-width: 1180px)');
export const useReducedMotion = () => useMediaQuery('(prefers-reduced-motion: reduce)');

// The part of the page the keyboard is working with: the last one pressed in
// ([data-zone] marks them), or the last one a shortcut was used in. Keys that two parts
// both use (Shift + arrows) go to this one.
let zone = 'composer';
let zoneChanges = 0;
export const hotkeyZone = () => zone;
export const setHotkeyZone = (next) => {
  zone = next;
  zoneChanges++;
};
if (typeof document !== 'undefined') {
  document.addEventListener(
    'pointerdown',
    (event) => {
      const part = event.target instanceof Element ? event.target.closest('[data-zone]') : null;
      if (part) setHotkeyZone(part.dataset.zone);
    },
    true,
  );
}

/** Whether the keyboard event comes from a text field, where keys type. */
export function isTyping(event) {
  const target = event.target;
  return target instanceof HTMLElement && (target.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(target.tagName));
}

export const isModalOpen = () => Boolean(document.querySelector('[data-modal-open="true"]'));

/**
 * Put text on the system clipboard from a click. Pages served over plain HTTP (another
 * device on the network) have no Clipboard API, so a hidden field is copied instead.
 */
export function copyText(text) {
  if (window.isSecureContext && navigator.clipboard?.writeText) {
    navigator.clipboard.writeText(text).catch(() => {});
    return;
  }
  const field = Object.assign(document.createElement('textarea'), { value: text, readOnly: true });
  field.style.cssText = 'position:fixed;top:0;left:0;width:1px;height:1px;opacity:0;pointer-events:none';
  const focused = document.activeElement;
  document.body.append(field);
  field.focus({ preventScroll: true });
  field.select();
  try {
    document.execCommand('copy');
  } catch {
    /* not allowed here: the copy stays in the editor only */
  }
  field.remove();
  if (focused instanceof HTMLElement) focused.focus({ preventScroll: true });
}

/**
 * Global keyboard shortcuts. `bindings` maps "mod+shift+alt+key" combinations
 * (modifiers in that order), e.g. "mod+z", "mod+shift+z", "j" or "Backspace".
 * Typing in a field and open dialogs are ignored. A handler that returns false leaves
 * the key alone (not handled, default not prevented). With `zone`, each handled key
 * makes that part of the page the keyboard's (see hotkeyZone), unless the handler
 * passed it on with setHotkeyZone.
 */
export function useHotkeys(bindings, enabled = true, { zone: own } = {}) {
  const ref = useRef(bindings);
  ref.current = bindings;
  useEffect(() => {
    if (!enabled) return undefined;
    const onKey = (event) => {
      if (isTyping(event) || isModalOpen()) return;
      const parts = [];
      if (event.ctrlKey || event.metaKey) parts.push('mod');
      if (event.shiftKey) parts.push('shift');
      if (event.altKey) parts.push('alt');
      parts.push(event.key.length === 1 ? event.key.toLowerCase() : event.key);
      const handler = ref.current[parts.join('+')];
      if (!handler) return;
      const changes = zoneChanges;
      if (handler(event) === false) return;
      if (own && zoneChanges === changes) zone = own;
      event.preventDefault();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [enabled, own]);
}

// Bringing a result into view after it changes from elsewhere (a restored run). A
// request made before the calculator page is on screen waits for it to mount.
let revealPending = false;
const revealListeners = new Set();

export function revealReplay() {
  revealPending = true;
  revealListeners.forEach((fn) => fn());
}

/** Calls `handler` whenever the replay should be brought into view (while `enabled`). */
export function useRevealReplay(handler, enabled = true) {
  const ref = useRef(handler);
  ref.current = handler;
  useEffect(() => {
    if (!enabled) return undefined;
    const run = () => {
      if (!revealPending) return;
      revealPending = false;
      ref.current();
    };
    revealListeners.add(run);
    run();
    return () => revealListeners.delete(run);
  }, [enabled]);
}

/** A value that trails its input by `delay` ms. */
export function useDebounced(value, delay) {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const timer = setTimeout(() => setDebounced(value), delay);
    return () => clearTimeout(timer);
  }, [value, delay]);
  return debounced;
}

/** Element size via ResizeObserver. */
export function useElementSize() {
  const ref = useRef(null);
  const [size, setSize] = useState({ width: 0, height: 0 });
  useEffect(() => {
    const element = ref.current;
    if (!element) return undefined;
    const observer = new ResizeObserver(([entry]) => {
      const { width, height } = entry.contentRect;
      setSize((s) => (s.width === width && s.height === height ? s : { width, height }));
    });
    observer.observe(element);
    return () => observer.disconnect();
  }, []);
  return [ref, size];
}
