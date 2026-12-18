// React bindings for the data layer's session. Components import state and
// actions from here; they never reach into the HTTP client or raw responses.
import { useSyncExternalStore } from 'react';
import { session, isStale, currentRequest, transferActions } from '../data/session.js';
import { AXES, DEFAULT_AXIS } from '../data/timeAxis.js';
import { useIsMobile } from './ui.js';

export { start, compute, teamActions, sequenceActions, prefActions } from '../data/session.js';

/** Save the working team and its rotation as a team file; false while the team is empty. */
export function exportTeamFile() {
  const file = transferActions.exportTeam();
  if (!file) return false;
  const url = URL.createObjectURL(new Blob([file.text], { type: 'application/json' }));
  const link = Object.assign(document.createElement('a'), { href: url, download: file.name });
  document.body.append(link);
  link.click();
  link.remove();
  // Some browsers start reading the file only after the click returns.
  setTimeout(() => URL.revokeObjectURL(url), 10000);
  return true;
}

/** Load a team file into the editor: resolves to {undo} or {failure: 'unreadable' | 'expired'}. */
export const importTeamFile = (file) => transferActions.importTeam(file).catch(() => ({ failure: 'unreadable' }));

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
/** Whether the editor holds copied inputs to paste. */
export const useCanPaste = () => useSession((s) => Boolean(s.clipboard?.length));
export const useCanUndo = () => useSession((s) => s.history.past.length > 0);
export const useCanRedo = () => useSession((s) => s.history.future.length > 0);
export const useInvalidInputs = () => useSession((s) => currentRequest(s).invalid);
/** How many saved teams have failed to load since the page opened. */
export const useLoadFailures = () => useSession((s) => s.loadFailures);

/** Columns in the equipment pickers: the user's choice, otherwise two on wider screens and one on phones. */
export function useItemColumns() {
  const chosen = useSession((s) => s.prefs.itemColumns);
  const mobile = useIsMobile();
  return chosen === 1 || chosen === 2 ? chosen : mobile ? 1 : 2;
}

/** The timeline every time is read on: 'dungeon' unless the user picked 'global'. */
export function useTimeAxisKind() {
  const chosen = useSession((s) => s.prefs.timeAxis);
  return AXES.includes(chosen) ? chosen : DEFAULT_AXIS;
}

/** The chosen timeline of a model that has both ({axes}: a replay or the composer's model). */
export function useTimeAxis(model) {
  const kind = useTimeAxisKind();
  return model?.axes?.[kind] ?? null;
}
