// React bindings for the game's descriptions (data/descriptions.js), which load on first use.
import { useEffect, useSyncExternalStore } from 'react';
import { loadSkillTexts, loadedSkillTexts, subscribeSkillTexts } from '../data/descriptions.js';

/** The descriptions, null while they load; using the hook starts loading them. */
export function useSkillTexts() {
  const texts = useSyncExternalStore(subscribeSkillTexts, loadedSkillTexts);
  useEffect(() => {
    if (!texts) loadSkillTexts().catch(() => {});
  }, [texts]);
  return texts;
}

/** Start loading the descriptions ahead of time, when the browser has a moment. */
export function prefetchSkillTexts() {
  const load = () => loadSkillTexts().catch(() => {});
  if (typeof window.requestIdleCallback === 'function') window.requestIdleCallback(load, { timeout: 4000 });
  else setTimeout(load, 1500);
}
