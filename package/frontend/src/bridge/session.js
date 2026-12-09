// React bindings for the data layer's session. Components import state and
// actions from here; they never reach into the HTTP client or raw responses.
import { useSyncExternalStore } from 'react';
import { session, isStale, currentRequest } from '../data/session.js';

export { start, compute, teamActions, sequenceActions, prefActions } from '../data/session.js';

/** Subscribe to one slice of the session. The selector must return a stable value. */
export function useSession(selector) {
  return useSyncExternalStore(session.subscribe, () => selector(session.get()));
}

export const useCatalog = () => useSession((s) => s.catalog);
export const useCatalogModel = () => useSession((s) => s.catalog.model);
export const useTeam = () => useSession((s) => s.team);
export const useSequence = () => useSession((s) => s.sequence);
export const useComposer = () => useSession((s) => s.composer);
export const useRun = () => useSession((s) => s.run);
export const usePrefs = () => useSession((s) => s.prefs);
export const useStale = () => useSession((s) => isStale(s));
export const useCanUndo = () => useSession((s) => s.history.past.length > 0);
export const useCanRedo = () => useSession((s) => s.history.future.length > 0);
export const useInvalidInputs = () => useSession((s) => currentRequest(s).invalid);
/** How many saved teams have failed to load since the page opened. */
export const useLoadFailures = () => useSession((s) => s.loadFailures);
