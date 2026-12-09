// Program updates in local mode. The Go server compares its version with the latest
// GitHub Release and can replace itself with it and restart. API-mode builds never
// call these endpoints: an API-only backend refuses them.
import { createStore } from './store.js';
import { api } from './api.js';
import { apiMode } from './endpoint.js';

const CACHE_KEY = 'maple.updates.v1';
/** Silent checks on page load run at most this often; opening the panel always checks. */
const RECHECK_AFTER = 6 * 60 * 60 * 1000;
const POLL_EVERY = 800;
const POLL_TIMEOUT = 2500;
const RESTART_TIMEOUT = 3 * 60 * 1000;
const RELOAD_DELAY = 1400;

/** Whether this build offers program updates at all. */
export const updatesSupported = !apiMode;

/**
 * status: idle | checking | current | available | installing | restarting | updated | error
 * error: {kind: 'forbidden' | 'busy' | 'github' | 'install' | 'offline' | 'timeout' | 'server', message}
 * allowed: false once the server refused this client (the page was not opened on its computer).
 */
export const updates = createStore({
  status: 'idle',
  current: null,
  latest: null,
  checkedAt: null,
  error: null,
  allowed: true,
  notified: null,
});

const patch = (part) => updates.set((s) => ({ ...s, ...part }));
const sameVersion = (a, b) => Boolean(a && b) && a.replace(/^v/i, '') === b.replace(/^v/i, '');

function readCache() {
  try {
    return JSON.parse(localStorage.getItem(CACHE_KEY)) ?? null;
  } catch {
    return null;
  }
}

function writeCache() {
  const { current, latest, checkedAt, allowed, notified, status } = updates.get();
  try {
    localStorage.setItem(CACHE_KEY, JSON.stringify({ current, latest, checkedAt, allowed, notified, available: status === 'available' }));
  } catch {
    /* storage full or disabled */
  }
}

function describe(error) {
  if (error?.offline) return { kind: 'offline', message: '' };
  const message = error?.reason ?? error?.message ?? String(error);
  switch (error?.status) {
    case 403:
      return { kind: 'forbidden', message };
    case 409:
      return { kind: 'busy', message };
    case 502:
      return { kind: 'github', message };
    case 500:
      return { kind: 'install', message };
    default:
      return { kind: 'server', message };
  }
}

function applyRelease(release) {
  patch({
    status: release.updateAvailable ? 'available' : 'current',
    current: release.currentVersion ?? updates.get().current,
    latest: release.latestVersion ?? null,
    checkedAt: Date.now(),
    error: null,
    allowed: true,
  });
  writeCache();
}

let checking = null;

/**
 * Ask the server for the latest release. A silent check (on page load) leaves the
 * previous state alone when it fails, except that a refusal hides the controls.
 */
export function checkForUpdates({ silent = false } = {}) {
  if (!updatesSupported) return Promise.resolve();
  const { status } = updates.get();
  if (status === 'installing' || status === 'restarting' || status === 'updated') return Promise.resolve();
  if (checking) return checking;
  const before = updates.get();
  patch({ status: 'checking', error: silent ? before.error : null });
  checking = api
    .checkUpdate()
    .then(applyRelease)
    .catch((error) => {
      const described = describe(error);
      if (described.kind === 'forbidden') {
        patch({ status: before.status === 'checking' ? 'idle' : before.status, allowed: false, error: described });
        writeCache();
      } else if (silent) patch({ status: before.status === 'checking' ? 'idle' : before.status });
      else patch({ status: 'error', error: described });
    })
    .finally(() => {
      checking = null;
    });
  return checking;
}

/** Restore what the last visit learned, then check quietly when that is old or the server changed. */
export async function startUpdates() {
  if (!updatesSupported) return;
  const cache = readCache();
  if (cache) {
    patch({
      status: cache.latest ? (cache.available ? 'available' : 'current') : 'idle',
      current: cache.current ?? null,
      latest: cache.latest ?? null,
      checkedAt: cache.checkedAt ?? null,
      allowed: cache.allowed !== false,
      notified: cache.notified ?? null,
    });
  }
  let running = null;
  try {
    running = (await api.version())?.version ?? null;
  } catch {
    /* an older server without /api/version: rely on the check below */
  }
  const state = updates.get();
  const changed = running && !sameVersion(running, state.current);
  if (running) patch({ current: running });
  if (changed || !state.checkedAt || Date.now() - state.checkedAt > RECHECK_AFTER) await checkForUpdates({ silent: true });
}

/** Remember that the user has been told about this release. */
export function markNotified(version) {
  if (!version || updates.get().notified === version) return;
  patch({ notified: version });
  writeCache();
}

/**
 * Download, verify and hand the release to the installer. The server then exits,
 * the installer swaps the files and starts the new program; the page reloads when
 * the new version answers.
 */
export async function installUpdate() {
  if (!updatesSupported) return;
  const { status, current } = updates.get();
  if (status === 'installing' || status === 'restarting' || status === 'updated') return;
  patch({ status: 'installing', error: null });
  try {
    const { status: code, data } = await api.installUpdate();
    if (code !== 202) {
      applyRelease(data ?? {});
      return;
    }
    patch({ status: 'restarting', latest: data?.latestVersion ?? updates.get().latest });
  } catch (error) {
    const described = describe(error);
    // Another tab already started this update: wait for the same restart.
    if (described.kind !== 'busy') {
      patch({ status: 'error', error: described, allowed: described.kind !== 'forbidden' });
      return;
    }
    patch({ status: 'restarting' });
  }
  await waitForRestart(current, updates.get().latest);
}

// The old server keeps answering while it drains requests, so only a different
// version (or the expected one, when the old one is unknown) means the restart is done.
async function waitForRestart(previous, expected) {
  const deadline = Date.now() + RESTART_TIMEOUT;
  while (Date.now() < deadline) {
    await new Promise((resolve) => setTimeout(resolve, POLL_EVERY));
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), POLL_TIMEOUT);
    let version = null;
    try {
      version = (await api.version(controller.signal))?.version ?? null;
    } catch {
      /* down while the installer works */
    } finally {
      clearTimeout(timer);
    }
    if (version && (previous ? !sameVersion(version, previous) : sameVersion(version, expected))) {
      patch({ status: 'updated', current: version, checkedAt: null, error: null });
      writeCache();
      setTimeout(() => window.location.reload(), RELOAD_DELAY);
      return;
    }
  }
  patch({ status: 'error', error: { kind: 'timeout', message: '' } });
}
