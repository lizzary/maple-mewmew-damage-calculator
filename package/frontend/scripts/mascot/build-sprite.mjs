// Builds the mascot sprites: `node scripts/mascot/build-sprite.mjs`.
//   maple.grid.txt -> src/ui/mascot/mapleSprite.js (PNG layers), public/favicon.png and
//                     ../backend/tui/maple.txt (the terminal's copy, with the colours)
//   dummy.grid.txt -> src/ui/mascot/dummySprite.js (rect runs)
import { mkdir, readFile, writeFile } from 'node:fs/promises';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { deflateSync } from 'node:zlib';

const here = path.dirname(fileURLToPath(import.meta.url));
const target = path.join(here, '../../src/ui/mascot/mapleSprite.js');
const dummyTarget = path.join(here, '../../src/ui/mascot/dummySprite.js');
const faviconTarget = path.join(here, '../../public/favicon.png');
const terminalTarget = path.join(here, '../../../backend/tui/maple.txt');

const DUMMY_PALETTE = {
  o: '#6b4426', L: '#f4e4c0', S: '#e3c993', s: '#c9a86f', R: '#a87b48', // burlap and rope
  W: '#c08850', w: '#94622f', // wood
  T: '#e06a5a', t: '#c24e42', F: '#fff6e8', // target
  E: '#4a3427', B: '#f2a8a0', // face
  G: '#8fbf7a', g: '#6c9c58', // grass
};

// The server's terminal (package/backend/tui) reads these colours from the maple.txt written below.
export const PALETTE = {
  o: '#6b4426', // outline
  H: '#efc27c', h: '#fbe1ad', j: '#fff4dc', S: '#dca45f', s: '#c98d48', d: '#a86a33', // hair: base, shine, glint, shadow, deep shadow, strand line
  W: '#fffaf3', w: '#f1dccb', r: '#f6c3b3', // ear fluff, its shade, inner ear
  K: '#fdebdc', k: '#f7d6c2', q: '#e9b49b', B: '#f6a9ad', b: '#f9c6c4', // skin, shade, contour, blush
  P: '#2f3658', E: '#3f4f78', I: '#5b7cc0', i: '#8eaee3', y: '#cfe0f7', L: '#ffffff', // eyes: lash, iris dark to light, shine
  M: '#93384a', T: '#f08c8c', F: '#ffffff', // mouth, tongue, fang
  C: '#ffffff', c: '#ebe2d6', x: '#c9b9a5', // fur collar
  G: '#e8b54e', g: '#b8852f', Y: '#fde7a8', n: '#6e4a1c', // bell
};

const SIZE = 64;
const EYE_KEYS = new Set('PEIiyL');
const BELL_KEYS = new Set('gGYn');
// Layers that move. Each keeps its lowest row in the base too, so lifting it by a
// pixel never opens a gap where it joins the head.
const EAR_BASE = 11; // ears: rows 0..11, left of column 25 or right of column 38
const AHOGE_BASE = 9; // ahoge: rows 0..9, columns 25..38
const BELL_TOP = 55; // bell: its keys from row 55 down, columns 27..36
export const BELL_PIVOT = [32, 56];

function parseMaple(text) {
  const picture = [];
  const frames = {};
  let eyes = null;
  let frame = null;
  for (const raw of text.split('\n')) {
    const line = raw.trimEnd();
    if (!line || line.startsWith('#')) continue;
    if (line.startsWith('@eyes')) {
      const [x, y, w, h] = line.split(/\s+/).slice(1).map(Number);
      eyes = { x, y, w, h };
      continue;
    }
    if (line.startsWith('@frame')) {
      frame = line.split(/\s+/)[1];
      frames[frame] = [];
      continue;
    }
    (frame ? frames[frame] : picture).push(line);
  }
  if (picture.length !== SIZE || picture.some((row) => row.length !== SIZE)) throw new Error(`maple.grid.txt: the picture must be ${SIZE} x ${SIZE}`);
  picture.forEach((row, y) =>
    [...row].forEach((k, x) => {
      if (k !== '.' && !PALETTE[k]) throw new Error(`maple.grid.txt: unknown colour key ${k} at ${x},${y}`);
    }),
  );
  if (!eyes) throw new Error('maple.grid.txt: no @eyes line');
  for (const [name, rows] of Object.entries(frames)) {
    if (rows.length !== eyes.h || rows.some((row) => row.length !== eyes.w)) throw new Error(`maple.grid.txt: frame ${name} must be ${eyes.w} x ${eyes.h}`);
  }
  return { picture: picture.map((row) => [...row]), eyes, frames };
}

const blank = () => Array.from({ length: SIZE }, () => Array(SIZE).fill('.'));
const mirrorRows = (rows) => rows.map((row) => [...row].reverse().join(''));

function layers({ picture, eyes }) {
  const out = { base: blank(), earL: blank(), earR: blank(), ahoge: blank(), bell: blank() };
  const rightEye = SIZE - eyes.x - eyes.w;
  const inEye = (x, y) => y >= eyes.y && y < eyes.y + eyes.h && ((x >= eyes.x && x < eyes.x + eyes.w) || (x >= rightEye && x < rightEye + eyes.w));
  for (let y = 0; y < SIZE; y++) {
    for (let x = 0; x < SIZE; x++) {
      const k = picture[y][x];
      if (k === '.') continue;
      let layer = null;
      if (y <= EAR_BASE && x <= 24) layer = 'earL';
      else if (y <= EAR_BASE && x >= 39) layer = 'earR';
      else if (y <= AHOGE_BASE && x >= 25 && x <= 38) layer = 'ahoge';
      else if (y >= BELL_TOP && x >= 27 && x <= 36 && BELL_KEYS.has(k)) layer = 'bell';
      if (layer) out[layer][y][x] = k;
      if (layer === 'bell') {
        // Under the bell the collar goes on: take the colour beside it in the row.
        let left = x - 1;
        while (left >= 0 && BELL_KEYS.has(picture[y][left])) left--;
        out.base[y][x] = left >= 0 ? picture[y][left] : '.';
      } else if (!layer || (layer.startsWith('ear') && y === EAR_BASE) || (layer === 'ahoge' && y === AHOGE_BASE)) {
        out.base[y][x] = inEye(x, y) && EYE_KEYS.has(k) ? 'K' : k;
      }
    }
  }
  return out;
}

// Each look of the eyes as a layer: the open eyes come from the picture, the others
// from the frames (mirrored for the right eye) over the skin of the base.
function eyeLayers({ picture, eyes, frames }) {
  const rightEye = SIZE - eyes.x - eyes.w;
  const open = (x0) => {
    const layer = blank();
    for (let y = eyes.y; y < eyes.y + eyes.h; y++) for (let x = x0; x < x0 + eyes.w; x++) if (EYE_KEYS.has(picture[y][x])) layer[y][x] = picture[y][x];
    return layer;
  };
  const stamp = (layer, x0, rows) => {
    rows.forEach((row, dy) => [...row].forEach((k, dx) => k !== '.' && (layer[eyes.y + dy][x0 + dx] = k)));
    return layer;
  };
  const merge = (a, b) => a.map((row, y) => row.map((k, x) => (b[y][x] !== '.' ? b[y][x] : k)));
  const frame = (name, x0, mirror) => stamp(blank(), x0, mirror ? mirrorRows(frames[name]) : frames[name]);
  return {
    open: merge(open(eyes.x), open(rightEye)),
    blink: merge(frame('blink', eyes.x, false), frame('blink', rightEye, true)),
    happy: merge(frame('happy', eyes.x, false), frame('happy', rightEye, true)),
    wink: merge(open(eyes.x), frame('happy', rightEye, true)),
  };
}

// ---------------------------------------------------------------- PNG

const CRC_TABLE = new Int32Array(256).map((_, n) => {
  let c = n;
  for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
  return c;
});
function crc32(bytes) {
  let c = -1;
  for (const b of bytes) c = CRC_TABLE[(c ^ b) & 0xff] ^ (c >>> 8);
  return (c ^ -1) >>> 0;
}
function chunk(type, data) {
  const out = Buffer.alloc(12 + data.length);
  out.writeUInt32BE(data.length, 0);
  out.write(type, 4, 'ascii');
  data.copy(out, 8);
  out.writeUInt32BE(crc32(out.subarray(4, 8 + data.length)), 8 + data.length);
  return out;
}

/** An RGBA PNG of a key grid; keys without a colour are transparent. */
function png(grid, palette) {
  const h = grid.length;
  const w = grid[0].length;
  const stride = 1 + w * 4;
  const raw = Buffer.alloc(h * stride);
  grid.forEach((row, y) =>
    row.forEach((k, x) => {
      const hex = palette[k];
      if (!hex) return;
      const o = y * stride + 1 + x * 4;
      raw.writeUInt32BE(((parseInt(hex.slice(1), 16) << 8) | 0xff) >>> 0, o);
    }),
  );
  const header = Buffer.alloc(13);
  header.writeUInt32BE(w, 0);
  header.writeUInt32BE(h, 4);
  header.set([8, 6, 0, 0, 0], 8); // 8-bit RGBA
  return Buffer.concat([Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]), chunk('IHDR', header), chunk('IDAT', deflateSync(raw, { level: 9 })), chunk('IEND', Buffer.alloc(0))]);
}
const dataURL = (grid) => `data:image/png;base64,${png(grid, PALETTE).toString('base64')}`;

// ---------------------------------------------------------------- dummy

function parseHalves(text, half) {
  const left = [];
  const overrides = [];
  for (const raw of text.split('\n')) {
    const line = raw.trimEnd();
    if (!line.trim() || line.startsWith('#')) continue;
    if (line.startsWith('@')) {
      const [, row, col, chars] = line.split(' ');
      overrides.push([Number(row), Number(col), chars]);
      continue;
    }
    const body = line.slice(line.indexOf(' ') + 1);
    if (body.length !== half) throw new Error(`${line}: expected ${half} columns, got ${body.length}`);
    left.push(body);
  }
  const grid = left.map((row) => [...row, ...[...row].reverse()]);
  for (const [row, col, chars] of overrides) [...chars].forEach((ch, i) => (grid[row][col + i] = ch));
  return grid;
}

// Run-length rows for a whole grid, skipping cells that `skip` claims.
function plainRuns(grid, palette, skip = () => false) {
  const out = [];
  grid.forEach((row, y) => {
    for (let x = 0; x < row.length; ) {
      if (!(row[x] in palette) || skip(x, y)) {
        x++;
        continue;
      }
      let end = x;
      while (end + 1 < row.length && row[end + 1] === row[x] && !skip(end + 1, y)) end++;
      out.push([x, y, end - x + 1, row[x]]);
      x = end + 1;
    }
  });
  return out;
}

// The dummy's eyes are two 2 x 2 blocks; a hit swaps them for a squint.
const dummyGrid = parseHalves(await readFile(path.join(here, 'dummy.grid.txt'), 'utf8'), 14);
const isDummyEye = (x, y) => (y === 7 || y === 8) && (x === 10 || x === 11 || x === 16 || x === 17);
const dummyEyes = {
  open: [[10, 7, 2, 'E'], [16, 7, 2, 'E'], [10, 8, 2, 'E'], [16, 8, 2, 'E']],
  hit: [[10, 7, 1, 'E'], [11, 7, 1, 'S'], [16, 7, 1, 'S'], [17, 7, 1, 'E'], [10, 8, 1, 'S'], [11, 8, 1, 'E'], [16, 8, 1, 'E'], [17, 8, 1, 'S']],
};
await writeFile(
  dummyTarget,
  `// Generated by scripts/mascot/build-sprite.mjs from dummy.grid.txt. Do not edit.
// Pixel sprite of the training dummy, 28 x 32. Each rect is [x, y, width, colourKey].
export const WIDTH = 28;
export const HEIGHT = 32;
export const PALETTE = ${JSON.stringify(DUMMY_PALETTE)};
export const BODY = ${JSON.stringify(plainRuns(dummyGrid, DUMMY_PALETTE, isDummyEye))};
export const EYES = ${JSON.stringify(dummyEyes)};
`,
);

// ---------------------------------------------------------------- maple

const maple = parseMaple(await readFile(path.join(here, 'maple.grid.txt'), 'utf8'));
const cut = layers(maple);
const looks = eyeLayers(maple);
const urls = (set) => Object.fromEntries(Object.entries(set).map(([name, grid]) => [name, dataURL(grid)]));
await writeFile(
  target,
  `// Generated by scripts/mascot/build-sprite.mjs from maple.grid.txt. Do not edit.
// The project mascot, ${SIZE} x ${SIZE} pixels, as PNG layers of the same size: the base,
// the parts that move on their own, and each look of the eyes.
export const SIZE = ${SIZE};
export const BELL_PIVOT = ${JSON.stringify(BELL_PIVOT)};
export const LAYERS = ${JSON.stringify(urls(cut), null, 2)};
export const EYES = ${JSON.stringify(urls(looks), null, 2)};
`,
);
// The server's terminal draws the same picture: copy it with its colours.
const gridText = await readFile(path.join(here, 'maple.grid.txt'), 'utf8');
const body = gridText.split('\n').filter((line) => !line.startsWith('#')).join('\n').trim();
await writeFile(
  terminalTarget,
  `# Generated by package/frontend/scripts/mascot/build-sprite.mjs from maple.grid.txt. Do not edit.
# The project mascot, 64 x 64 colour keys; see that file for the format.
${Object.entries(PALETTE).map(([k, hex]) => `@color ${k} ${hex}`).join('\n')}

${body}
`,
);
// The favicon is the resting frame.
await mkdir(path.dirname(faviconTarget), { recursive: true });
await writeFile(faviconTarget, png(maple.picture, PALETTE));
console.log('mascot sprites written to', [target, faviconTarget, terminalTarget].map((p) => path.relative(process.cwd(), p)).join(', '));
