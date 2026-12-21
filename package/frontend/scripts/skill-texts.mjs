// Builds src/data/skillTexts.js: `node scripts/skill-texts.mjs`.
//
// The game's own descriptions of every character skill, spirit passive, kibo signature
// move (特技) and kibo trait (特性) the backend knows, read from the client tables in
// gamedata/useful (official 1.0): each text keeps a placeholder for every number, and
// the number is listed at every level (skill levels 1–12, stars 1–5, kibo skill levels
// 1–5). Characters and spirits the tables do not have yet are read from the advance
// server notes beside them (*_技能定弦与故事.md, 新灵子_效果与升星.md), whose texts show
// the first level's numbers in place.
//
// A text is a list of tokens: a string is plain text, a number is a placeholder, and
// {e, t} is text in an element's colour (e: an element key, or 'true' for true damage),
// {m, t} a mark (印记) with its icon. Kibo signature moves also say which numbers
// follow the kibo's own panel: `scaled` clauses ("…提高{a}，本奇波每有100点基础攻击力，
// 额外提高{b}，上限不超过{c}") and `scales`, numbers that are a share of its attack,
// health or defence.
//
// Run it after the backend gains a character, a spirit or a kibo (add its game number to
// src/data/gameIds.js first), then `npm run fonts`. It prints what it could not match.
import { readFile, readdir, writeFile } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { HERO, PET } from '../src/data/gameIds.js';

const here = path.dirname(fileURLToPath(import.meta.url));
const games = path.join(here, '../../../gamedata/useful');
const backend = path.join(here, '../../backend');
const target = path.join(here, '../src/data/skillTexts.js');

const warnings = [];
const warn = (message) => warnings.push(message);

/** A client table; language IDs are 64-bit, so every `id` is read as a string. */
async function table(file) {
  const text = await readFile(path.join(games, file), 'utf8');
  return JSON.parse(text.replace(/"id": (-?\d+)/g, '"id": "$1"')).rows;
}

async function language(file) {
  return new Map((await table(file)).map((row) => [String(row.id), row.value]));
}

// ---------------------------------------------------------------------------
// Rich text

const COLOURS = {
  '#cfb55d': 'light',
  '#74bc74': 'wood',
  '#d2915d': 'wind',
  '#d25556': 'fire',
  '#02a0e9': 'water',
  '#69c0bd': 'ice',
  '#d58a6c': 'earth',
  '#6f75d4': 'thunder',
  '#7d5bbc': 'dark',
  '#83959d': 'none',
  '#ad7d14': 'true',
};
// The game's blue for spirit numbers: the interface styles numbers its own way.
const NUMBER_COLOURS = new Set(['#4d92e7']);
const MARK_ICON = /^tex_icon_skilldesc_(\w+)$/;

/** The game's markup as tokens. `where` names the text in warnings. */
function tokenize(source, where) {
  const tokens = [];
  const styles = [];
  let mark = null;
  const plain = (text) => {
    if (typeof tokens.at(-1) === 'string') tokens[tokens.length - 1] += text;
    else tokens.push(text);
  };
  const text = (value) => {
    if (!value) return;
    if (mark && value.trim()) {
      tokens.push({ m: mark, t: value.trim() });
      mark = null;
      return;
    }
    const style = styles.at(-1);
    if (style) {
      const last = tokens.at(-1);
      if (last?.e === style) last.t += value;
      else tokens.push({ e: style, t: value });
    } else plain(value);
  };
  const pattern = /<color=(#[0-9a-fA-F]{6})>|<\/color>|<img name="([^"]*)"\s*\/>|<link=[^>]*>|<\/link>|\{(\d+)\}|<[^>]*>/g;
  const normal = source.replace(/\r\n?/g, '\n');
  let last = 0;
  let match;
  while ((match = pattern.exec(normal))) {
    text(normal.slice(last, match.index));
    last = pattern.lastIndex;
    const [tag, colour, image, placeholder] = match;
    if (colour) {
      const key = colour.toLowerCase();
      if (!COLOURS[key] && !NUMBER_COLOURS.has(key)) warn(`${where}: unknown colour ${colour}`);
      styles.push(COLOURS[key] ?? null);
    } else if (tag === '</color>') styles.pop();
    else if (image != null) {
      const element = image.match(MARK_ICON)?.[1];
      if (element) mark = element;
      else warn(`${where}: unknown image ${image}`);
    } else if (placeholder != null) tokens.push(Number(placeholder));
    else if (!tag.startsWith('<link') && tag !== '</link>') warn(`${where}: unknown tag ${tag}`);
  }
  text(normal.slice(last));
  // No trailing blank lines or spaces.
  while (typeof tokens.at(-1) === 'string' && !tokens.at(-1).trim()) tokens.pop();
  if (typeof tokens.at(-1) === 'string') tokens[tokens.length - 1] = tokens.at(-1).trimEnd();
  if (typeof tokens[0] === 'string') tokens[0] = tokens[0].trimStart();
  return tokens;
}

/** Plain text in which elements and marks are only named: the advance server notes. */
function tokenizeNamed(source) {
  const tokens = [];
  const pattern = /([光木风火水冰地雷暗])(属性伤害|印记)|无属性伤害|\{(\d+)\}/g;
  let last = 0;
  let match;
  const plain = (text) => {
    if (!text) return;
    if (typeof tokens.at(-1) === 'string') tokens[tokens.length - 1] += text;
    else tokens.push(text);
  };
  const ELEMENT = { 光: 'light', 木: 'wood', 风: 'wind', 火: 'fire', 水: 'water', 冰: 'ice', 地: 'earth', 雷: 'thunder', 暗: 'dark' };
  while ((match = pattern.exec(source))) {
    plain(source.slice(last, match.index));
    last = pattern.lastIndex;
    if (match[3] != null) tokens.push(Number(match[3]));
    else if (match[0] === '无属性伤害') tokens.push({ e: 'none', t: match[0] });
    else if (match[2] === '印记') tokens.push({ m: ELEMENT[match[1]], t: match[0] });
    else tokens.push({ e: ELEMENT[match[1]], t: match[0] });
  }
  plain(source.slice(last));
  return tokens;
}

const placeholderCount = (tokens) => tokens.reduce((n, token) => (typeof token === 'number' ? Math.max(n, token + 1) : n), 0);
/** The text with placeholders, without styles: for reading clauses. */
const flatten = (tokens) => tokens.map((token) => (typeof token === 'number' ? `{${token}}` : typeof token === 'string' ? token : token.t)).join('');

/**
 * Values by placeholder, then by level: `rows[level][placeholder]` turned around. A
 * placeholder the same at every level keeps one value.
 */
function byPlaceholder(rows, count, where) {
  const values = [];
  for (let i = 0; i < count; i++) {
    const list = rows.map((row) => {
      const value = row[i];
      return value && value !== '%' ? value : null;
    });
    if (list.some((value) => value == null)) warn(`${where}: no value for {${i}} at some level`);
    values.push(new Set(list).size === 1 ? [list[0]] : list);
  }
  return values;
}

const trim = (n) => String(Number(n.toFixed(4)));

// ---------------------------------------------------------------------------
// Kibo clauses that follow the kibo's own panel

const STAT = { 攻击: 'attack', 攻击力: 'attack', 超限强度: 'overlimit', 生命值上限: 'hp', 防御力: 'defense', 破韧值: 'breakPower' };
const SCALED = /\{(\d+)\}，?(?:本奇波|赋予者|自身)每有(\d+)点基础(攻击力?|超限强度|生命值上限|防御力|破韧值)，?(?:自身[^，{]*?)?额外(提高|降低)\{(\d+)\}，?(?:上限|至多)?不超过\{(\d+)\}/g;

function scaledClauses(text) {
  const clauses = [];
  for (const match of text.matchAll(SCALED)) {
    clauses.push({ base: Number(match[1]), step: Number(match[2]), stat: STAT[match[3]], per: Number(match[5]), cap: Number(match[6]), lower: match[4] === '降低' });
  }
  return clauses;
}

/** Numbers that are a share of the kibo's attack, health or defence, by placeholder. */
function statShares(text, skip) {
  const scales = {};
  for (const match of text.matchAll(/\{(\d+)\}/g)) {
    const index = Number(match[1]);
    if (skip.has(index)) continue;
    const before = text.slice(Math.max(0, match.index - 10), match.index);
    const after = text.slice(match.index + match[0].length, match.index + match[0].length + 8);
    let stat = null;
    if (/^(本奇波|自身)?攻击力/.test(after) || /攻击力的$/.test(before)) stat = 'attack';
    else if (/^(本奇波|自身)?生命值上限/.test(after) || /生命值上限的?$/.test(before)) stat = 'hp';
    else if (/^(本奇波|自身)?防御力/.test(after) || /防御力的$/.test(before)) stat = 'defense';
    if (stat) scales[index] = stat;
  }
  return scales;
}

// ---------------------------------------------------------------------------
// Sources

async function main() {
  const [skillLevels, skillLevelText, skills, skillText, entries, entryText, heroes, pets, grades] = await Promise.all([
    table('mechanics/tables/skill_level.json'),
    language('mechanics/tables/lang/chs/lang_skill_level.json'),
    table('mechanics/tables/skill.json'),
    language('mechanics/tables/lang/chs/lang_skill.json'),
    table('mechanics/tables/skill_entry.json'),
    language('mechanics/tables/lang/chs/lang_skill_entry.json'),
    table('character/tables/hero.json'),
    table('kibo/tables/pet.json'),
    table('spirit/tables/soulessence_grade.json'),
  ]);
  // A cell holds either a language ID or the text itself.
  const text = (map, value) => {
    if (value == null) return null;
    const key = String(value);
    return /^-?\d{10,}$/.test(key) ? (map.get(key) ?? null) : key;
  };
  const levelsOf = new Map();
  for (const row of skillLevels) {
    const id = Number(row.skillId);
    if (!levelsOf.has(id)) levelsOf.set(id, []);
    levelsOf.get(id).push(row);
  }
  for (const rows of levelsOf.values()) rows.sort((a, b) => Number(a.level) - Number(b.level));
  const skillName = new Map(skills.map((row) => [Number(row.id), text(skillText, row.name) ?? row.name]));
  const hero = new Map(heroes.map((row) => [Number(row.id), row]));
  const pet = new Map(pets.map((row) => [Number(row.id), row]));
  const notes = await advanceNotes();

  // Skill groups by the last digits of their ID: 01 normal attacks, 12 星鸣技, 13 星决技,
  // 21/22 星携技 (entry or exit), 61 the passive (星赐).
  const GROUP = { '01': 'normal', 12: 'e', 13: 'q', 21: 'swap', 22: 'swap', 61: 'passive' };

  /** One character skill from the tables, levels 1–12. */
  function characterSkill(id, where) {
    const rows = levelsOf.get(id);
    if (!rows?.length) return null;
    const source = text(skillLevelText, rows[0].skillDescribe) ?? '';
    if (!source.trim()) return null;
    const tokens = tokenize(source, where);
    const count = placeholderCount(tokens);
    const entry = { name: skillName.get(id) ?? '', text: tokens };
    if (count) {
      entry.values = byPlaceholder(rows.map((row) => String(row.value ?? '').split('|')), count, where);
      const labels = String(rows[0].name ?? '')
        .split('|')
        .map((id) => text(skillLevelText, id));
      if (labels.length >= count && labels.every(Boolean)) entry.labels = labels.slice(0, count);
    }
    return entry;
  }

  const character = {};
  for (const [id, gameId] of Object.entries(HERO)) {
    const row = hero.get(gameId);
    const out = {};
    if (row) {
      for (const skill of String(row.skillSystem).split('|').map(Number)) {
        const group = GROUP[String(skill).slice(-2)];
        if (!group || out[group]) continue;
        const entry = characterSkill(skill, `${id} ${skill}`);
        if (entry) out[group] = entry;
      }
    } else if (notes.heroes.has(gameId)) {
      Object.assign(out, notes.heroes.get(gameId));
    } else {
      warn(`${id}: hero ${gameId} is in neither the tables nor the notes`);
    }
    for (const group of ['normal', 'e', 'q', 'swap']) if (!out[group]) warn(`${id}: no ${group} description`);
    character[id] = out;
  }

  // Spirits: soulessence_grade gives the skill at each star (grade 0–4) and skill_entry
  // its text; a lone number is a fraction to show as a percentage unless the text calls
  // it points (点), several numbers are language entries already formatted.
  const spiritSkill = new Map();
  for (const row of grades) {
    if (Number(row.subSkillId) !== 1) continue;
    const id = Number(row.soulessenceId);
    if (!spiritSkill.has(id)) spiritSkill.set(id, []);
    spiritSkill.get(id)[Number(row.grade)] = { skill: Number(row.skillId), level: Number(row.skillLv) };
  }
  const entryAt = new Map(entries.map((row) => [`${row.skillEntryId}|${row.skillLv}`, row]));
  const spirit = {};
  for (const { id, game } of await backendSpirits()) {
    const stars = spiritSkill.get(game);
    if (!stars) {
      if (notes.spirits.has(game)) spirit[id] = notes.spirits.get(game);
      else warn(`spirit ${id}: soul essence ${game} is in neither the tables nor the notes`);
      continue;
    }
    const rows = stars.map((star) => entryAt.get(`${star.skill}|${star.level}`));
    if (rows.some((row) => !row)) {
      warn(`spirit ${id}: no skill entry for some star`);
      continue;
    }
    const tokens = tokenize(rows[0].skillDesc || rows[0].skillCommonDesc || '', `spirit ${id}`);
    const count = placeholderCount(tokens);
    const flat = flatten(tokens);
    const points = (i) => new RegExp(`\\{${i}\\}点`).test(flat);
    const values = rows.map((row) =>
      String(row.skillParam ?? '')
        .split('|')
        .map((param, i) => {
          if (/^\d{10,}$/.test(param)) return text(entryText, param);
          const n = Number(param);
          if (!Number.isFinite(n)) return null;
          return points(i) ? trim(n) : `${trim(n * 100)}%`;
        }),
    );
    spirit[id] = { name: rows[0].skillName ?? '', text: tokens, ...(count ? { values: byPlaceholder(values, count, `spirit ${id}`) } : {}) };
  }

  // Kibo: the signature move (signatureSkillList) at skill levels 1–5 and the fixed traits
  // (fPropertyskillList), keyed by the backend's trait names.
  const catalogTraits = await backendTraits();
  const kibo = {};
  for (const [id, gameId] of Object.entries(PET)) {
    const row = pet.get(gameId);
    if (!row) {
      warn(`kibo ${id}: pet ${gameId} is not in the tables`);
      continue;
    }
    const out = {};
    const signatureId = Number(String(row.signatureSkillList ?? '').split('|')[0].split('#')[1]);
    const rows = levelsOf.get(signatureId);
    if (rows?.length) {
      const source = text(skillLevelText, rows[0].skillDescribeDetail) || text(skillLevelText, rows[0].skillDescribe) || '';
      const tokens = tokenize(source, `kibo ${id} signature`);
      const count = placeholderCount(tokens);
      const signature = { name: skillName.get(signatureId) ?? '', text: tokens };
      if (count) signature.values = byPlaceholder(rows.map((r) => String(r.value ?? '').split('|')), count, `kibo ${id}`);
      const flat = flatten(tokens);
      const scaled = scaledClauses(flat);
      if (scaled.length) {
        // The backend caps these with combat.ScalePercent; a card that reads the base stats
        // some other way adds them up uncapped (电音花 and 岚音花 skip the cap the text names).
        const card = await readFile(path.join(backend, 'kibo', id, 'card.go'), 'utf8').catch(() => '');
        if (!/ScalePercent/.test(card)) {
          for (const clause of scaled) clause.uncapped = true;
          console.log(`  ${id}: no ScalePercent in card.go, its clauses are read uncapped`);
        }
        signature.scaled = scaled;
      }
      const inClause = new Set(scaled.flatMap((c) => [c.base, c.per, c.cap]));
      const scales = statShares(flat, inClause);
      if (Object.keys(scales).length) signature.scales = scales;
      if (/每有\d+点基础/.test(flat.replace(SCALED, ''))) warn(`kibo ${id}: a 每有…基础 clause was not read: ${flat}`);
      out.signature = signature;
    } else warn(`kibo ${id}: no signature move`);

    const traits = {};
    for (const entry of String(row.fPropertyskillList ?? '').split('|').filter(Boolean)) {
      const skill = Number(entry.split('#')[1]);
      const rowsOf = levelsOf.get(skill);
      if (!rowsOf?.length) continue;
      const source = text(skillLevelText, rowsOf[0].skillDescribeDetail) || text(skillLevelText, rowsOf[0].skillDescribe) || '';
      if (!source.trim()) continue;
      traits[skillName.get(skill) ?? String(skill)] = { text: tokenize(source, `kibo ${id} trait ${skill}`) };
    }
    // The backend names a few traits its own way: pair what is left over.
    const wanted = catalogTraits.get(id) ?? [];
    const named = {};
    const leftover = Object.keys(traits).filter((name) => !wanted.includes(name));
    for (const name of wanted) {
      if (traits[name]) named[name] = traits[name];
      else if (leftover.length === 1 && wanted.filter((n) => !traits[n]).length === 1) named[name] = traits[leftover[0]];
      else warn(`kibo ${id}: no description for trait ${name} (game has ${Object.keys(traits).join('、') || 'none'})`);
    }
    if (Object.keys(named).length) out.traits = named;
    kibo[id] = out;
  }

  const body = `// Generated by scripts/skill-texts.mjs from the game's client tables. Do not edit.
// Tokens: a string is text, a number a placeholder, {e, t} text in an element's colour
// ('true' for true damage), {m, t} a mark. \`values[i]\` lists placeholder i at every
// level (one entry when it never changes).
export const SKILL_TEXTS = {
  character: ${block(character)},
  spirit: ${block(spirit)},
  kibo: ${block(kibo)},
};
`;
  await writeFile(target, body);
  for (const message of warnings) console.warn(`! ${message}`);
  const count = (o) => Object.keys(o).length;
  console.log(`${count(character)} characters, ${count(spirit)} spirits, ${count(kibo)} kibo → ${path.relative(process.cwd(), target)}`);
}

/** One entity per line, so a change to one shows as one line in a diff. */
function block(map) {
  const lines = Object.entries(map).map(([id, value]) => `    ${JSON.stringify(id)}: ${JSON.stringify(value)},`);
  return `{\n${lines.join('\n')}\n  }`;
}

async function backendSpirits() {
  const dir = path.join(backend, 'spirits');
  const out = [];
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    if (!entry.isDirectory() || entry.name === 'public') continue;
    let source;
    try {
      source = await readFile(path.join(dir, entry.name, 'data.go'), 'utf8');
    } catch {
      continue;
    }
    const id = source.match(/\bID:\s*"([^"]+)"/)?.[1];
    // "soul essence 10122", "灵子 10216" or "Client 10147", as scripts/spirit-icons.mjs reads them.
    const game = source.match(/(?:soul essence|灵子|Client)\s*(\d{5})\b/i)?.[1];
    if (!id || !game) throw new Error(`${entry.name}/data.go: no spirit ID or soul essence number`);
    out.push({ id, game: Number(game) });
  }
  return out.sort((a, b) => a.id.localeCompare(b.id));
}

/**
 * The backend's trait names for each kibo, from Traits in kibo/<id>/data.go: string
 * literals, or constants defined in the kibo's package (clawName = "撕裂之爪").
 */
async function backendTraits() {
  const dir = path.join(backend, 'kibo');
  const out = new Map();
  for (const entry of await readdir(dir, { withFileTypes: true })) {
    if (!entry.isDirectory()) continue;
    const files = (await readdir(path.join(dir, entry.name))).filter((name) => name.endsWith('.go') && !name.endsWith('_test.go'));
    const sources = await Promise.all(files.map((name) => readFile(path.join(dir, entry.name, name), 'utf8')));
    const source = sources.join('\n');
    const id = source.match(/\bID:\s*"([^"]+)"/)?.[1];
    if (!id) continue;
    const list = source.match(/Traits:\s*\[\]string\{([^}]*)\}/)?.[1];
    if (list == null) {
      if (/Traits:/.test(source)) warn(`kibo ${id}: could not read its Traits`);
      continue;
    }
    const names = list
      .split(',')
      .map((item) => item.trim())
      .filter(Boolean)
      .map((item) => {
        const literal = item.match(/^"([^"]*)"$/);
        if (literal) return literal[1];
        const constant = source.match(new RegExp(`\\b${item}\\s*=\\s*"([^"]+)"`))?.[1];
        if (!constant) warn(`kibo ${id}: trait ${item} is not a string the script can read`);
        return constant ?? null;
      })
      .filter(Boolean);
    out.set(id, names);
  }
  return out;
}

// ---------------------------------------------------------------------------
// Advance server notes: the first level's numbers stand in the text, the table under it
// lists them by level. Each column becomes a placeholder where its first value appears,
// in order.

async function advanceNotes() {
  const heroes = new Map();
  const spirits = new Map();
  const characterDir = path.join(games, 'character');
  for (const name of await readdir(characterDir)) {
    if (!/_技能定弦与故事\.md$/.test(name) || /\(\d+\)/.test(name)) continue;
    const source = await readFile(path.join(characterDir, name), 'utf8');
    const id = Number(source.match(/角色 `(\d+)`/)?.[1]);
    if (!id) continue;
    const groups = {};
    for (const section of source.split(/\n### /).slice(1)) {
      const title = section.split('\n')[0].split(' · ')[0].trim();
      const skill = section.match(/^`(\d+)`/m)?.[1];
      const group = skill && { '01': 'normal', 12: 'e', 13: 'q', 21: 'swap', 22: 'swap', 61: 'passive' }[skill.slice(-2)];
      if (!group || groups[group]) continue;
      const entry = noteEntry(section, title, `${name} ${skill}`);
      if (entry) groups[group] = entry;
    }
    heroes.set(id, groups);
  }
  const spiritNotes = await readFile(path.join(games, 'spirit/新灵子_效果与升星.md'), 'utf8');
  for (const section of spiritNotes.split(/\n## /).slice(1)) {
    const id = Number(section.match(/灵子 `(\d+)`/)?.[1]);
    if (!id) continue;
    const entry = noteEntry(section, section.split('\n')[0].trim(), `新灵子 ${id}`);
    if (entry) spirits.set(id, entry);
  }
  return { heroes, spirits };
}

function noteEntry(section, name, where) {
  const lines = section.split('\n');
  // The text: the paragraphs after the line with the backquoted ID, up to the quote or table.
  const start = lines.findIndex((line) => /^(`\d+`|灵子 `\d+`)/.test(line));
  const body = [];
  for (const line of lines.slice(start + 1)) {
    if (line.startsWith('>') || line.startsWith('|') || line.startsWith('配置')) break;
    body.push(line);
  }
  let source = body.join('\n').trim();
  if (!source) return null;
  // The first table lists the numbers by level (a spirit's base stats follow in another).
  const first = lines.findIndex((line) => line.startsWith('|'));
  const table = [];
  for (const line of first < 0 ? [] : lines.slice(first)) {
    if (!line.startsWith('|')) break;
    table.push(line);
  }
  if (table.length < 3) return { name, text: tokenizeNamed(source) };
  const cells = (line) => line.split('|').slice(1, -1).map((cell) => cell.trim());
  const labels = cells(table[0]).slice(1);
  const levelRows = table.slice(2).map((line) => cells(line).slice(1));
  let at = 0;
  for (let i = 0; i < labels.length; i++) {
    const first = levelRows[0][i];
    const found = source.indexOf(first, at);
    if (found < 0) {
      warn(`${where}: could not find ${labels[i]} ${first} in the text`);
      return { name, text: tokenizeNamed(source) };
    }
    source = `${source.slice(0, found)}{${i}}${source.slice(found + first.length)}`;
    at = found + String(i).length + 2;
  }
  return { name, text: tokenizeNamed(source), values: byPlaceholder(levelRows, labels.length, where), labels };
}

await main();
