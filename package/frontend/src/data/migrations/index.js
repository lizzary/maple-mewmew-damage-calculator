import { loadTeam } from '../team.js';
import { fromSaved } from '../sequence.js';
import { buildRequest, hashKey, requestKey } from '../requests.js';
import { migrate as toV020 } from './v0.2.0.js';
import { migrate as toV021 } from './v0.2.1.js';
import { migrate as toV032 } from './v0.3.2.js';

// Append one step per change of stored format. Each script receives the preceding
// version's {team, sequence}. Releases without a format change need no step.
const versions = [
  { version: 'v0.1.1', legacyFileVersion: 1 },
  { version: 'v0.2.0', legacyFileVersion: 2, migrate: toV020 },
  { version: 'v0.2.1', legacyFileVersion: 3, migrate: toV021 },
  { version: 'v0.3.2', migrate: toV032 },
];
export const TEAM_VERSION = versions.at(-1).version;

// Files switched from numeric format IDs to release tags. Each release uses the
// most recent format introduced by then, even if several releases share it.
const releaseTag = /^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/;
const compareReleases = new Intl.Collator('en', { numeric: true }).compare;

export function teamVersionForFile(version, currentRelease) {
  if (typeof version === 'number') return versions.find((step) => step.legacyFileVersion === version)?.version ?? null;
  if (typeof version !== 'string' || !releaseTag.test(version) || compareReleases(version, currentRelease) > 0) return null;
  return versions.findLast((step) => compareReleases(step.version, version) <= 0)?.version ?? null;
}

/** Run only the format changes needed, on a private copy. Callers validate the result before using it. */
export function migrateTeam({ team, sequence }, version, catalog) {
  if (version === TEAM_VERSION) return { team, sequence };
  const start = versions.findIndex((step) => step.version === version);
  if (start < 0) throw new Error(`Unknown team version: ${version}`);
  let data = structuredClone({ team, sequence });
  for (const step of versions.slice(start + 1)) data = step.migrate(data, catalog);
  return data;
}

/** History and favorites predate version tags, so only these can omit the version. */
export function migrateEntry(entry, catalog) {
  if (entry.version === TEAM_VERSION) return entry;
  const { version = versions[0].version } = entry;
  const data = migrateTeam(entry, version, catalog);
  const team = loadTeam(data.team, catalog);
  const sequence = fromSaved(data.sequence);
  if (!team || sequence.items.length !== data.sequence.length) throw new Error('Invalid migrated team or rotation');
  const request = buildRequest(team, sequence);
  if (request.invalid.length) throw new Error('Invalid migrated switch');
  // The default innate factor is now part of the request, so the fingerprint can change.
  return { ...entry, version: TEAM_VERSION, team, sequence: data.sequence, hash: hashKey(requestKey(request.body)) };
}
