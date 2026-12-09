// React binding for program updates (local mode only).
import { useSyncExternalStore } from 'react';
import { updates } from '../data/updates.js';

export { checkForUpdates, installUpdate, markNotified, updatesSupported } from '../data/updates.js';

export const useUpdates = () => useSyncExternalStore(updates.subscribe, updates.get);
