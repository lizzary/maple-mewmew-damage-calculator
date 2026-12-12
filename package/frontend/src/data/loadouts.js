// Each character's last loadout (level, rank, tuning, spirit, kibo and equipment), saved in this
// browser the moment it changes, so a character taken out of the team comes back as they
// were. The records are team members, one per character, in the `loadouts` store of
// db.js, and never leave the device. They are kept here unchecked: the session reads one
// back through `loadLoadout` in team.js and starts the character afresh when it no
// longer fits the catalog.
import { indexedStorage, memoryStorage } from './db.js';

const STORE = 'loadouts';

let storage = null;
let opening = null;
let channel = null;
/** Character ID -> the member last saved for them. */
let saved = new Map();
/** Saves not yet handed to the database, and those being written now, by character ID. */
let pending = new Map();
let writing = new Map();
let flushing = null;

/** Open the browser database once and read every saved loadout; `storage` replaces it (tests). */
export function startLoadouts({ storage: given } = {}) {
  if (opening && !given) return opening;
  opening = (async () => {
    try {
      storage = given ?? (await indexedStorage());
    } catch (error) {
      console.warn('Character loadouts will last only while this page is open:', error);
      storage = memoryStorage();
    }
    await reload();
    if (storage.persistent) listen();
  })();
  return opening;
}

/** Read the store again. Saves this page has not finished writing are newer than what it holds. */
async function reload() {
  const records = await storage.list(STORE).catch(() => []);
  saved = new Map(records.filter((member) => typeof member?.id === 'string').map((member) => [member.id, member]));
  for (const [id, member] of [...writing, ...pending]) saved.set(id, member);
}

// Other tabs of the calculator share the database: each write tells them to read it again.
function listen() {
  if (channel || typeof BroadcastChannel !== 'function') return;
  channel = new BroadcastChannel('maple.loadouts');
  channel.onmessage = () => {
    reload().catch(() => {});
  };
}

/** The member last saved for a character, exactly as stored, or null. */
export const recall = (id) => saved.get(id) ?? null;

const same = (a, b) => a === b || (a != null && b != null && JSON.stringify(a) === JSON.stringify(b));

/** Keep a member's loadout as their character's from now on, and write it to the database at once. */
export function remember(member) {
  if (same(saved.get(member.id), member)) return;
  saved.set(member.id, member);
  pending.set(member.id, member);
  flush();
}

// One write at a time; saves made meanwhile go out together in the next one.
function flush() {
  if (flushing) return;
  flushing = (async () => {
    await startLoadouts();
    while (pending.size) {
      writing = pending;
      pending = new Map();
      try {
        await storage.apply([...writing.values()].map((member) => ({ store: STORE, put: member })));
        // A reload while this was on its way may have put another tab's older save in its place.
        for (const [id, member] of writing) if (!pending.has(id)) saved.set(id, member);
        channel?.postMessage('changed');
      } catch (error) {
        console.warn('The browser did not save a character loadout:', error);
      }
      writing = new Map();
    }
  })().finally(() => {
    flushing = null;
    if (pending.size) flush();
  });
}

/** Resolves once every loadout saved so far has been written. */
export async function loadoutsWritten() {
  while (flushing) await flushing;
}
