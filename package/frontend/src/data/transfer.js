// Team files: the working team and its rotation, tagged with the exporting release.
import { version as projectVersion } from '../../package.json';
import { t } from '../i18n/index.js';
import { migrateTeam, teamVersionForFile } from './migrations/index.js';
import { loadTeam } from './team.js';
import * as Seq from './sequence.js';

const FORMAT = 'maple-mewmew/team';
const VERSION = `v${projectVersion}`;
/** A team file holds a few kilobytes; anything far larger is something else. */
const MAX_BYTES = 256 * 1024;

const pad = (n) => String(n).padStart(2, '0');

/** The file for a team and its rotation: {name, text}. */
export function teamFile(team, sequence, catalog, now = new Date()) {
  const names = team.slots.filter(Boolean).map((member) => catalog.character[member.id]?.name ?? member.id);
  const date = `${now.getFullYear()}${pad(now.getMonth() + 1)}${pad(now.getDate())}`;
  // Characters no file system accepts in a name.
  const name = t('team.fileName', { names: names.join('·'), date }).replace(/[\\/:*?"<>|]/g, '');
  const body = { format: FORMAT, version: VERSION, team, sequence: Seq.toSaved(sequence) };
  return { name: `${name}.json`, text: `${JSON.stringify(body, null, 2)}\n` };
}

/** What a file holds when it is a team file, not yet checked; null for any other file. */
export async function readTeamFile(file) {
  if (!file || file.size > MAX_BYTES) return null;
  try {
    const data = JSON.parse(await file.text());
    return data?.format === FORMAT ? data : null;
  } catch {
    return null;
  }
}

/** Upgrade before validation. A file must supply a version and load in full. */
export function loadTeamFile(data, catalog) {
  const version = teamVersionForFile(data?.version, VERSION);
  if (!version) return null;
  let migrated;
  try {
    migrated = migrateTeam(data, version, catalog);
  } catch {
    return null;
  }
  if (!Array.isArray(migrated.sequence)) return null;
  const team = loadTeam(migrated.team, catalog);
  const sequence = Seq.fromSaved(migrated.sequence);
  // Every input has to come back: a rotation missing one would compute something else.
  return team && sequence.items.length === migrated.sequence.length ? { team, sequence } : null;
}
