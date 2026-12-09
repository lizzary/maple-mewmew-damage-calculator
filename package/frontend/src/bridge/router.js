// Client-side routes. The Go server answers every extensionless path with index.html.
import { useSyncExternalStore } from 'react';

const listeners = new Set();
const notify = () => listeners.forEach((fn) => fn());
if (typeof window !== 'undefined') window.addEventListener('popstate', notify);

const subscribe = (fn) => {
  listeners.add(fn);
  return () => listeners.delete(fn);
};
const read = () => window.location.pathname;

export function useRoute() {
  const path = useSyncExternalStore(subscribe, read);
  const [, page = '', ...rest] = path.split('/');
  return { path, page: page || 'calculator', rest };
}

export function navigate(to) {
  if (to === window.location.pathname) return;
  const go = () => {
    window.history.pushState(null, '', to);
    notify();
    window.scrollTo({ top: 0 });
  };
  if (document.startViewTransition && !window.matchMedia('(prefers-reduced-motion: reduce)').matches) document.startViewTransition(go);
  else go();
}
