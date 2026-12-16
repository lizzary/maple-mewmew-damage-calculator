import { loadTeam } from '../team.js';
import { fromSaved } from '../sequence.js';
import { buildRequest, hashKey, requestKey } from '../requests.js';
import { migrate as toV020 } from './v0.2.0.js';
import { migrate as toV021 } from './v0.2.1.js';

// Append one step per change of stored format. Each script receives the preceding
// version's {team, sequence}. Releases without a format change need no step.
const versions = [{ version: 'v0.1.1' }, { version: 'v0.2.0', migrate: toV020 }, { version: 'v0.2.1', migrate: toV021 }];
export const TEAM_VERSION = versions.at(-1).version;

/** Migrate a private copy; never write back an intermediate or partially loadable team. */
export function migrateEntry(entry, catalog) {
  if (entry.version === TEAM_VERSION) return entry;
  const { version = versions[0].version } = entry;
  const start = versions.findIndex((step) => step.version === version);
  if (start < 0) throw new Error(`Unknown team version: ${version}`);
  let data = structuredClone({ team: entry.team, sequence: entry.sequence });
  for (const step of versions.slice(start + 1)) data = step.migrate(data, catalog);

  const team = loadTeam(data.team, catalog);
  const sequence = fromSaved(data.sequence);
  if (!team || sequence.items.length !== data.sequence.length) throw new Error('Invalid migrated team or rotation');
  const request = buildRequest(team, sequence);
  if (request.invalid.length) throw new Error('Invalid migrated switch');
  // The default innate factor is now part of the request, so the fingerprint can change.
  return { ...entry, version: TEAM_VERSION, team, sequence: data.sequence, hash: hashKey(requestKey(request.body)) };
}
