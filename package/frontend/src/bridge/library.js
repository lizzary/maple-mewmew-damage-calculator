// React bindings for team history and favorites, and for the panel that lists them.
import { useSyncExternalStore } from 'react';
import { library } from '../data/library.js';
import { createStore } from '../data/store.js';

export { libraryActions } from '../data/session.js';
export { HISTORY_LIMIT, NAME_LIMIT, defaultName, summaryDuration } from '../data/library.js';

export const useLibrary = () => useSyncExternalStore(library.subscribe, library.get);

/** The favorite kept for a run fingerprint, or null. */
export const useFavorite = (hash) => useSyncExternalStore(library.subscribe, () => (hash ? (library.get().favorites.find((f) => f.hash === hash) ?? null) : null));

// The panel opens from the header and from the replay, so its state lives here.
const panel = createStore({ open: false, tab: 'history' });
export const useLibraryPanel = () => useSyncExternalStore(panel.subscribe, panel.get);
export const showLibrary = (tab = 'history') => panel.set({ open: true, tab });
export const hideLibrary = () => panel.set((s) => (s.open ? { ...s, open: false } : s));
export const setLibraryTab = (tab) => panel.set((s) => (s.tab === tab ? s : { ...s, tab }));
