// Where things are on the rotation tape: which caret position a point is nearest to,
// and where a caret is drawn. Presentation only; chips carry `data-index`.

/** The chips' boxes, grouped into the rows they wrap into. */
function rowsOf(tape) {
  const rows = [];
  let last = null;
  for (const el of tape.querySelectorAll('[data-index]')) {
    const rect = el.getBoundingClientRect();
    const box = { index: Number(el.dataset.index), rect };
    const row = rows.at(-1);
    // A chip continues the row when it sits to the right of the last one and level with it.
    if (row && rect.left >= last.rect.right - 1 && rect.top < row.bottom && rect.bottom > row.top) {
      row.boxes.push(box);
      row.top = Math.min(row.top, rect.top);
      row.bottom = Math.max(row.bottom, rect.bottom);
    } else {
      rows.push({ boxes: [box], top: rect.top, bottom: rect.bottom });
    }
    last = box;
  }
  return rows;
}

/**
 * The caret position nearest to a point (client coordinates) over the tape: between the
 * two chips around it in the nearest row, the end of a row past its last chip, and the
 * end of the rotation below the last row. `rowEnd` tells that the point is past the last
 * chip of a row that wraps onto the next one, where the caret is best drawn.
 */
export function pointAt(tape, x, y) {
  const rows = rowsOf(tape);
  if (!rows.length) return { index: 0, rowEnd: false };
  const lastRow = rows.at(-1);
  if (y > lastRow.bottom + 4) return { index: lastRow.boxes.at(-1).index + 1, rowEnd: false };
  let row = rows[0];
  let distance = Infinity;
  for (const r of rows) {
    const d = y < r.top ? r.top - y : y > r.bottom ? y - r.bottom : 0;
    if (d < distance) {
      distance = d;
      row = r;
    }
  }
  for (const box of row.boxes) if (x < box.rect.left + box.rect.width / 2) return { index: box.index, rowEnd: false };
  return { index: row.boxes.at(-1).index + 1, rowEnd: row !== lastRow };
}

export const caretAt = (tape, x, y) => pointAt(tape, x, y).index;

/** The index of the chip under an event target, or null over a gap. */
export function chipAt(target) {
  const el = target instanceof Element ? target.closest('[data-index]') : null;
  return el ? Number(el.dataset.index) : null;
}

/**
 * Which chip a caret position is drawn beside: {index, side}. A caret in front of a
 * switch sits at the end of the turn before it, because what is typed there is
 * performed by that member and appears there; `rowEnd` keeps a caret placed past the
 * end of a row at that end rather than at the start of the next row. Null for an
 * empty rotation.
 */
export function caretSpot(items, caret, rowEnd = false) {
  if (!items.length) return null;
  if (caret > 0 && (rowEnd || caret >= items.length || items[caret].action === 'switch')) return { index: Math.min(caret, items.length) - 1, side: 'after' };
  return { index: caret, side: 'before' };
}

/**
 * The highlight behind selected chips `start` to `end` (exclusive), one band per row
 * they wrap into, like selected text: {left, top, width, height} in the tape's scrolled
 * content, so the bands scroll with the chips. `pad` widens each band past its chips.
 */
export function selectionBands(tape, start, end, pad = 4) {
  const origin = tape.getBoundingClientRect();
  const dx = tape.scrollLeft - origin.left - tape.clientLeft;
  const dy = tape.scrollTop - origin.top - tape.clientTop;
  const bands = [];
  for (const row of rowsOf(tape)) {
    const picked = row.boxes.filter((b) => b.index >= start && b.index < end);
    if (!picked.length) continue;
    const top = Math.min(...picked.map((b) => b.rect.top));
    const bottom = Math.max(...picked.map((b) => b.rect.bottom));
    const left = picked[0].rect.left;
    const right = picked.at(-1).rect.right;
    const band = { left: left + dx - pad, top: top + dy - pad, width: right - left + pad * 2, height: bottom - top + pad * 2 };
    // Rows close enough to overlap meet halfway instead, so no seam shows twice as dark.
    const above = bands.at(-1);
    if (above && above.top + above.height > band.top) {
      const middle = (above.top + above.height + band.top) / 2;
      above.height = middle - above.top;
      band.height -= middle - band.top;
      band.top = middle;
    }
    bands.push(band);
  }
  return bands;
}
