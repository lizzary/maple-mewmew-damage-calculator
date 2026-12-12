// Browser storage for team history, favorites and character loadouts: one IndexedDB
// database on this device, never sent anywhere. `history` and `favorites` hold the
// light entries the lists show; `results` holds each entry's full simulation result
// under the entry's ID, gzip-compressed where the browser can (a run's frames shrink
// about tenfold). `loadouts` holds each character's last loadout, keyed by character ID.
//
// Both storages here share one interface:
//   list(store)      every record of a store
//   keys(store)      the IDs in a store
//   result(id)       the result saved for an entry, or null
//   apply(changes)   [{store, put: record} | {store, remove: id} | {store, clear: true}]
//                    in one transaction; a result is put as {id, result}
const NAME = 'maple-mewmew';
// Version 2 added `loadouts`; opening the database creates whichever stores it lacks.
const VERSION = 2;
const STORES = ['history', 'favorites', 'results', 'loadouts'];

const request = (req) =>
  new Promise((resolve, reject) => {
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });

function open(factory) {
  return new Promise((resolve, reject) => {
    const req = factory.open(NAME, VERSION);
    req.onupgradeneeded = () => {
      const db = req.result;
      for (const store of STORES) if (!db.objectStoreNames.contains(store)) db.createObjectStore(store, { keyPath: 'id' });
    };
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
    req.onblocked = () => reject(new Error('IndexedDB is held by an older version of this page'));
  });
}

const canCompress = () => typeof CompressionStream === 'function' && typeof DecompressionStream === 'function';

/** A result as stored: gzip bytes where the browser can compress, JSON text otherwise. */
export async function packResult(result) {
  const json = JSON.stringify(result);
  if (!canCompress()) return { encoding: 'json', data: json };
  const stream = new Blob([json]).stream().pipeThrough(new CompressionStream('gzip'));
  return { encoding: 'gzip', data: await new Response(stream).arrayBuffer() };
}

export async function unpackResult(record) {
  if (!record) return null;
  if (record.encoding === 'gzip') {
    const stream = new Blob([record.data]).stream().pipeThrough(new DecompressionStream('gzip'));
    return JSON.parse(await new Response(stream).text());
  }
  return JSON.parse(record.data);
}

/** Storage in IndexedDB. Rejects when the browser has none or refuses it (some private modes). */
export async function indexedStorage(factory = globalThis.indexedDB) {
  if (!factory) throw new Error('IndexedDB is not available');
  const db = await open(factory);
  // A newer version of the page upgrading the database asks this one to let go.
  db.onversionchange = () => db.close();

  const transaction = (stores, mode, work) =>
    new Promise((resolve, reject) => {
      const tx = db.transaction(stores, mode);
      let value;
      tx.oncomplete = () => resolve(value);
      tx.onerror = () => reject(tx.error);
      tx.onabort = () => reject(tx.error ?? new Error('IndexedDB transaction aborted'));
      work(tx).then(
        (v) => (value = v),
        (error) => {
          // A write that fails part-way leaves nothing behind.
          try {
            tx.abort();
          } catch {
            /* already finished */
          }
          reject(error);
        },
      );
    });

  return {
    persistent: true,
    list: (store) => transaction(store, 'readonly', (tx) => request(tx.objectStore(store).getAll())),
    keys: (store) => transaction(store, 'readonly', (tx) => request(tx.objectStore(store).getAllKeys())),
    async result(id) {
      return unpackResult(await transaction('results', 'readonly', (tx) => request(tx.objectStore('results').get(id))));
    },
    async apply(changes) {
      // Compress first: a transaction commits on its own once it has nothing left to wait for.
      const prepared = await Promise.all(
        changes.map(async (change) => (change.store === 'results' && change.put ? { ...change, put: { id: change.put.id, ...(await packResult(change.put.result)) } } : change)),
      );
      const stores = [...new Set(prepared.map((change) => change.store))];
      if (!stores.length) return;
      await transaction(stores, 'readwrite', async (tx) => {
        for (const change of prepared) {
          const store = tx.objectStore(change.store);
          if (change.clear) store.clear();
          else if (change.remove != null) store.delete(change.remove);
          else store.put(change.put);
        }
      });
    },
  };
}

/** Storage for this page only: used when IndexedDB is unavailable, and in tests. */
export function memoryStorage() {
  const data = Object.fromEntries(STORES.map((store) => [store, new Map()]));
  return {
    persistent: false,
    list: async (store) => [...data[store].values()].map((record) => structuredClone(record)),
    keys: async (store) => [...data[store].keys()],
    result: async (id) => structuredClone(data.results.get(id)?.result ?? null),
    async apply(changes) {
      for (const change of changes) {
        const store = data[change.store];
        if (change.clear) store.clear();
        else if (change.remove != null) store.delete(change.remove);
        else store.set(change.put.id, structuredClone(change.put));
      }
    },
  };
}
