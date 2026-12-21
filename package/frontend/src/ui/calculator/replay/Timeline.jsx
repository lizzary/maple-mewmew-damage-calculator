import { useCallback, useEffect, useId, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { t } from '../../../i18n/index.js';
import { elementLabel } from '../../../data/labels.js';
import { compact, number, seconds as fmtSeconds } from '../../../data/format.js';
import { AXES, stoppedWithin, stopsWithin } from '../../../data/timeAxis.js';
import { playback } from '../../../bridge/playback.js';
import { prefActions, useTimeAxisKind } from '../../../bridge/session.js';
import { useElementSize, useIsMobile, useReducedMotion } from '../../../bridge/ui.js';
import { IconButton } from '../../kit/Button.jsx';
import { Segmented, Switch } from '../../kit/Segmented.jsx';
import { Portrait } from '../../kit/Portrait.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { ElementIcon } from '../../icons/ElementIcon.jsx';
import { EffectDetails, sourceIcon } from './EffectChip.jsx';
import { KiboKey } from './KiboKey.jsx';
import styles from './Timeline.module.css';

const PAD = 14;
const LABEL_W = 148;
const ROW = { ruler: 26, stops: 20, lane: 34, kibo: 26, group: 24, track: 20, mark: 20, damage: 100, hp: 36, toughness: 36 };
/** Portraits beside the lanes: a member's, with its ring, and their kibo's, centred under it. */
const AVATAR = { lane: 22, kibo: 18, ring: 2 };
const TICK_STEPS = [100, 200, 250, 500, 1000, 2000, 5000, 10000, 15000, 30000, 60000];
const MIN_PX_PER_S = 24;
const MAX_PX_PER_S = 600;
/** The narrowest a time stop, or the part of one, is drawn on the global timeline. */
const MIN_STOP = 2;
/** How long the marks take to slide from one timeline to the other. */
const MORPH_MS = 480;

function groupLabel(group, replay) {
  if (group === 'enemy') return t('replay.enemyEffects');
  if (group === 'team') return t('replay.teamEffects');
  const position = Number(group.split(':')[1]);
  return t('replay.selfEffects', { name: replay.memberAt[position]?.name ?? '' });
}

/** Rows of the track view with their vertical positions; `stopsShown` (0–1) opens the row of time stops. */
function layoutRows(replay, collapsed, stopsShown) {
  const rows = [];
  let y = 0;
  const push = (row) => {
    rows.push({ ...row, y });
    y += row.height;
  };
  push({ kind: 'ruler', height: ROW.ruler });
  // Where the dungeon timer stood still, right under the times.
  if (stopsShown > 0) push({ kind: 'stops', height: ROW.stops * stopsShown, shown: stopsShown });
  // A kibo that moved or dealt damage has a lane of its own under its partner's.
  const kiboActive = new Set([...replay.casts.filter((c) => c.kibo).map((c) => c.position), ...replay.kiboImpacts.map((i) => i.position)]);
  for (const m of replay.members) {
    const kibo = Boolean(m.kibo) && kiboActive.has(m.position);
    push({ kind: 'lane', height: ROW.lane, member: m, kibo });
    if (kibo) push({ kind: 'kibo', height: ROW.kibo, member: m });
  }
  let current = null;
  for (const track of replay.effectTracks) {
    if (track.group !== current) {
      current = track.group;
      const count = replay.effectTracks.filter((t2) => t2.group === current).length;
      push({ kind: 'group', height: ROW.group, group: current, count, collapsed: collapsed.has(current) });
    }
    if (!collapsed.has(track.group)) push({ kind: 'track', height: ROW.track, track });
  }
  const elements = Object.keys(replay.marks);
  if (elements.length) {
    push({ kind: 'group', height: ROW.group, group: 'marks', count: elements.length, collapsed: collapsed.has('marks') });
    if (!collapsed.has('marks')) for (const element of elements) push({ kind: 'mark', height: ROW.mark, element });
  }
  push({ kind: 'damage', height: ROW.damage });
  push({ kind: 'hp', height: ROW.hp });
  // Only finite toughness runs out, breaks and comes back.
  if (replay.target.toughnessMode === 'finite') push({ kind: 'toughness', height: ROW.toughness });
  return { rows, height: y };
}

/** "星喵舞步·重击" -> "重击" when the family name is known. */
function shortName(name, family) {
  return family && name.startsWith(`${family}·`) ? name.slice(family.length + 1) : name;
}

function tickStep(pxPerMs) {
  return TICK_STEPS.find((step) => step * pxPerMs >= 56) ?? 60000;
}

/** How a timeline is laid out at a zoom (px per second, null to fit): scale, canvas width and the x of a global moment. */
function axisView(axis, zoom, available) {
  const fit = axis.duration > 0 ? (available / axis.duration) * 1000 : 100;
  const pxPerS = Math.min(MAX_PX_PER_S, Math.max(MIN_PX_PER_S, zoom ?? fit));
  const pxPerMs = pxPerS / 1000;
  return {
    axis,
    pxPerS,
    pxPerMs,
    width: Math.max(available + PAD * 2, axis.duration * pxPerMs + PAD * 2),
    x: (time) => PAD + axis.at(time) * pxPerMs,
  };
}

/** Ease-out cubic, and the progress at which it reaches a value. */
const ease = (p) => 1 - (1 - p) ** 3;
const unease = (k) => 1 - Math.cbrt(1 - k);

/**
 * The timeline on screen while the chosen one changes: as `p` runs from 0 to 1 every
 * mark slides from where `from` puts it to where `to` does, so the time stops fold away
 * or open up in place. Turning back halfway goes back from where the marks are.
 */
function useMorph(kind, reduced) {
  const [morph, setMorph] = useState({ from: kind, to: kind, p: 1 });
  const current = useRef(morph);
  current.current = morph;
  useEffect(() => {
    const was = current.current;
    if (was.to === kind && was.p >= 1) return undefined;
    if (reduced) {
      setMorph({ from: kind, to: kind, p: 1 });
      return undefined;
    }
    // Carry on where the marks are: further along the same way, back the way they came,
    // or from the start.
    const onward = was.to === kind;
    const from = onward ? was.from : was.to;
    const p0 = onward ? was.p : was.p < 1 && was.from === kind ? unease(1 - ease(was.p)) : 0;
    const begun = performance.now() - p0 * MORPH_MS;
    let frame = requestAnimationFrame(function step(now) {
      const p = Math.min(1, (now - begun) / MORPH_MS);
      setMorph(p < 1 ? { from, to: kind, p } : { from: kind, to: kind, p: 1 });
      if (p < 1) frame = requestAnimationFrame(step);
    });
    return () => cancelAnimationFrame(frame);
  }, [kind, reduced]);
  return morph;
}

/** A rectangle with its left and right corners rounded separately. */
function roundedRect(x, y, w, h, left, right) {
  const rl = Math.max(0, Math.min(left, w / 2, h / 2));
  const rr = Math.max(0, Math.min(right, w / 2, h / 2));
  return (
    `M${x + rl},${y}H${x + w - rr}` +
    (rr ? `A${rr},${rr} 0 0 1 ${x + w},${y + rr}` : '') +
    `V${y + h - rr}` +
    (rr ? `A${rr},${rr} 0 0 1 ${x + w - rr},${y + h}` : '') +
    `H${x + rl}` +
    (rl ? `A${rl},${rl} 0 0 1 ${x},${y + h - rl}` : '') +
    `V${y + rl}` +
    (rl ? `A${rl},${rl} 0 0 1 ${x + rl},${y}` : '') +
    'Z'
  );
}

/** Where a stop (or the part of one) is drawn: never narrower than `min`, centred on where it falls. */
function stopSpan(x, from, to, min) {
  const a = x(from);
  const b = x(to);
  const width = Math.max(min, b - a);
  return { left: (a + b) / 2 - width / 2, width };
}

export function Timeline({ replay }) {
  const [frameRef, size] = useElementSize();
  const labelWidth = useIsMobile() ? 104 : LABEL_W;
  const uid = useId().replace(/:/g, '');
  const fadeId = `fade${uid}`;
  const hatch = `url(#hatch${uid})`;
  const scroller = useRef(null);
  const playheadRef = useRef(null);
  const [zoom, setZoom] = useState(null); // px per second; null = fit
  const [follow, setFollow] = useState(true);
  const [collapsed, setCollapsed] = useState(() => new Set());
  const [tip, setTip] = useState(null);
  const kind = useTimeAxisKind();
  const morph = useMorph(kind, useReducedMotion());

  const available = Math.max(160, size.width - labelWidth - PAD * 2);
  const target = useMemo(() => axisView(replay.axes[morph.to], zoom, available), [replay, morph.to, zoom, available]);
  const source = useMemo(() => axisView(replay.axes[morph.from], zoom, available), [replay, morph.from, zoom, available]);
  const k = morph.p < 1 ? ease(morph.p) : 1;
  const x = useMemo(() => (k >= 1 ? target.x : (time) => source.x(time) + (target.x(time) - source.x(time)) * k), [source, target, k]);
  const width = source.width + (target.width - source.width) * k;
  const { axis, pxPerS, pxPerMs } = target;
  // Time stops are marked on the global timeline only: the dungeon timeline runs on the
  // dungeon clock, which simply does not move through them. While the timelines swap,
  // the marks fade as the stops fold, and their row closes (or opens) with them.
  const shown = replay.stops.length ? (morph.from === 'global' ? 1 - k : 0) + (morph.to === 'global' ? k : 0) : 0;
  const stops = useMemo(() => (shown > 0 ? { fill: hatch, opacity: shown, min: MIN_STOP * shown } : null), [hatch, shown]);
  const { rows, height } = useMemo(() => layoutRows(replay, collapsed, shown), [replay, collapsed, shown]);

  // While the timelines swap, the moment under the playhead (or mid-view, when the
  // playhead is out of sight) keeps its place on screen. It is measured on the render
  // where the choice changes, which still shows the timeline being left.
  const anchor = useRef(null);
  const shownKind = useRef(kind);
  useLayoutEffect(() => {
    const el = scroller.current;
    if (shownKind.current === kind) return;
    shownKind.current = kind;
    if (!el) return;
    const time = playback.get().time;
    const offset = x(time) - el.scrollLeft;
    const view = el.clientWidth;
    anchor.current = offset >= 0 && offset <= view ? { time, offset } : { time: axis.from((el.scrollLeft + view / 2 - PAD) / pxPerMs), offset: view / 2 };
  });
  useLayoutEffect(() => {
    const el = scroller.current;
    if (!anchor.current || !el) return;
    el.scrollLeft = x(anchor.current.time) - anchor.current.offset;
    if (morph.p >= 1) anchor.current = null;
  }, [x, morph.p]);

  // Playhead follows the clock without re-rendering the tracks.
  useLayoutEffect(() => {
    const update = () => {
      const { time, playing } = playback.get();
      const px = x(time);
      if (playheadRef.current) playheadRef.current.style.transform = `translateX(${px}px)`;
      const el = scroller.current;
      if (follow && playing && el && !anchor.current) {
        const left = el.scrollLeft;
        const view = el.clientWidth;
        if (px > left + view * 0.85 || px < left) el.scrollLeft = Math.max(0, px - view * 0.15);
      }
    };
    update();
    return playback.subscribe(update);
  }, [x, follow]);

  // Scrubbing on the track surface. A point on the dungeon timeline where time stood
  // still is the moment the stop begins.
  const timeAt = (clientX) => {
    const rect = scroller.current.getBoundingClientRect();
    return axis.from((clientX - rect.left + scroller.current.scrollLeft - PAD) / pxPerMs);
  };
  const pointers = useRef(new Map());
  const pinch = useRef(null);
  const resume = useRef(false);
  const onPointerDown = (e) => {
    pointers.current.set(e.pointerId, e.clientX);
    if (pointers.current.size === 2) {
      const [a, b] = [...pointers.current.values()];
      pinch.current = { distance: Math.abs(a - b), zoom: pxPerS };
      return;
    }
    if (e.button !== 0) return;
    e.currentTarget.setPointerCapture(e.pointerId);
    resume.current = playback.get().playing;
    playback.pause();
    playback.setScrubbing(true);
    playback.seek(timeAt(e.clientX));
  };
  const onPointerMove = (e) => {
    if (pointers.current.has(e.pointerId)) pointers.current.set(e.pointerId, e.clientX);
    if (pinch.current && pointers.current.size === 2) {
      const [a, b] = [...pointers.current.values()];
      const ratio = Math.abs(a - b) / Math.max(1, pinch.current.distance);
      setZoom(Math.min(MAX_PX_PER_S, Math.max(MIN_PX_PER_S, pinch.current.zoom * ratio)));
      return;
    }
    if (e.currentTarget.hasPointerCapture(e.pointerId)) {
      playback.seek(timeAt(e.clientX));
      setTip(null);
      return;
    }
    if (e.pointerType === 'mouse') setTip(describe(e, replay, timeAt(e.clientX), axis));
  };
  const onPointerUp = (e) => {
    pointers.current.delete(e.pointerId);
    if (pointers.current.size < 2) pinch.current = null;
    if (!e.currentTarget.hasPointerCapture(e.pointerId)) return;
    playback.setScrubbing(false);
    if (resume.current) playback.play();
  };

  // Ctrl/Cmd + wheel zooms around the pointer.
  useEffect(() => {
    const el = scroller.current;
    if (!el) return undefined;
    const onWheel = (e) => {
      if (!(e.ctrlKey || e.metaKey)) return;
      e.preventDefault();
      const rect = el.getBoundingClientRect();
      const anchorMs = (e.clientX - rect.left + el.scrollLeft - PAD) / pxPerMs;
      const next = Math.min(MAX_PX_PER_S, Math.max(MIN_PX_PER_S, pxPerS * (e.deltaY < 0 ? 1.18 : 1 / 1.18)));
      setZoom(next);
      requestAnimationFrame(() => {
        el.scrollLeft = PAD + (anchorMs * next) / 1000 - (e.clientX - rect.left);
      });
    };
    el.addEventListener('wheel', onWheel, { passive: false });
    return () => el.removeEventListener('wheel', onWheel);
  }, [pxPerMs, pxPerS]);

  const toggleGroup = (group) =>
    setCollapsed((set) => {
      const next = new Set(set);
      if (next.has(group)) next.delete(group);
      else next.add(group);
      return next;
    });

  // Seconds of the timeline shown; while the timelines swap, the old marks fade out
  // and the new ones in, each riding the moment it stands for.
  const tickSet = (view, opacity) => {
    const step = tickStep(view.pxPerMs);
    const list = [];
    for (let ms = 0; ms <= view.axis.duration + 0.5; ms += step) list.push({ key: `${view.axis.kind}${ms}`, ms, x: x(view.axis.from(ms)), opacity });
    return list;
  };
  const ticks = k >= 1 ? tickSet(target, 1) : [...tickSet(source, 1 - k), ...tickSet(target, k)];

  return (
    <div className={styles.timeline}>
      <div className={styles.toolbar}>
        <span className={styles.title}>{t('replay.timeline')}</span>
        <Segmented
          size="sm"
          value={kind}
          onChange={prefActions.setTimeAxis}
          ariaLabel={t('replay.timeline')}
          className={styles.axisSwitch}
          options={AXES.map((a) => ({ value: a, label: t(`replay.axis.${a}`), title: t(`replay.axisHint.${a}`) }))}
        />
        <div className={styles.tools}>
          <Switch checked={follow} onChange={setFollow} label={t('replay.follow')} />
          <IconButton icon="zoomOut" size="sm" label={t('replay.zoomOut')} onClick={() => setZoom(Math.max(MIN_PX_PER_S, pxPerS / 1.5))} />
          <IconButton icon="zoomIn" size="sm" label={t('replay.zoomIn')} onClick={() => setZoom(Math.min(MAX_PX_PER_S, pxPerS * 1.5))} />
          <IconButton icon="fit" size="sm" label={t('replay.fit')} onClick={() => setZoom(null)} active={zoom == null} />
        </div>
      </div>
      <div className={styles.frame} ref={frameRef}>
        <div className={styles.labels} style={{ height, '--lane-avatar': `${AVATAR.lane}px`, '--kibo-avatar': `${AVATAR.kibo}px` }}>
          {rows.map((row, i) => (
            <RowLabel key={i} row={row} replay={replay} onToggle={toggleGroup} />
          ))}
        </div>
        <div className={styles.scroll} ref={scroller} onPointerDown={onPointerDown} onPointerMove={onPointerMove} onPointerUp={onPointerUp} onPointerCancel={onPointerUp} onPointerLeave={() => setTip(null)}>
          <div className={styles.canvas} style={{ width, height }}>
            <svg width={width} height={height} className={styles.svg}>
              <defs>
                <linearGradient id={fadeId} x1="0" x2="1" y1="0" y2="0">
                  <stop offset="0" stopColor="#fffcf7" stopOpacity="0" />
                  <stop offset="1" stopColor="#fffcf7" stopOpacity="0.9" />
                </linearGradient>
                {/* Time stops are hatched wherever they are drawn. */}
                <pattern id={`hatch${uid}`} width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
                  <rect width="6" height="6" className={styles.hatchWash} />
                  <line x1="3" x2="3" y1="0" y2="6" className={styles.hatchLine} />
                </pattern>
              </defs>
              {rows.map((row, i) => (row.kind === 'group' ? <rect key={`g${i}`} x={0} y={row.y} width={width} height={row.height} className={styles.groupBand} /> : null))}
              {ticks.map((tick) => (
                <line key={tick.key} x1={tick.x} x2={tick.x} y1={ROW.ruler} y2={height} opacity={tick.opacity} className={styles.grid} />
              ))}
              {rows.map((row, i) => (
                <Row key={i} row={row} replay={replay} x={x} width={width} ticks={ticks} fadeId={fadeId} stops={stops} clipId={`clip${uid}r${i}`} />
              ))}
            </svg>
            <div className={styles.playhead} ref={playheadRef} style={{ height }}>
              <span className={styles.handle}>
                <Icon name="paw" size={12} />
              </span>
            </div>
          </div>
        </div>
      </div>
      {tip && createPortal(<div className={styles.tooltip} style={{ left: tip.x + 14, top: tip.y + 14 }}>{tip.content}</div>, document.body)}
    </div>
  );
}

function RowLabel({ row, replay, onToggle }) {
  const style = { top: row.y, height: row.height };
  switch (row.kind) {
    case 'stops':
      return (
        <div className={`${styles.label} ${styles.stopsLabel}`} style={{ ...style, opacity: row.shown }}>
          <Icon name="timeStop" size={14} />
          <span className={styles.labelText}>{t('replay.timeStop')}</span>
        </div>
      );
    case 'lane':
      return (
        <div className={styles.label} style={{ ...style, '--slot': `var(--slot-${row.member.position + 1})` }}>
          <Portrait src={row.member.portrait} name={row.member.name} element={row.member.element} size={AVATAR.lane} shape="round" ring={`var(--slot-${row.member.position + 1})`} />
          <span className={styles.labelText}>{row.member.name}</span>
        </div>
      );
    case 'kibo': {
      // The kibo's portrait hangs under its partner's, on the same centre line, joined by a
      // stem from one ring to the other.
      const top = AVATAR.ring - (ROW.lane - AVATAR.lane) / 2;
      const bottom = (row.height - AVATAR.kibo) / 2 - AVATAR.ring;
      return (
        <div className={`${styles.label} ${styles.kiboLabel}`} style={{ ...style, '--slot': `var(--slot-${row.member.position + 1})` }} title={row.member.kibo.name}>
          <span className={styles.stem} style={{ top, height: bottom - top }} aria-hidden="true" />
          <Portrait src={row.member.kibo.portrait} name={row.member.kibo.name} size={AVATAR.kibo} shape="round" ring="var(--kibo-ring)" />
          <span className={styles.labelText}>{row.member.kibo.name}</span>
        </div>
      );
    }
    case 'group':
      return (
        <button type="button" className={`${styles.label} ${styles.groupLabel}`} style={style} onClick={() => onToggle(row.group)} aria-expanded={!row.collapsed}>
          <Icon name={row.collapsed ? 'chevronRight' : 'chevronDown'} size={13} />
          <span className={styles.labelText}>{row.group === 'marks' ? t('replay.marks') : groupLabel(row.group, replay)}</span>
          <span className={styles.groupCount}>{row.count}</span>
        </button>
      );
    case 'track': {
      // Copies of an effect running side by side are numbered from its first row.
      const copy = row.track.copies > 1 ? row.track.copy + 1 : null;
      return (
        <div className={`${styles.label} ${styles.trackLabel}`} style={style} title={copy ? `${row.track.name} · ${t('replay.effectCopy', { n: copy })}` : row.track.name}>
          <Icon name={sourceIcon(row.track.source)} size={12} />
          <span className={styles.labelText}>{row.track.name}</span>
          {copy && <span className={styles.copyTag}>{copy}</span>}
        </div>
      );
    }
    case 'mark':
      return (
        <div className={`${styles.label} ${styles.trackLabel}`} style={style}>
          <ElementIcon element={row.element} size={12} title={false} />
          <span className={styles.labelText}>{elementLabel(row.element)}</span>
        </div>
      );
    case 'damage':
      return (
        <div className={`${styles.label} ${styles.chartLabel}`} style={style}>
          <span className={styles.labelText}>{t('replay.damage')}</span>
          <span className={styles.legend}>
            {replay.members.map((m) => (
              <span key={m.position} className={styles.legendItem}>
                <span className={styles.legendSwatch} style={{ background: `var(--slot-${m.position + 1})` }} />
                {m.name}
              </span>
            ))}
            {replay.kiboTotal > 0 && (
              <span className={styles.legendItem}>
                <KiboKey />
                {t('replay.kiboPart')}
              </span>
            )}
          </span>
        </div>
      );
    case 'hp':
      return (
        <div className={`${styles.label} ${styles.chartLabel}`} style={style}>
          <span className={styles.labelText}>{t('replay.targetHp')}</span>
        </div>
      );
    case 'toughness':
      return (
        <div className={`${styles.label} ${styles.chartLabel}`} style={style}>
          <span className={styles.labelText}>{t('replay.targetToughness')}</span>
        </div>
      );
    default:
      return null;
  }
}

function Row({ row, replay, x, width, ticks, fadeId, stops, clipId }) {
  switch (row.kind) {
    case 'ruler':
      return (
        <g>
          <rect x={0} y={0} width={width} height={ROW.ruler} className={styles.ruler} />
          {ticks.map((tick) => (
            <g key={tick.key} opacity={tick.opacity}>
              <line x1={tick.x} x2={tick.x} y1={ROW.ruler - 7} y2={ROW.ruler} className={styles.tick} />
              <text x={tick.x + 4} y={ROW.ruler - 9} className={styles.tickText}>
                {tick.ms >= 1000 || tick.ms === 0 ? `${tick.ms / 1000}s` : `${tick.ms / 1000}`}
              </text>
            </g>
          ))}
        </g>
      );
    case 'stops':
      return stops && <StopRow row={row} replay={replay} x={x} stops={stops} />;
    case 'lane':
      return <Lane row={row} replay={replay} x={x} width={width} stops={stops} />;
    case 'kibo':
      return <KiboLane row={row} replay={replay} x={x} width={width} stops={stops} />;
    case 'track':
      return <Track row={row} replay={replay} x={x} fadeId={fadeId} stops={stops} />;
    case 'mark':
      return <MarkRow row={row} replay={replay} x={x} stops={stops} clipId={clipId} />;
    case 'damage':
      return <DamageChart row={row} replay={replay} x={x} stops={stops} clipId={clipId} />;
    case 'hp':
      return <HpRow row={row} replay={replay} x={x} stops={stops} clipId={clipId} />;
    case 'toughness':
      return <ToughnessRow row={row} replay={replay} x={x} fadeId={fadeId} stops={stops} clipId={clipId} />;
    default:
      return null;
  }
}

/**
 * Every time stop of the run with how long it lasted, written inside it, or beside it
 * when it is too short. `stops` is how the stops are drawn: {fill, opacity, min}.
 */
function StopRow({ row, replay, x, stops }) {
  const y = row.y + row.height * 0.2;
  const h = row.height * 0.6;
  const marks = replay.stops.map((stop) => ({ stop, ...stopSpan(x, stop.start, stop.end, stops.min) }));
  return (
    <g opacity={stops.opacity}>
      {marks.map((m, i) => {
        const label = fmtSeconds(m.stop.end - m.stop.start, 2);
        const textWidth = label.length * 5.8;
        const need = textWidth + 12;
        const inside = m.width >= need;
        const room = (marks[i + 1]?.left ?? Infinity) - (m.left + m.width);
        const mid = m.left + m.width / 2;
        return (
          <g key={m.stop.index} data-kind="stop" data-index={m.stop.index}>
            <rect x={mid - Math.max(6, m.width / 2)} y={row.y} width={Math.max(12, m.width)} height={row.height} className={styles.hit} />
            <rect x={m.left} y={y} width={m.width} height={h} rx={2} className={styles.stopBlock} />
            <rect x={m.left} y={y} width={m.width} height={h} rx={2} fill={stops.fill} className={styles.stopHatch} />
            {inside && <rect x={mid - textWidth / 2 - 4} y={y + 2} width={textWidth + 8} height={h - 4} rx={2} className={styles.stopTag} />}
            {(inside || room >= need) && (
              <text x={inside ? mid : m.left + m.width + 4} y={y + h / 2 + 3.5} textAnchor={inside ? 'middle' : 'start'} className={styles.stopText}>
                {label}
              </text>
            )}
          </g>
        );
      })}
    </g>
  );
}

/** Hatching over the parts of a bar that passed during a time stop, kept inside the bar. */
function StopHatch({ parts, x, left, width, y, height, radius, stops }) {
  if (!stops || !parts.length) return null;
  return (
    <g opacity={stops.opacity}>
      {parts.map((part) => {
        const span = stopSpan(x, part.start, part.end, stops.min);
        const w = Math.min(width, span.width);
        const a = Math.min(Math.max(span.left, left), left + width - w);
        const rl = a <= left + 0.5 ? radius : 0;
        const rr = a + w >= left + width - 0.5 ? radius : 0;
        return <path key={part.index} d={roundedRect(a, y + 0.5, w, height - 1, rl - 0.5, rr - 0.5)} fill={stops.fill} className={styles.stopHatch} />;
      })}
    </g>
  );
}

/**
 * Hatching over what a chart row draws (the `shapes`, as path data) wherever the dungeon
 * timer stood still, between `top` and `top + height`.
 */
function ChartStops({ replay, x, top, height, shapes, stops, clipId }) {
  if (!stops) return null;
  return (
    <>
      <clipPath id={clipId}>
        {shapes.map((d, i) => (
          <path key={i} d={d} />
        ))}
      </clipPath>
      <g clipPath={`url(#${clipId})`} opacity={stops.opacity}>
        {replay.stops.map((stop) => {
          const span = stopSpan(x, stop.start, stop.end, stops.min);
          return <rect key={stop.index} x={span.left} y={top} width={span.width} height={height} fill={stops.fill} className={styles.stopHatch} />;
        })}
      </g>
    </>
  );
}

function Lane({ row, replay, x, width, stops }) {
  const position = row.member.position;
  const casts = replay.casts.filter((c) => c.position === position && !(c.kibo && row.kibo));
  const family = replay.members.find((m) => m.position === position)?.family;
  const mid = row.y + row.height / 2;
  const slot = `var(--slot-${position + 1})`;
  return (
    <g style={{ '--slot': slot, '--slot-soft': `var(--slot-${position + 1}-soft)` }}>
      <line x1={PAD} x2={width - PAD} y1={mid} y2={mid} className={styles.laneLine} />
      {casts.map((c) => {
        if (c.end > c.start) {
          const left = x(c.start) + 1;
          const w = Math.max(3, x(c.end) - x(c.start) - 2);
          const top = row.y + 6;
          const h = row.height - 12;
          const label = shortName(c.name, family);
          const fits = w > label.length * 11 + 12;
          return (
            <g key={c.id} data-kind="cast" data-id={c.id}>
              <rect x={left} y={top} width={w} height={h} rx={4} className={`${styles.castBlock} ${c.action === 'q' ? styles.castQ : c.action === 'e' ? styles.castE : ''}`} />
              {stops && c.stopped > 0 && <StopHatch parts={stopsWithin(replay.stops, c.start, c.end)} x={x} left={left} width={w} y={top} height={h} radius={4} stops={stops} />}
              {fits && (
                <text x={left + 6} y={mid + 4} className={styles.castText}>
                  {label}
                </text>
              )}
            </g>
          );
        }
        const cx = x(c.start);
        return (
          <g key={c.id} data-kind="cast" data-id={c.id}>
            <rect x={cx - 5} y={mid - 5} width={10} height={10} transform={`rotate(45 ${cx} ${mid})`} className={c.input === 'kibo' ? styles.kiboMark : styles.instantMark} />
          </g>
        );
      })}
    </g>
  );
}

/** A star of `points` rays around (cx, cy): where a kibo's hits land. */
function burst(cx, cy, r, points = 8) {
  let d = '';
  for (let i = 0; i < points * 2; i++) {
    const angle = (i * Math.PI) / points - Math.PI / 2;
    const radius = i % 2 ? r * 0.48 : r;
    d += `${i ? 'L' : 'M'}${(cx + radius * Math.cos(angle)).toFixed(2)},${(cy + radius * Math.sin(angle)).toFixed(2)}`;
  }
  return `${d}Z`;
}

/**
 * A kibo's lane under its partner's: each signature move from its start to its end, when
 * all its hits land, and a burst wherever its damage lands, sized by how much; a joint
 * strike's lands in gold. Ticks of an effect it left (burning, poison) are dots.
 */
function KiboLane({ row, replay, x, width, stops }) {
  const position = row.member.position;
  const casts = replay.casts.filter((c) => c.kibo && c.position === position);
  const impacts = replay.kiboImpacts.filter((i) => i.position === position);
  const largest = Math.max(1, ...replay.kiboImpacts.filter((i) => !i.periodic).map((i) => i.damage));
  const mid = row.y + row.height / 2;
  const top = row.y + 5;
  const h = row.height - 10;
  return (
    <g style={{ '--slot': `var(--slot-${position + 1})` }}>
      <line x1={PAD} x2={width - PAD} y1={mid} y2={mid} className={styles.kiboLine} />
      {casts.map((c) => {
        if (c.end <= c.start) {
          const cx = x(c.start);
          return (
            <g key={c.id} data-kind="kiboCast" data-id={c.id}>
              <rect x={cx - 5} y={mid - 5} width={10} height={10} transform={`rotate(45 ${cx} ${mid})`} className={styles.kiboMark} />
            </g>
          );
        }
        const left = x(c.start) + 1;
        const w = Math.max(4, x(c.end) - x(c.start) - 2);
        const fits = w > c.name.length * 11 + 22;
        return (
          <g key={c.id} data-kind="kiboCast" data-id={c.id}>
            <rect x={left} y={top} width={w} height={h} rx={h / 2} className={styles.kiboCast} />
            {stops && c.stopped > 0 && <StopHatch parts={stopsWithin(replay.stops, c.start, c.end)} x={x} left={left} width={w} y={top} height={h} radius={h / 2} stops={stops} />}
            {fits && (
              <text x={left + 9} y={mid + 3.5} className={styles.kiboCastText}>
                {c.name}
              </text>
            )}
          </g>
        );
      })}
      {impacts.map((impact) => {
        const cx = x(impact.time);
        if (impact.periodic) {
          return (
            <g key={impact.id} data-kind="impact" data-id={impact.id}>
              <circle cx={cx} cy={mid} r={6} className={styles.hit} />
              <circle cx={cx} cy={mid} r={2.2} className={styles.impactTick} />
            </g>
          );
        }
        const r = 4.5 + 4.5 * Math.sqrt(impact.damage / largest);
        return (
          <g key={impact.id} data-kind="impact" data-id={impact.id}>
            <circle cx={cx} cy={mid} r={r + 3} className={styles.hit} />
            <path d={burst(cx, mid, r)} className={`${styles.impact} ${impact.jointStrike ? styles.impactJoint : ''}`} />
          </g>
        );
      })}
    </g>
  );
}

function Track({ row, replay, x, fadeId, stops }) {
  const track = row.track;
  const owner = replay.memberAt[track.position];
  const enemy = track.group === 'enemy';
  const slot = owner ? `var(--slot-${owner.position + 1})` : 'var(--ink-3)';
  const y = row.y + 3;
  const h = row.height - 6;
  return (
    <g style={{ '--slot': slot }}>
      {track.segments.map((s, i) => {
        const x1 = x(s.start);
        const w = Math.max(2, x(s.end) - x1);
        return (
          <g key={s.effectId} data-kind="effect" data-id={s.effectId}>
            <rect x={x1} y={y} width={w} height={h} rx={3} className={enemy ? styles.debuff : styles.buff} />
            {stops && <StopHatch parts={stopsWithin(replay.stops, s.start, s.end)} x={x} left={x1} width={w} y={y} height={h} radius={3} stops={stops} />}
            {s.open && <rect x={Math.max(x1, x(s.end) - 22)} y={y} width={Math.min(22, w)} height={h} fill={`url(#${fadeId})`} />}
            {i > 0 && track.segments[i - 1].end === s.start && <line x1={x1} x2={x1} y1={y - 1} y2={y + h + 1} className={styles.refresh} />}
          </g>
        );
      })}
    </g>
  );
}

function MarkRow({ row, replay, x, stops, clipId }) {
  const points = replay.marks[row.element];
  const base = row.y + row.height - 3;
  const scale = (row.height - 6) / 5;
  let d = `M ${x(0)} ${base}`;
  points.forEach((p, i) => {
    const next = points[i + 1]?.time ?? replay.duration;
    const top = base - p.count * scale;
    d += ` L ${x(p.time)} ${top} L ${x(next)} ${top}`;
  });
  d += ` L ${x(replay.duration)} ${base} Z`;
  return (
    <g data-kind="mark" data-element={row.element} style={{ '--el': `var(--el-${row.element})` }}>
      <rect x={PAD} y={row.y} width={Math.max(0, x(replay.duration) - PAD)} height={row.height} className={styles.hit} />
      <path d={d} className={styles.markArea} />
      <ChartStops replay={replay} x={x} top={row.y} height={row.height} shapes={[d]} stops={stops} clipId={clipId} />
    </g>
  );
}

/** The area between two running totals over the points of a series, as steps. */
function band(points, x, y, end, lowerOf, upperOf) {
  let upper = '';
  points.forEach((p, i) => {
    const next = points[i + 1]?.time ?? end;
    upper += `${i === 0 ? 'M' : 'L'} ${x(p.time)} ${y(upperOf(p))} L ${x(next)} ${y(upperOf(p))} `;
  });
  let lower = '';
  [...points].reverse().forEach((p, i, list) => {
    const next = list[i - 1]?.time ?? end;
    lower += `L ${x(next)} ${y(lowerOf(p))} L ${x(p.time)} ${y(lowerOf(p))} `;
  });
  return { area: `${upper}${lower}Z`, line: upper };
}

/**
 * Cumulative damage, stacked by member. Each member's band holds what they dealt
 * themselves and, in a lighter shade above a thin edge, what their kibo dealt.
 */
function DamageChart({ row, replay, x, stops, clipId }) {
  const top = row.y + 22;
  const bottom = row.y + row.height - 8;
  const max = Math.max(1, replay.total);
  const y = (v) => bottom - (v / max) * (bottom - top);
  const order = replay.members.map((m) => m.position);
  const zero = Object.fromEntries(order.map((p) => [p, 0]));
  const points = [{ time: 0, values: zero, kibo: zero }, ...replay.series];
  const paths = order.map((position, index) => {
    const below = (p) => order.slice(0, index).reduce((sum, q) => sum + (p.values[q] ?? 0), 0);
    const own = (p) => below(p) + (p.values[position] ?? 0) - (p.kibo?.[position] ?? 0);
    const above = (p) => below(p) + (p.values[position] ?? 0);
    const whole = band(points, x, y, replay.duration, below, above);
    if (!points.some((p) => p.kibo?.[position] > 0)) return { position, area: whole.area, line: whole.line, own: whole.area, kibo: null, edge: null };
    const mine = band(points, x, y, replay.duration, below, own);
    return { position, area: whole.area, line: whole.line, own: mine.area, kibo: band(points, x, y, replay.duration, own, above).area, edge: mine.line };
  });
  const gridValues = [0.5, 1].map((f) => f * max);
  return (
    <g data-kind="damage">
      <rect x={PAD} y={row.y} width={Math.max(0, x(replay.duration) - PAD)} height={row.height} className={styles.hit} />
      {gridValues.map((v) => (
        <g key={v}>
          <line x1={PAD} x2={x(replay.duration)} y1={y(v)} y2={y(v)} className={styles.hair} />
          <text x={PAD + 2} y={y(v) - 3} className={styles.axisText}>
            {compact(v)}
          </text>
        </g>
      ))}
      <line x1={PAD} x2={x(replay.duration)} y1={bottom} y2={bottom} className={styles.axis} />
      {paths.map((p) => (
        <g key={p.position} style={{ '--slot': `var(--slot-${p.position + 1})` }}>
          <path d={p.own} className={styles.damageArea} />
          {p.kibo && <path d={p.kibo} className={styles.kiboArea} />}
          {p.edge && <path d={p.edge} className={styles.kiboEdge} />}
          <path d={p.line} className={styles.damageLine} />
        </g>
      ))}
      <ChartStops replay={replay} x={x} top={top} height={bottom - top} shapes={paths.map((p) => p.area)} stops={stops} clipId={clipId} />
    </g>
  );
}

function HpRow({ row, replay, x, stops, clipId }) {
  const target = replay.target;
  const top = row.y + 6;
  const bottom = row.y + row.height - 6;
  const finite = target.hpMode === 'finite';
  const y = (hp) => bottom - (finite ? hp / target.maxHp : 1) * (bottom - top);
  let d = '';
  replay.targetSeries.forEach((p, i) => {
    const next = replay.targetSeries[i + 1]?.time ?? replay.duration;
    d += `${i === 0 ? 'M' : 'L'} ${x(p.time)} ${y(p.hp)} L ${x(next)} ${y(p.hp)} `;
  });
  const area = `${d} L ${x(replay.duration)} ${bottom} L ${x(0)} ${bottom} Z`;
  return (
    <g data-kind="hp">
      <rect x={PAD} y={row.y} width={Math.max(0, x(replay.duration) - PAD)} height={row.height} className={styles.hit} />
      <line x1={PAD} x2={x(replay.duration)} y1={bottom} y2={bottom} className={styles.axis} />
      <path d={area} className={styles.hpArea} />
      <path d={d} className={styles.hpLine} />
      <ChartStops replay={replay} x={x} top={top} height={bottom - top} shapes={[area]} stops={stops} clipId={clipId} />
    </g>
  );
}

/**
 * The dummy's toughness over time, with each break and the stand-up after it behind the
 * line. A stage the rotation does not finish fades out at the end, like an open effect.
 */
function ToughnessRow({ row, replay, x, fadeId, stops, clipId }) {
  const target = replay.target;
  const top = row.y + 6;
  const bottom = row.y + row.height - 6;
  const y = (toughness) => bottom - Math.min(1, toughness / Math.max(1, target.maxToughness)) * (bottom - top);
  let d = '';
  replay.targetSeries.forEach((p, i) => {
    const next = replay.targetSeries[i + 1]?.time ?? replay.duration;
    d += `${i === 0 ? 'M' : 'L'} ${x(p.time)} ${y(p.toughness)} L ${x(next)} ${y(p.toughness)} `;
  });
  const end = replay.duration;
  const band = { y: row.y + 3, height: row.height - 6 };
  const area = `${d} L ${x(end)} ${bottom} L ${x(0)} ${bottom} Z`;
  // The breaks and stand-ups are hatched with the toughness under them.
  const spans = replay.breaks.map((b) => {
    const from = x(b.start);
    const to = x(Math.min(b.recovered, end));
    return `M ${from} ${band.y} H ${Math.max(from + 2, to)} V ${band.y + band.height} H ${from} Z`;
  });
  return (
    <g data-kind="toughness">
      <rect x={PAD} y={row.y} width={Math.max(0, x(end) - PAD)} height={row.height} className={styles.hit} />
      {replay.breaks.map((b, i) => {
        const brokenTo = Math.min(b.end, end);
        const risenTo = Math.min(b.recovered, end);
        const width = x(brokenTo) - x(b.start);
        const open = b.recovered > end;
        return (
          <g key={b.start} data-kind="break" data-index={i}>
            <rect x={x(b.start)} y={band.y} width={Math.max(2, width)} height={band.height} rx={3} className={styles.breakBand} />
            {risenTo > b.end && <rect x={x(b.end)} y={band.y} width={Math.max(1, x(risenTo) - x(b.end))} height={band.height} rx={2} className={styles.riseBand} />}
            {open && <rect x={Math.max(x(b.start), x(end) - 22)} y={band.y} width={Math.min(22, x(end) - x(b.start))} height={band.height} fill={`url(#${fadeId})`} />}
            {width > 44 && (
              <text x={x(b.start) + 6} y={band.y + band.height / 2 + 4} className={styles.breakText}>
                {t('replay.breakSpan')}
              </text>
            )}
          </g>
        );
      })}
      <line x1={PAD} x2={x(end)} y1={bottom} y2={bottom} className={styles.axis} />
      <path d={area} className={styles.toughArea} />
      <path d={d} className={styles.toughLine} />
      <ChartStops replay={replay} x={x} top={band.y} height={band.height} shapes={[area, ...spans]} stops={stops} clipId={clipId} />
    </g>
  );
}

/** "时停 1.93s" for something that ran through time stops, on the global timeline only. */
function StoppedLine({ ms, axis }) {
  if (axis.kind !== 'global' || !(ms > 0)) return null;
  return (
    <span className={styles.tipStop}>
      <Icon name="timeStop" size={12} />
      {t('replay.timeStopFor', { s: fmtSeconds(ms, 2) })}
    </span>
  );
}

/** Tooltip content for whatever is under the pointer; times are read on the timeline shown. */
function describe(e, replay, time, axis) {
  const node = e.target.closest?.('[data-kind]');
  if (!node) return null;
  const kind = node.dataset.kind;
  const at = { x: e.clientX, y: e.clientY };
  const when = (ms) => fmtSeconds(axis.at(ms), 2);
  const now = when(Math.max(0, time));
  if (kind === 'stop') {
    const stop = replay.stops[Number(node.dataset.index)];
    if (!stop) return null;
    return {
      ...at,
      content: (
        <div className={styles.tipBody}>
          <strong>{t('replay.timeStopFor', { s: fmtSeconds(stop.end - stop.start, 2) })}</strong>
          {stop.casts.map((id) => {
            const cast = replay.casts[id];
            return <span key={id}>{`${replay.memberAt[cast.position]?.name ?? ''} · ${cast.name}`}</span>;
          })}
          <span className={styles.tipTime}>{axis.kind === 'global' ? `${when(stop.start)} → ${when(stop.end)}` : when(stop.start)}</span>
        </div>
      ),
    };
  }
  if (kind === 'kiboCast') {
    const cast = replay.casts[Number(node.dataset.id)];
    const member = replay.memberAt[cast.position];
    const landed = replay.kiboImpacts.find((i) => i.position === cast.position && i.time === cast.end);
    return {
      ...at,
      content: (
        <div className={styles.tipBody}>
          <strong>{cast.name}</strong>
          <span>
            {member?.kibo?.name ?? ''} · {member?.name ?? ''}
          </span>
          {landed && <span>{`${t('replay.hits', { n: landed.count })} · ${number(landed.damage)}`}</span>}
          <span className={styles.tipTime}>{cast.end > cast.start ? `${when(cast.start)} → ${when(cast.end)}` : when(cast.start)}</span>
          <StoppedLine ms={cast.stopped} axis={axis} />
        </div>
      ),
    };
  }
  if (kind === 'impact') {
    const impact = replay.kiboImpacts[Number(node.dataset.id)];
    const member = impact && replay.memberAt[impact.position];
    if (!impact) return null;
    return {
      ...at,
      content: (
        <div className={styles.tipBody}>
          <strong>{number(impact.damage)}</strong>
          <span>
            {member?.kibo?.name ?? ''}
            {impact.jointStrike ? ` · ${t('action.jointStrike')}` : ''}
          </span>
          {impact.parts.map((part) => (
            <span key={`${part.name}|${part.overlimit}`} className={styles.tipSeries}>
              {part.name}
              {part.count > 1 ? ` ×${part.count}` : ''}
              {part.overlimit ? ` · ${t('replay.overlimit')}` : ''}
              <span className={styles.tipValue}>{number(part.damage)}</span>
            </span>
          ))}
          <span className={styles.tipTime}>{when(impact.time)}</span>
        </div>
      ),
    };
  }
  if (kind === 'cast') {
    const cast = replay.casts[Number(node.dataset.id)];
    const member = replay.memberAt[cast.position];
    return {
      ...at,
      content: (
        <div className={styles.tipBody}>
          <strong>{cast.name}</strong>
          <span>
            {member?.name} · {t(`action.${cast.input}`)}
          </span>
          <span className={styles.tipTime}>{cast.end > cast.start ? `${when(cast.start)} → ${when(cast.end)}` : when(cast.start)}</span>
          <StoppedLine ms={cast.stopped} axis={axis} />
        </div>
      ),
    };
  }
  if (kind === 'effect') {
    const effect = replay.effects.get(Number(node.dataset.id));
    if (!effect) return null;
    return {
      ...at,
      content: (
        <div className={styles.tipBody}>
          <EffectDetails effect={effect} replay={replay} />
          <span className={styles.tipTime}>
            {when(effect.start)} → {effect.end == null ? t('replay.effectOpen') : `${when(effect.end)}${effect.endReason ? ` · ${t(`replay.effectEnd.${effect.endReason}`)}` : ''}`}
          </span>
          <StoppedLine ms={effect.stopped} axis={axis} />
        </div>
      ),
    };
  }
  if (kind === 'mark') {
    const element = node.dataset.element;
    const points = replay.marks[element];
    const point = [...points].reverse().find((p) => p.time <= time) ?? points[0];
    return { ...at, content: <span>{`${elementLabel(element)}${t('replay.marks')} ${point?.count ?? 0} · ${now}`}</span> };
  }
  if (kind === 'damage') {
    const point = [...replay.series].reverse().find((p) => p.time <= time);
    const total = point ? Object.values(point.values).reduce((a, b) => a + b, 0) : 0;
    return {
      ...at,
      content: (
        <div className={styles.tipBody}>
          <strong>{number(total)}</strong>
          {replay.members.map((m) => (
            <span key={m.position} className={styles.tipMember}>
              <span className={styles.tipSeries}>
                <span className={styles.tipKey} style={{ background: `var(--slot-${m.position + 1})` }} />
                {m.name}
                <span className={styles.tipValue}>{number(point?.values[m.position] ?? 0)}</span>
              </span>
              {point?.kibo?.[m.position] > 0 && (
                <span className={`${styles.tipSeries} ${styles.tipSub}`}>
                  {m.kibo?.name ?? t('replay.kiboPart')}
                  <span className={styles.tipValue}>{number(point.kibo[m.position])}</span>
                </span>
              )}
            </span>
          ))}
          <span className={styles.tipTime}>{now}</span>
        </div>
      ),
    };
  }
  if (kind === 'hp') {
    const point = [...replay.targetSeries].reverse().find((p) => p.time <= time) ?? replay.targetSeries[0];
    return { ...at, content: <span>{`${t('replay.targetHp')} ${number(point?.hp ?? 0)} · ${now}`}</span> };
  }
  if (kind === 'toughness') {
    const point = [...replay.targetSeries].reverse().find((p) => p.time <= time) ?? replay.targetSeries[0];
    return { ...at, content: <span>{`${t('replay.targetToughness')} ${number(point?.toughness ?? 0)} · ${now}`}</span> };
  }
  if (kind === 'break') {
    const b = replay.breaks[Number(node.dataset.index)];
    if (!b) return null;
    const span = (from, to) => (to > replay.duration ? `${when(from)} → ${t('replay.effectOpen')}` : `${when(from)} → ${when(to)}`);
    const member = replay.memberAt[b.position];
    return {
      ...at,
      content: (
        <div className={styles.tipBody}>
          <strong>{t('replay.breakSpan')}</strong>
          {member && <span>{member.name}</span>}
          <span className={styles.tipTime}>{span(b.start, b.end)}</span>
          {b.end < replay.duration && (
            <span className={styles.tipTime}>
              {t('replay.riseSpan')} {span(b.end, b.recovered)}
            </span>
          )}
          <StoppedLine ms={stoppedWithin(replay.stops, b.start, Math.min(b.recovered, replay.duration))} axis={axis} />
        </div>
      ),
    };
  }
  return null;
}
