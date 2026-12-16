// Team files: the working team and its rotation as a JSON file, to keep elsewhere or to
// hand to someone else. A file is read back like every saved team: through `loadTeam`,
// exactly as written, or not at all.
import { version as projectVersion } from '../../package.json';
import { t } from '../i18n/index.js';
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

/**
 * The team and rotation in a team file ({team, sequence}), exactly as written, or null
 * when they no longer load: written by another version, naming a card the catalog has
 * dropped, or holding an input the editor cannot make.
 */
export function loadTeamFile(data, catalog) {
  // Early v0.2.1 builds wrote the same team and rotation with the numeric label 3.
  const version = data?.version === 3 ? 'v0.2.1' : data?.version;
  if (version !== VERSION || !Array.isArray(data.sequence)) return null;
  const team = loadTeam(data.team, catalog);
  const sequence = Seq.fromSaved(data.sequence);
  // Every input has to come back: a rotation missing one would compute something else.
  return team && sequence.items.length === data.sequence.length ? { team, sequence } : null;
}
