import { useCallback, useEffect, useId, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { t } from '../../../i18n/index.js';
import { elementLabel } from '../../../data/labels.js';
import { compact, number, seconds as fmtSeconds } from '../../../data/format.js';
import { playback } from '../../../bridge/playback.js';
import { useElementSize, useIsMobile } from '../../../bridge/ui.js';
import { IconButton } from '../../kit/Button.jsx';
import { Switch } from '../../kit/Segmented.jsx';
import { Portrait } from '../../kit/Portrait.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { ElementIcon } from '../../icons/ElementIcon.jsx';
import { EffectDetails, sourceIcon } from './EffectChip.jsx';
import styles from './Timeline.module.css';

const PAD = 14;
const LABEL_W = 148;
const ROW = { ruler: 26, lane: 34, group: 24, track: 20, mark: 20, damage: 100, hp: 36, toughness: 36 };
const TICK_STEPS = [100, 200, 250, 500, 1000, 2000, 5000, 10000, 15000, 30000, 60000];
const MIN_PX_PER_S = 24;
const MAX_PX_PER_S = 600;

function groupLabel(group, replay) {
  if (group === 'enemy') return t('replay.enemyEffects');
  if (group === 'team') return t('replay.teamEffects');
  const position = Number(group.split(':')[1]);
  return t('replay.selfEffects', { name: replay.memberAt[position]?.name ?? '' });
}

/** Rows of the track view with their vertical positions. */
function layoutRows(replay, collapsed) {
  const rows = [];
  let y = 0;
  const push = (row) => {
    rows.push({ ...row, y });
    y += row.height;
  };
  push({ kind: 'ruler', height: ROW.ruler });
  for (const m of replay.members) push({ kind: 'lane', height: ROW.lane, member: m });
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

export function Timeline({ replay }) {
  const [frameRef, size] = useElementSize();
  const labelWidth = useIsMobile() ? 104 : LABEL_W;
  const fadeId = `fade${useId().replace(/:/g, '')}`;
  const scroller = useRef(null);
  const playheadRef = useRef(null);
  const [zoom, setZoom] = useState(null); // px per second; null = fit
  const [follow, setFollow] = useState(true);
  const [collapsed, setCollapsed] = useState(() => new Set());
  const [tip, setTip] = useState(null);

  const available = Math.max(160, size.width - labelWidth - PAD * 2);
  const fit = replay.duration > 0 ? (available / replay.duration) * 1000 : 100;
  const pxPerS = Math.min(MAX_PX_PER_S, Math.max(MIN_PX_PER_S, zoom ?? fit));
  const pxPerMs = pxPerS / 1000;
  const width = Math.max(available + PAD * 2, replay.duration * pxPerMs + PAD * 2);
  const x = useCallback((ms) => PAD + ms * pxPerMs, [pxPerMs]);
  const { rows, height } = useMemo(() => layoutRows(replay, collapsed), [replay, collapsed]);

  // Playhead follows the clock without re-rendering the tracks.
  useLayoutEffect(() => {
    const update = () => {
      const { time, playing } = playback.get();
      const px = x(time);
      if (playheadRef.current) playheadRef.current.style.transform = `translateX(${px}px)`;
      const el = scroller.current;
      if (follow && playing && el) {
        const left = el.scrollLeft;
        const view = el.clientWidth;
        if (px > left + view * 0.85 || px < left) el.scrollLeft = Math.max(0, px - view * 0.15);
      }
    };
    update();
    return playback.subscribe(update);
  }, [x, follow]);

  // Scrubbing on the track surface.
  const timeAt = (clientX) => {
    const rect = scroller.current.getBoundingClientRect();
    return (clientX - rect.left + scroller.current.scrollLeft - PAD) / pxPerMs;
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
    if (e.pointerType === 'mouse') setTip(describe(e, replay, timeAt(e.clientX)));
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

  const step = tickStep(pxPerMs);
  const ticks = [];
  for (let ms = 0; ms <= replay.duration + 0.5; ms += step) ticks.push(ms);

  return (
    <div className={styles.timeline}>
      <div className={styles.toolbar}>
        <span className={styles.title}>{t('replay.timeline')}</span>
        <div className={styles.tools}>
          <Switch checked={follow} onChange={setFollow} label={t('replay.follow')} />
          <IconButton icon="zoomOut" size="sm" label={t('replay.zoomOut')} onClick={() => setZoom(Math.max(MIN_PX_PER_S, pxPerS / 1.5))} />
          <IconButton icon="zoomIn" size="sm" label={t('replay.zoomIn')} onClick={() => setZoom(Math.min(MAX_PX_PER_S, pxPerS * 1.5))} />
          <IconButton icon="fit" size="sm" label={t('replay.fit')} onClick={() => setZoom(null)} active={zoom == null} />
        </div>
      </div>
      <div className={styles.frame} ref={frameRef}>
        <div className={styles.labels} style={{ height }}>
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
              </defs>
              {rows.map((row, i) => (row.kind === 'group' ? <rect key={`g${i}`} x={0} y={row.y} width={width} height={row.height} className={styles.groupBand} /> : null))}
              {ticks.map((ms) => (
                <line key={ms} x1={x(ms)} x2={x(ms)} y1={ROW.ruler} y2={height} className={styles.grid} />
              ))}
              {rows.map((row, i) => (
                <Row key={i} row={row} replay={replay} x={x} width={width} ticks={ticks} pxPerMs={pxPerMs} fadeId={fadeId} />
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
    case 'lane':
      return (
        <div className={styles.label} style={{ ...style, '--slot': `var(--slot-${row.member.position + 1})` }}>
          <Portrait src={row.member.portrait} name={row.member.name} element={row.member.element} size={22} shape="round" ring={`var(--slot-${row.member.position + 1})`} />
          <span className={styles.labelText}>{row.member.name}</span>
        </div>
      );
    case 'group':
      return (
        <button type="button" className={`${styles.label} ${styles.groupLabel}`} style={style} onClick={() => onToggle(row.group)} aria-expanded={!row.collapsed}>
          <Icon name={row.collapsed ? 'chevronRight' : 'chevronDown'} size={13} />
          <span className={styles.labelText}>{row.group === 'marks' ? t('replay.marks') : groupLabel(row.group, replay)}</span>
          <span className={styles.groupCount}>{row.count}</span>
        </button>
      );
    case 'track':
      return (
        <div className={`${styles.label} ${styles.trackLabel}`} style={style} title={row.track.name}>
          <Icon name={sourceIcon(row.track.source)} size={12} />
          <span className={styles.labelText}>{row.track.name}</span>
        </div>
      );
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

function Row({ row, replay, x, width, ticks, pxPerMs, fadeId }) {
  switch (row.kind) {
    case 'ruler':
      return (
        <g>
          <rect x={0} y={0} width={width} height={ROW.ruler} className={styles.ruler} />
          {ticks.map((ms) => (
            <g key={ms}>
              <line x1={x(ms)} x2={x(ms)} y1={ROW.ruler - 7} y2={ROW.ruler} className={styles.tick} />
              <text x={x(ms) + 4} y={ROW.ruler - 9} className={styles.tickText}>
                {ms >= 1000 || ms === 0 ? `${ms / 1000}s` : `${ms / 1000}`}
              </text>
            </g>
          ))}
        </g>
      );
    case 'lane':
      return <Lane row={row} replay={replay} x={x} width={width} pxPerMs={pxPerMs} />;
    case 'track':
      return <Track row={row} replay={replay} x={x} fadeId={fadeId} />;
    case 'mark':
      return <MarkRow row={row} replay={replay} x={x} />;
    case 'damage':
      return <DamageChart row={row} replay={replay} x={x} />;
    case 'hp':
      return <HpRow row={row} replay={replay} x={x} />;
    case 'toughness':
      return <ToughnessRow row={row} replay={replay} x={x} fadeId={fadeId} />;
    default:
      return null;
  }
}

function Lane({ row, replay, x, width, pxPerMs }) {
  const position = row.member.position;
  const casts = replay.casts.filter((c) => c.position === position);
  const family = replay.members.find((m) => m.position === position)?.family;
  const mid = row.y + row.height / 2;
  const slot = `var(--slot-${position + 1})`;
  return (
    <g style={{ '--slot': slot, '--slot-soft': `var(--slot-${position + 1}-soft)` }}>
      <line x1={PAD} x2={width - PAD} y1={mid} y2={mid} className={styles.laneLine} />
      {casts.map((c) => {
        if (c.end > c.start) {
          const w = Math.max(3, (c.end - c.start) * pxPerMs - 2);
          const label = shortName(c.name, family);
          const fits = w > label.length * 11 + 12;
          return (
            <g key={c.id} data-kind="cast" data-id={c.id}>
              <rect x={x(c.start) + 1} y={row.y + 6} width={w} height={row.height - 12} rx={4} className={`${styles.castBlock} ${c.action === 'q' ? styles.castQ : c.action === 'e' ? styles.castE : ''}`} />
              {fits && (
                <text x={x(c.start) + 7} y={mid + 4} className={styles.castText}>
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

function Track({ row, replay, x, fadeId }) {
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
            {s.open && <rect x={Math.max(x1, x(s.end) - 22)} y={y} width={Math.min(22, w)} height={h} fill={`url(#${fadeId})`} />}
            {i > 0 && track.segments[i - 1].end === s.start && <line x1={x1} x2={x1} y1={y - 1} y2={y + h + 1} className={styles.refresh} />}
          </g>
        );
      })}
    </g>
  );
}

function MarkRow({ row, replay, x }) {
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
    </g>
  );
}

function DamageChart({ row, replay, x }) {
  const top = row.y + 22;
  const bottom = row.y + row.height - 8;
  const max = Math.max(1, replay.total);
  const y = (v) => bottom - (v / max) * (bottom - top);
  const order = replay.members.map((m) => m.position);
  const points = [{ time: 0, values: Object.fromEntries(order.map((p) => [p, 0])) }, ...replay.series];
  const paths = order.map((position, index) => {
    const below = (p) => order.slice(0, index).reduce((sum, q) => sum + (p.values[q] ?? 0), 0);
    const above = (p) => below(p) + (p.values[position] ?? 0);
    let upper = '';
    points.forEach((p, i) => {
      const next = points[i + 1]?.time ?? replay.duration;
      upper += `${i === 0 ? 'M' : 'L'} ${x(p.time)} ${y(above(p))} L ${x(next)} ${y(above(p))} `;
    });
    let lower = '';
    [...points].reverse().forEach((p, i, list) => {
      const next = list[i - 1]?.time ?? replay.duration;
      lower += `L ${x(next)} ${y(below(p))} L ${x(p.time)} ${y(below(p))} `;
    });
    return { position, area: `${upper}${lower}Z`, line: upper };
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
          <path d={p.area} className={styles.damageArea} />
          <path d={p.line} className={styles.damageLine} />
        </g>
      ))}
    </g>
  );
}

function HpRow({ row, replay, x }) {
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
  return (
    <g data-kind="hp">
      <rect x={PAD} y={row.y} width={Math.max(0, x(replay.duration) - PAD)} height={row.height} className={styles.hit} />
      <line x1={PAD} x2={x(replay.duration)} y1={bottom} y2={bottom} className={styles.axis} />
      <path d={`${d} L ${x(replay.duration)} ${bottom} L ${x(0)} ${bottom} Z`} className={styles.hpArea} />
      <path d={d} className={styles.hpLine} />
    </g>
  );
}

/**
 * The dummy's toughness over time, with each break and the stand-up after it behind the
 * line. A stage the rotation does not finish fades out at the end, like an open effect.
 */
function ToughnessRow({ row, replay, x, fadeId }) {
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
      <path d={`${d} L ${x(end)} ${bottom} L ${x(0)} ${bottom} Z`} className={styles.toughArea} />
      <path d={d} className={styles.toughLine} />
    </g>
  );
}

/** Tooltip content for whatever is under the pointer. */
function describe(e, replay, time) {
  const node = e.target.closest?.('[data-kind]');
  if (!node) return null;
  const kind = node.dataset.kind;
  const at = { x: e.clientX, y: e.clientY };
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
          <span className={styles.tipTime}>{cast.end > cast.start ? `${fmtSeconds(cast.start, 2)} → ${fmtSeconds(cast.end, 2)}` : fmtSeconds(cast.start, 2)}</span>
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
            {fmtSeconds(effect.start, 2)} → {effect.end == null ? t('replay.effectOpen') : `${fmtSeconds(effect.end, 2)}${effect.endReason ? ` · ${t(`replay.effectEnd.${effect.endReason}`)}` : ''}`}
          </span>
        </div>
      ),
    };
  }
  if (kind === 'mark') {
    const element = node.dataset.element;
    const points = replay.marks[element];
    const point = [...points].reverse().find((p) => p.time <= time) ?? points[0];
    return { ...at, content: <span>{`${elementLabel(element)}${t('replay.marks')} ${point?.count ?? 0} · ${fmtSeconds(Math.max(0, time), 2)}`}</span> };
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
            <span key={m.position} className={styles.tipSeries}>
              <span className={styles.tipKey} style={{ background: `var(--slot-${m.position + 1})` }} />
              {m.name}
              <span className={styles.tipValue}>{number(point?.values[m.position] ?? 0)}</span>
            </span>
          ))}
          <span className={styles.tipTime}>{fmtSeconds(Math.max(0, time), 2)}</span>
        </div>
      ),
    };
  }
  if (kind === 'hp') {
    const point = [...replay.targetSeries].reverse().find((p) => p.time <= time) ?? replay.targetSeries[0];
    return { ...at, content: <span>{`${t('replay.targetHp')} ${number(point?.hp ?? 0)} · ${fmtSeconds(Math.max(0, time), 2)}`}</span> };
  }
  if (kind === 'toughness') {
    const point = [...replay.targetSeries].reverse().find((p) => p.time <= time) ?? replay.targetSeries[0];
    return { ...at, content: <span>{`${t('replay.targetToughness')} ${number(point?.toughness ?? 0)} · ${fmtSeconds(Math.max(0, time), 2)}`}</span> };
  }
  if (kind === 'break') {
    const b = replay.breaks[Number(node.dataset.index)];
    if (!b) return null;
    const span = (from, to) => (to > replay.duration ? `${fmtSeconds(from, 2)} → ${t('replay.effectOpen')}` : `${fmtSeconds(from, 2)} → ${fmtSeconds(to, 2)}`);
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
        </div>
      ),
    };
  }
  return null;
}
