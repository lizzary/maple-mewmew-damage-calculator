import { memo, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { motion } from 'motion/react';
import { t } from '../../../i18n/index.js';
import { canDrop, performers, phrases, selection } from '../../../data/sequence.js';
import { sequenceActions, useTimeAxis } from '../../../bridge/session.js';
import { useIsMobile } from '../../../bridge/ui.js';
import { Portrait } from '../../kit/Portrait.jsx';
import { Tooltip } from '../../kit/Tooltip.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { PixelMaple } from '../../mascot/PixelMaple.jsx';
import { chipLabel, seconds } from './chipLabel.js';
import { caretAt, caretSpot, chipAt, pointAt, selectionBands } from './tapeGeometry.js';
import styles from './Tape.module.css';

const MAX_BAR = 46;
/** How far a mouse moves before a press becomes a drag, and a finger before it becomes a scroll (px). */
const DRAG_START = 4;
const TOUCH_SLOP = 8;
const LONG_PRESS = 450;
/** Most time between the clicks of a double or triple click (ms). */
const MULTI_CLICK = 420;
/** Distance from an edge at which a drag scrolls (px). */
const EDGE = 36;

const isCopyDrag = (e) => e.ctrlKey || e.metaKey || e.altKey;

/**
 * The rotation as chips grouped into turns. Clicking anywhere places the caret;
 * dragging selects, and a selection can be dragged elsewhere (moved, or copied with
 * Ctrl / Alt). On touch, a long press selects and taps extend the selection.
 * `onMenu({x, y})` asks for the edit menu at a point (right click, long press on a gap).
 */
export function Tape({ team, catalog, sequence, model, start, emptyHint, onMenu }) {
  const tape = useRef(null);
  const mobile = useIsMobile();
  const axis = useTimeAxis(model);
  const steps = useMemo(() => new Map((model?.steps ?? []).map((s) => [s.uid, s])), [model]);
  const groups = useMemo(() => phrases(sequence.items, start), [sequence.items, start]);
  const range = selection(sequence);
  // A caret placed past the end of a row is drawn there, until it moves or the rotation changes.
  const [rowEnd, setRowEnd] = useState(null);
  const spot = caretSpot(sequence.items, sequence.caret, rowEnd?.caret === sequence.caret && rowEnd.items === sequence.items);
  // While selected inputs are dragged: where they would land ({index, copy}), and whether they are lifted.
  const [drop, setDrop] = useState(null);
  const [lift, setLift] = useState(null);
  const bands = useSelectionBands(tape, range, sequence.items, model);

  const latest = useRef({});
  latest.current = { sequence, start, onMenu, mobile };
  const gesture = useRef(null);
  const clicks = useRef({ time: 0, x: 0, y: 0, count: 0 });
  const pointerType = useRef('mouse');
  // The chip a touch selection was started from; taps extend the selection from it.
  const touchAnchor = useRef(null);
  const scrolling = useRef(0);

  // Keep the caret in view while typing, but not while a drag scrolls on its own.
  useEffect(() => {
    if (gesture.current) return;
    const caret = tape.current?.querySelector('[data-caret]');
    caret?.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: 'smooth' });
  }, [sequence.caret, sequence.items.length]);

  // A touch selection ends with the selection.
  if (!range) touchAnchor.current = null;

  // Once a long press has selected, the finger extends the selection instead of scrolling the page.
  useEffect(() => {
    const el = tape.current;
    if (!el) return undefined;
    const hold = (e) => {
      if (gesture.current?.selecting) e.preventDefault();
    };
    el.addEventListener('touchmove', hold, { passive: false });
    return () => el.removeEventListener('touchmove', hold);
  }, [sequence.items.length === 0]);

  useEffect(
    () => () => {
      clearTimeout(gesture.current?.timer);
      cancelAnimationFrame(scrolling.current);
      document.documentElement.removeAttribute('data-tape-drag');
    },
    [],
  );

  const countClick = (e) => {
    const c = clicks.current;
    const now = performance.now();
    const near = Math.abs(e.clientX - c.x) < 6 && Math.abs(e.clientY - c.y) < 6;
    c.count = near && now - c.time < MULTI_CLICK ? c.count + 1 : 1;
    Object.assign(c, { time: now, x: e.clientX, y: e.clientY });
    return c.count;
  };

  /** Place the caret at a point found by pointAt. */
  const place = (point) => {
    sequenceActions.setCaret(point.index);
    setRowEnd(point.rowEnd ? { caret: point.index, items: latest.current.sequence.items } : null);
  };

  /** Select the whole turn (one member's run) a chip belongs to. */
  const selectTurn = (index) => {
    const { sequence: seq, start: opener } = latest.current;
    const turn = phrases(seq.items, opener).find((p) => p.indices.includes(index));
    if (turn) sequenceActions.select(turn.indices[0], turn.indices.at(-1) + 1);
  };

  /** Touch selections run from the chip they started on to the one reached. */
  const extendTouch = (to) => {
    const current = selection(latest.current.sequence);
    let a = touchAnchor.current;
    if (current && a !== current.start && a !== current.end - 1) a = touchAnchor.current = current.start;
    if (to > a) sequenceActions.select(a, Math.max(to, a + 1));
    else sequenceActions.select(a + 1, to);
  };

  /** Follow a drag to a point: extend the selection, or move the drop marker and ghost. */
  const dragTo = (x, y, copy) => {
    const g = gesture.current;
    if (!g || !tape.current) return;
    const { index: at, rowEnd: end } = pointAt(tape.current, x, y);
    if (g.kind === 'touch') return extendTouch(at);
    if (g.kind === 'select') return sequenceActions.setCaret(at, { extend: true });
    const current = selection(latest.current.sequence);
    if (!current) return;
    const lands = canDrop(latest.current.sequence, at, copy);
    setDrop((d) => (!lands ? null : d && d.index === at && d.copy === copy && d.rowEnd === end ? d : { index: at, copy, rowEnd: end }));
    setLift((l) => (l && l.copy === copy ? l : { ...current, copy, x, y }));
    g.ghost?.style.setProperty('transform', `translate(${x + 14}px, ${y + 12}px)`);
    document.documentElement.setAttribute('data-tape-drag', copy ? 'copy' : 'move');
  };

  // Near the top or bottom edge, a drag scrolls the tape (or the page when the tape does not scroll).
  const autoScroll = () => {
    if (scrolling.current) return;
    const step = () => {
      const g = gesture.current;
      const el = tape.current;
      if (!g || !el || g.y1 == null || !(g.dragging || g.selecting)) {
        scrolling.current = 0;
        return;
      }
      const own = el.scrollHeight > el.clientHeight + 1;
      // Without its own scroll the tape scrolls the page, between the headers (pinned on phones) and the phone's bottom bar.
      const box = own ? el.getBoundingClientRect() : { top: latest.current.mobile ? 112 : 64, bottom: window.innerHeight - (latest.current.mobile ? 88 : 8) };
      const over = g.y1 < box.top + EDGE ? g.y1 - (box.top + EDGE) : g.y1 > box.bottom - EDGE ? g.y1 - (box.bottom - EDGE) : 0;
      if (over) {
        const delta = Math.max(-16, Math.min(16, over / 3));
        if (own) el.scrollTop += delta;
        else window.scrollBy(0, delta);
        dragTo(g.x1, g.y1, g.copy);
      }
      scrolling.current = requestAnimationFrame(step);
    };
    scrolling.current = requestAnimationFrame(step);
  };

  const endDrag = () => {
    cancelAnimationFrame(scrolling.current);
    scrolling.current = 0;
    setDrop(null);
    setLift(null);
    document.documentElement.removeAttribute('data-tape-drag');
  };

  const onPointerDown = (e) => {
    pointerType.current = e.pointerType;
    const el = tape.current;
    // One gesture at a time: a second finger is ignored, and a press from the same pointer
    // replaces a gesture whose release never arrived (the window lost focus mid-drag).
    if (!el || (gesture.current && gesture.current.id !== e.pointerId)) return;
    if (gesture.current) {
      clearTimeout(gesture.current.timer);
      gesture.current = null;
      endDrag();
    }
    if (e.pointerType === 'mouse' && e.button !== 0) return;
    if (e.target.closest?.('[data-remove]')) return;
    const { sequence: seq } = latest.current;
    const point = pointAt(el, e.clientX, e.clientY);
    const chip = chipAt(e.target);
    const g = { id: e.pointerId, x0: e.clientX, y0: e.clientY, x1: e.clientX, y1: e.clientY, point, chip, dragging: false };
    if (e.pointerType === 'touch') {
      gesture.current = { ...g, kind: 'touch', timer: setTimeout(longPress, LONG_PRESS) };
      return;
    }
    // No text selection or focus change from the press itself; the keyboard comes to the tape.
    e.preventDefault();
    window.getSelection()?.removeAllRanges();
    el.focus({ preventScroll: true });
    const count = countClick(e);
    if (count === 2 && chip != null) return sequenceActions.select(chip, chip + 1);
    if (count >= 3 && chip != null) return selectTurn(chip);
    el.setPointerCapture(e.pointerId);
    const current = selection(seq);
    if (e.shiftKey) {
      sequenceActions.setCaret(point.index, { extend: true });
      gesture.current = { ...g, kind: 'select', dragging: true };
    } else if (current && chip != null && chip >= current.start && chip < current.end) {
      // Pressed on the selection: a drag moves it, a click places the caret.
      gesture.current = { ...g, kind: 'lift' };
    } else {
      place(point);
      gesture.current = { ...g, kind: 'select' };
    }
  };

  function longPress() {
    const g = gesture.current;
    if (!g || g.kind !== 'touch') return;
    navigator.vibrate?.(12);
    if (g.chip != null) {
      g.selecting = true;
      touchAnchor.current = g.chip;
      sequenceActions.select(g.chip, g.chip + 1);
      return;
    }
    gesture.current = null;
    place(g.point);
    latest.current.onMenu?.({ x: g.x0, y: g.y0 });
  }

  const onPointerMove = (e) => {
    const g = gesture.current;
    if (!g || e.pointerId !== g.id) return;
    Object.assign(g, { x1: e.clientX, y1: e.clientY, copy: isCopyDrag(e) });
    const moved = Math.hypot(e.clientX - g.x0, e.clientY - g.y0);
    if (g.kind === 'touch' && !g.selecting) {
      // The finger is scrolling the page.
      if (moved > TOUCH_SLOP) {
        clearTimeout(g.timer);
        gesture.current = null;
      }
      return;
    }
    if (!g.dragging && moved < DRAG_START && !g.selecting) return;
    g.dragging = true;
    dragTo(e.clientX, e.clientY, g.copy);
    autoScroll();
  };

  const onPointerUp = (e) => {
    const g = gesture.current;
    if (!g || e.pointerId !== g.id) return;
    gesture.current = null;
    clearTimeout(g.timer);
    endDrag();
    if (g.kind === 'touch') {
      if (g.selecting) return;
      // A tap: it extends a touch selection, otherwise it places the caret.
      if (touchAnchor.current != null && selection(latest.current.sequence) && g.chip != null) extendTouch(g.chip >= touchAnchor.current ? g.chip + 1 : g.chip);
      else place(g.point);
      return;
    }
    if (g.kind !== 'lift') return;
    if (!g.dragging) place(g.point);
    else if (tape.current) sequenceActions.moveSelection(caretAt(tape.current, e.clientX, e.clientY), { copy: isCopyDrag(e) });
  };

  const onPointerCancel = (e) => {
    const g = gesture.current;
    if (!g || e.pointerId !== g.id) return;
    clearTimeout(g.timer);
    gesture.current = null;
    endDrag();
  };

  // While selected inputs are dragged: Ctrl / Alt switches between moving and copying, Escape puts them back.
  useEffect(() => {
    if (!lift) return undefined;
    const onKey = (e) => {
      const g = gesture.current;
      if (!g || g.kind !== 'lift') return;
      if (e.key === 'Escape') {
        e.preventDefault();
        e.stopPropagation();
        gesture.current = null;
        endDrag();
        return;
      }
      if (e.key === 'Control' || e.key === 'Meta' || e.key === 'Alt') {
        g.copy = isCopyDrag(e);
        dragTo(g.x1, g.y1, g.copy);
      }
    };
    window.addEventListener('keydown', onKey, true);
    window.addEventListener('keyup', onKey, true);
    return () => {
      window.removeEventListener('keydown', onKey, true);
      window.removeEventListener('keyup', onKey, true);
    };
  }, [Boolean(lift)]);

  const onContextMenu = (e) => {
    e.preventDefault();
    // A long press on touch screens is handled above.
    if (pointerType.current === 'touch' || !tape.current) return;
    const chip = chipAt(e.target);
    const current = selection(latest.current.sequence);
    if (chip == null) place(pointAt(tape.current, e.clientX, e.clientY));
    else if (!current || chip < current.start || chip >= current.end) sequenceActions.select(chip, chip + 1);
    onMenu?.({ x: e.clientX, y: e.clientY });
  };

  const handlers = { onPointerDown, onPointerMove, onPointerUp, onPointerCancel, onLostPointerCapture: onPointerCancel, onContextMenu };

  if (!sequence.items.length) {
    return (
      <div className={styles.empty} ref={tape} tabIndex={-1} {...handlers}>
        <span className={styles.caret} data-caret />
        <PixelMaple size={52} interactive={false} />
        <p>{emptyHint}</p>
      </div>
    );
  }

  const startMember = team.slots[start];
  const leads = lift ? performers(sequence.items, start) : null;

  return (
    <div className={`${styles.tape} ${range ? styles.selecting : ''} ${lift ? styles.lifting : ''}`} ref={tape} tabIndex={-1} {...handlers}>
      {groups.map((group, g) => {
        const member = team.slots[group.position];
        const character = member && catalog.character[member.id];
        const slot = group.position + 1;
        return (
          <div key={`${g}-${group.indices[0]}`} className={styles.phrase} style={{ '--slot': `var(--slot-${slot})`, '--slot-soft': `var(--slot-${slot}-soft)`, '--slot-ink': `var(--slot-${slot}-ink)` }}>
            {group.opener == null && g === 0 && startMember && (
              <span className={styles.lead} title={t('team.starter')}>
                <Portrait src={character?.portrait} name={character?.name} element={character?.element} size={26} shape="round" />
              </span>
            )}
            {group.indices.map((index) => {
              const input = sequence.items[index];
              const selected = Boolean(range && index >= range.start && index < range.end);
              return (
                <Chip
                  key={input.uid}
                  index={index}
                  input={input}
                  step={steps.get(input.uid)}
                  axis={axis}
                  team={team}
                  catalog={catalog}
                  character={character}
                  selected={selected}
                  caret={spot?.index === index ? spot.side : null}
                  drop={drop ? dropSide(sequence.items, drop, index) : null}
                />
              );
            })}
          </div>
        );
      })}
      {bands.map((band, i) => (
        <span key={i} className={styles.band} style={band} aria-hidden="true" />
      ))}
      {lift && <Ghost items={sequence.items} leads={leads} range={lift} copy={lift.copy} at={lift} gesture={gesture} />}
    </div>
  );
}

/**
 * One continuous highlight per row behind the selected chips. Measured after layout,
 * again once chips have settled from their move animations, and whenever the tape
 * resizes (rows rewrap).
 */
function useSelectionBands(tape, range, items, model) {
  const [bands, setBands] = useState([]);
  const start = range?.start ?? -1;
  const end = range?.end ?? -1;
  useLayoutEffect(() => {
    const el = tape.current;
    if (!el || start < 0) {
      setBands((b) => (b.length ? [] : b));
      return undefined;
    }
    const measure = () => setBands(selectionBands(el, start, end));
    measure();
    const settle = setTimeout(measure, 380);
    const observer = new ResizeObserver(measure);
    observer.observe(el);
    return () => {
      clearTimeout(settle);
      observer.disconnect();
    };
  }, [tape, start, end, items, model]);
  return bands;
}

/** Which side of chip `index` the drop marker is drawn on, if any. */
function dropSide(items, drop, index) {
  const spot = caretSpot(items, drop.index, drop.rowEnd);
  return spot?.index === index ? spot.side : null;
}

/** The dragged inputs under the pointer: the first few as a stack, and how many there are. */
function Ghost({ items, leads, range, copy, at, gesture }) {
  const ref = useRef(null);
  useLayoutEffect(() => {
    if (gesture.current) gesture.current.ghost = ref.current;
    ref.current?.style.setProperty('transform', `translate(${at.x + 14}px, ${at.y + 12}px)`);
    return () => {
      if (gesture.current) gesture.current.ghost = null;
    };
  }, []);
  const picks = items.slice(range.start, Math.min(range.end, range.start + 3));
  return createPortal(
    <div ref={ref} className={styles.ghost} aria-hidden="true">
      <span className={styles.ghostStack}>
        {picks.map((input, i) => {
          const slot = (leads?.[range.start + i] ?? 0) + 1;
          return (
            <span key={input.uid} className={styles.ghostIcon} style={{ '--slot': `var(--slot-${slot})`, '--slot-soft': `var(--slot-${slot}-soft)`, '--slot-ink': `var(--slot-${slot}-ink)`, zIndex: 3 - i }}>
              <Icon name={input.action === 'switch' ? 'swap' : input.action} size={13} />
            </span>
          );
        })}
      </span>
      <span>{range.end - range.start}</span>
      {copy && (
        <span className={styles.ghostCopy}>
          <Icon name="plus" size={10} strokeWidth={2.6} />
        </span>
      )}
    </div>,
    document.body,
  );
}

const Chip = memo(function Chip({ index, input, step, axis, team, catalog, character, selected, caret, drop }) {
  const state = step?.state ?? 'pending';
  // Times on the timeline chosen for the replay: on the dungeon timeline a time stop takes none.
  const at = (ms) => (ms == null || !axis ? ms : axis.at(ms));
  const duration = step && step.end != null && step.start != null ? at(step.end) - at(step.start) : null;
  // Pointer presses are handled by the tape; this answers Enter or Space on a focused chip.
  const place = (e) => {
    if (e.detail === 0) sequenceActions.setCaret(index + 1);
  };
  const remove = (e) => {
    e.stopPropagation();
    sequenceActions.removeAt(index);
  };
  const marks = (
    <>
      {caret && <span className={styles.caret} data-caret data-side={caret} />}
      {drop && <span className={styles.drop} data-side={drop} />}
    </>
  );
  const wrapClass = `${styles.wrap} ${selected ? styles.selected : ''}`;

  if (input.action === 'switch') {
    const member = team.slots[input.position];
    const target = member && catalog.character[member.id];
    const casts = step?.casts ?? [];
    const tip = (
      <div className={styles.tip}>
        <strong>{target ? t('composer.switchTo', { name: target.name }) : t('composer.invalidSlot', { n: input.position + 1 })}</strong>
        {casts.length > 0 ? casts.map((c, i) => <span key={i}>{`${catalog.character[team.slots[c.position]?.id]?.name ?? ''} · ${c.name}`}</span>) : step?.state === 'ok' && <span>{t('composer.noTrigger')}</span>}
        {step?.start != null && <span className={styles.tipTime}>{seconds(at(step.start))}</span>}
        {step?.reason && <span className={styles.tipError}>{step.reason}</span>}
      </div>
    );
    return (
      <motion.span className={wrapClass} data-index={index} layout="position" initial={{ scale: 0.6, opacity: 0 }} animate={{ scale: 1, opacity: 1 }} transition={{ type: 'spring', stiffness: 600, damping: 30 }}>
        <Tooltip content={tip}>
          <button
            type="button"
            className={`${styles.switch} ${styles[state]}`}
            onClick={place}
           
            aria-label={target ? t('composer.switchTo', { name: target.name }) : t('composer.invalidSlot', { n: input.position + 1 })}
          >
            <Icon name="swap" size={13} className={styles.switchIcon} />
            {target ? <Portrait src={target.portrait} name={target.name} element={target.element} size={26} shape="round" /> : <span className={styles.ghostSlot}>{input.position + 1}</span>}
            {casts.length > 0 && <span className={styles.triggers}>{(casts.find((c) => c.input === 'entry') ?? casts[0]).name}</span>}
          </button>
        </Tooltip>
        <button type="button" className={styles.remove} data-remove tabIndex={-1} aria-label={t('composer.remove')} onClick={remove}>
          <Icon name="close" size={11} strokeWidth={2.4} />
        </button>
        {marks}
      </motion.span>
    );
  }

  const label = chipLabel(input, step, character);
  // A kibo move takes none of its partner's time, but runs a while of its own: the tooltip gives that span.
  const instant = input.action === 'kibo';
  const move = instant ? step?.casts?.find((c) => c.input === 'kibo' && c.endMs > c.startMs) : null;
  // A joint strike's cast is named after its kind as well; the line below already gives that.
  const title = input.action === 'jointStrike' ? label : (step?.casts?.[0]?.name ?? t(`action.${input.action}`));
  const span = move ? `${seconds(at(move.startMs))} → ${seconds(at(move.endMs))}` : instant ? seconds(at(step?.start)) : `${seconds(at(step?.start))} → ${seconds(at(step?.end))}`;
  const tip = (
    <div className={styles.tip}>
      <strong>{title}</strong>
      <span>{t(`action.${input.action}`)}</span>
      {step?.start != null && <span className={styles.tipTime}>{span}</span>}
      {step?.reason && <span className={styles.tipError}>{step.reason}</span>}
      {state === 'skipped' && <span className={styles.tipError}>{t('composer.notRun')}</span>}
    </div>
  );
  return (
    <motion.span className={wrapClass} data-index={index} layout="position" initial={{ scale: 0.6, opacity: 0, y: 4 }} animate={{ scale: 1, opacity: 1, y: 0 }} transition={{ type: 'spring', stiffness: 600, damping: 30 }}>
      <Tooltip content={tip}>
        <button type="button" className={`${styles.chip} ${styles[state]} ${instant ? styles.instant : ''} ${styles[`a-${input.action}`]}`} onClick={place}>
          <span className={styles.chipIcon}>
            <Icon name={input.action} size={15} />
          </span>
          <span className={styles.chipText}>
            <span className={styles.chipLabel}>{label}</span>
            {!instant && <span className={styles.bar} style={{ width: duration ? Math.max(6, Math.min(MAX_BAR, (duration / 1000) * 28)) : 6 }} />}
          </span>
          {state === 'failed' && <Icon name="warning" size={14} className={styles.failIcon} />}
        </button>
      </Tooltip>
      <button type="button" className={styles.remove} data-remove tabIndex={-1} aria-label={t('composer.remove')} onClick={remove}>
        <Icon name="close" size={11} strokeWidth={2.4} />
      </button>
      {marks}
    </motion.span>
  );
});
