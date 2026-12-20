// A kibo's potential (潜能): six dimensions, each graded F to SSS, set on a radar of six
// spokes, with the kibo's own panel beside it, live.
import { useEffect, useRef, useState } from 'react';
import { t } from '../../../i18n/index.js';
import { FRACTION_FIELDS, KIBO_STAT_FIELDS, POTENTIAL_FIELDS, kiboStats, potentialGrades } from '../../../data/catalog.js';
import { statLabel } from '../../../data/labels.js';
import { number, percent } from '../../../data/format.js';
import { kiboPotential } from '../../../data/team.js';
import { useReducedMotion } from '../../../bridge/ui.js';
import { Moving } from './editorParts.jsx';
import styles from './Potential.module.css';

/** A kibo stat as the game shows it: whole numbers, rates as percentages. */
export const kiboStatText = (field, value) => (value == null ? '—' : FRACTION_FIELDS.has(field) ? percent(value, 2) : number(value));

const buzz = () => navigator.vibrate?.(4);

// The radar, in SVG units. The lowest grade sits at INNER of the radius, so the shape
// never folds to a point and every grade keeps a ring of its own.
const W = 320;
const H = 300;
const CX = W / 2;
const CY = H / 2;
const R = 96;
const INNER = 0.28;
const ANGLES = POTENTIAL_FIELDS.map((_, i) => -Math.PI / 2 + (i * Math.PI) / 3);
const point = (axis, r) => [CX + r * Math.cos(ANGLES[axis]), CY + r * Math.sin(ANGLES[axis])];
const polygon = (radii) => radii.map((r, axis) => point(axis, r).map((v) => v.toFixed(2)).join(',')).join(' ');

/** Grades by colour, counted from the top: SSS gold, then two each of maple, berry, sky; the rest plain. */
export function gradeTone(index, count) {
  const fromTop = count - 1 - index;
  if (fromTop <= 0) return 'top';
  if (fromTop <= 2) return 'high';
  if (fromTop <= 4) return 'mid';
  if (fromTop <= 6) return 'low';
  return 'base';
}

/**
 * The radii on screen, springing towards their targets: a grade set by a click or a key
 * settles with a little give, and a dragged spoke follows the pointer closely.
 */
function useSpring(targets, reduced) {
  const [radii, setRadii] = useState(targets);
  const motion = useRef({ radii: targets, velocity: targets.map(() => 0) });
  const latest = useRef(targets);
  latest.current = targets;
  // A new animation only when a target really moves, not on every render.
  const key = targets.map((r) => r.toFixed(2)).join();
  useEffect(() => {
    const targets = latest.current;
    const m = motion.current;
    if (reduced) {
      m.radii = targets;
      m.velocity = targets.map(() => 0);
      setRadii(targets);
      return undefined;
    }
    const stiffness = 620;
    const damping = 2 * Math.sqrt(stiffness) * 0.72;
    let last = performance.now();
    let frame = requestAnimationFrame(function step(now) {
      const dt = Math.min(0.034, (now - last) / 1000);
      last = now;
      let moving = false;
      m.radii = m.radii.map((r, i) => {
        const v = m.velocity[i] + (stiffness * (targets[i] - r) - damping * m.velocity[i]) * dt;
        const next = r + v * dt;
        if (Math.abs(targets[i] - next) < 0.04 && Math.abs(v) < 0.6) {
          m.velocity[i] = 0;
          return targets[i];
        }
        m.velocity[i] = v;
        moving = true;
        return next;
      });
      setRadii(m.radii);
      if (moving) frame = requestAnimationFrame(step);
    });
    return () => cancelAnimationFrame(frame);
  }, [key, reduced]);
  return radii;
}

/**
 * The radar and the panel it sets. `build` is the kibo as configured ({level, sourceLevel,
 * potential}); `onChange(field, grade)` sets one dimension. Without `onChange` the radar
 * only shows the grades.
 */
export function KiboPotential({ kibo, build, catalog, onChange, className = '' }) {
  const grades = potentialGrades(catalog);
  const potential = kiboPotential(build, catalog);
  const stats = kiboStats(kibo, build, catalog.potentialTiers);
  // The spoke being worked on the radar, or the one whose row the pointer is on: both light up together.
  const [onRadar, setOnRadar] = useState(null);
  const [onList, setOnList] = useState(null);
  const active = onList ?? onRadar;
  if (!grades.length) return null;
  return (
    <div className={`${styles.potential} ${className}`} style={{ '--el': `var(--el-${kibo.element})`, '--el-soft': `var(--el-${kibo.element}-soft)`, '--el-ink': `var(--el-${kibo.element}-ink)` }}>
      <Radar grades={grades} potential={potential} onChange={onChange} active={active} onActive={setOnRadar} />
      <dl className={styles.stats} onPointerLeave={() => setOnList(null)}>
        {KIBO_STAT_FIELDS.map((field) => {
          const axis = POTENTIAL_FIELDS.indexOf(field);
          const index = axis >= 0 ? grades.indexOf(potential[field]) : -1;
          return (
            <div key={field} className={`${styles.stat} ${axis >= 0 && axis === active ? styles.statOn : ''} ${axis < 0 ? styles.fixed : ''}`} onPointerEnter={() => setOnList(axis >= 0 ? axis : null)}>
              <dt>{statLabel(field)}</dt>
              {axis >= 0 && <span className={`${styles.grade} ${styles[gradeTone(index, grades.length)]}`}>{potential[field]}</span>}
              <dd>{stats ? <Moving value={stats[field]}>{kiboStatText(field, stats[field])}</Moving> : '—'}</dd>
            </div>
          );
        })}
      </dl>
    </div>
  );
}

function Radar({ grades, potential, onChange, active, onActive }) {
  const reduced = useReducedMotion();
  const box = useRef(null);
  const handles = useRef([]);
  const steps = grades.length - 1;
  const ringRadius = (index) => R * (INNER + (1 - INNER) * (steps > 0 ? index / steps : 1));
  const indices = POTENTIAL_FIELDS.map((field) => Math.max(0, grades.indexOf(potential[field])));
  // While a spoke is dragged its vertex follows the pointer between the rings.
  const [drag, setDrag] = useState(null);
  const [hover, setHover] = useState(null);
  const [focused, setFocused] = useState(null);
  // The spoke being worked: dragged, else under the mouse, else focused for the keys.
  const own = drag?.axis ?? hover?.axis ?? focused;
  useEffect(() => onActive(own), [own, onActive]);
  const radii = useSpring(
    indices.map((index, axis) => (drag?.axis === axis ? drag.radius : ringRadius(index))),
    reduced,
  );
  const editable = Boolean(onChange);

  const set = (axis, index) => {
    const grade = grades[Math.max(0, Math.min(steps, index))];
    if (grade === potential[POTENTIAL_FIELDS[axis]]) return;
    buzz();
    onChange(POTENTIAL_FIELDS[axis], grade);
  };

  // Where a pointer is on the radar: the spoke nearest in direction, how far along it, and
  // the grade whose ring is nearest there.
  const locate = (e, axis = null) => {
    const rect = box.current.getBoundingClientRect();
    const x = ((e.clientX - rect.left) / rect.width) * W - CX;
    const y = ((e.clientY - rect.top) / rect.height) * H - CY;
    const angle = Math.atan2(y, x);
    const off = (a) => Math.abs(Math.atan2(Math.sin(angle - a), Math.cos(angle - a)));
    const spoke = axis ?? ANGLES.reduce((best, a, i) => (off(a) < off(ANGLES[best]) ? i : best), 0);
    const along = Math.hypot(x, y) * Math.cos(off(ANGLES[spoke]));
    const radius = Math.max(ringRadius(0), Math.min(R, along));
    const index = Math.round(((radius / R - INNER) / (1 - INNER)) * steps);
    return { axis: spoke, along, distance: Math.hypot(x, y), radius, index };
  };
  const onChart = (at) => at.distance <= R + 16 && at.distance >= ringRadius(0) * 0.45;

  const begin = (e, axis, at) => {
    e.preventDefault();
    e.currentTarget.setPointerCapture(e.pointerId);
    handles.current[axis]?.focus({ preventScroll: true });
    setHover(null);
    setDrag({ axis, radius: at.radius, pointer: e.pointerId });
    set(axis, at.index);
  };
  const move = (e) => {
    if (drag?.pointer !== e.pointerId) return false;
    const at = locate(e, drag.axis);
    setDrag({ ...drag, radius: at.radius });
    set(drag.axis, at.index);
    return true;
  };
  const end = (e) => {
    if (drag?.pointer !== e.pointerId) return;
    setDrag(null);
  };

  // A vertex is grabbed and dragged along its spoke, by mouse, pen or finger.
  const onHandleDown = (axis) => (e) => {
    if (!editable || e.button !== 0) return;
    e.stopPropagation();
    begin(e, axis, locate(e, axis));
  };
  // Anywhere else on the radar a mouse picks the nearest spoke and drags it from there. A
  // finger only taps there, so the page still scrolls under it.
  const tap = useRef(null);
  const onChartDown = (e) => {
    if (!editable || e.button !== 0) return;
    const at = locate(e);
    if (!onChart(at)) return;
    if (e.pointerType === 'mouse') begin(e, at.axis, at);
    else tap.current = { pointer: e.pointerId, x: e.clientX, y: e.clientY };
  };
  const onChartMove = (e) => {
    if (move(e) || !editable || e.pointerType !== 'mouse') return;
    const at = locate(e);
    const next = onChart(at) ? { axis: at.axis, index: at.index } : null;
    if (next?.axis !== hover?.axis || next?.index !== hover?.index) setHover(next);
  };
  const onChartUp = (e) => {
    end(e);
    const pending = tap.current;
    tap.current = null;
    if (pending?.pointer !== e.pointerId || Math.hypot(e.clientX - pending.x, e.clientY - pending.y) > 8) return;
    const at = locate(e);
    if (onChart(at)) {
      handles.current[at.axis]?.focus({ preventScroll: true });
      set(at.axis, at.index);
    }
  };

  const onKeyDown = (axis) => (e) => {
    const step = { ArrowUp: 1, ArrowRight: 1, PageUp: 2, ArrowDown: -1, ArrowLeft: -1, PageDown: -2 }[e.key];
    let index = null;
    if (step) index = indices[axis] + step;
    else if (e.key === 'Home') index = 0;
    else if (e.key === 'End') index = steps;
    if (index == null) return;
    e.preventDefault();
    set(axis, index);
  };

  // What a click would set, shown while the mouse rests on another grade of a spoke.
  const preview = hover && hover.index !== indices[hover.axis] ? hover : null;
  // The grade rides above the dragged vertex, where a finger does not cover it.
  const bubble = drag
    ? { at: point(drag.axis, radii[drag.axis]), index: indices[drag.axis], soft: false }
    : preview && { at: point(preview.axis, ringRadius(preview.index)), index: preview.index, soft: true };
  const labelRadius = R + 22;

  return (
    <div
      ref={box}
      className={`${styles.radar} ${editable ? styles.editable : ''} ${drag ? styles.dragging : ''}`}
      onPointerDown={onChartDown}
      onPointerMove={onChartMove}
      onPointerUp={onChartUp}
      onPointerCancel={(e) => {
        end(e);
        tap.current = null;
      }}
      onPointerLeave={() => setHover(null)}
    >
      <svg viewBox={`0 0 ${W} ${H}`} className={styles.svg} aria-hidden="true">
        <polygon points={polygon(ANGLES.map(() => R))} className={styles.field} />
        {grades.map((grade, index) => (
          <polygon key={grade} points={polygon(ANGLES.map(() => ringRadius(index)))} className={`${styles.ring} ${index === steps ? styles.ringTop : ''}`} />
        ))}
        {ANGLES.map((_, axis) => {
          const [x, y] = point(axis, R);
          const [x0, y0] = point(axis, ringRadius(0));
          return <line key={axis} x1={x0} y1={y0} x2={x} y2={y} className={`${styles.spoke} ${active === axis ? styles.spokeOn : ''}`} />;
        })}
        {preview && (
          <polygon
            points={polygon(radii.map((r, axis) => (axis === preview.axis ? ringRadius(preview.index) : r)))}
            className={styles.ghost}
          />
        )}
        <polygon points={polygon(radii)} className={styles.shape} />
        {preview && <circle cx={point(preview.axis, ringRadius(preview.index))[0]} cy={point(preview.axis, ringRadius(preview.index))[1]} r={3.5} className={styles.ghostDot} />}
        {POTENTIAL_FIELDS.map((field, axis) => {
          const [x, y] = point(axis, labelRadius);
          const anchor = Math.abs(Math.cos(ANGLES[axis])) < 0.1 ? 'middle' : Math.cos(ANGLES[axis]) > 0 ? 'start' : 'end';
          const top = Math.sin(ANGLES[axis]) < -0.9;
          const bottom = Math.sin(ANGLES[axis]) > 0.9;
          const nameY = top ? y - 18 : bottom ? y + 8 : y - 4;
          const index = indices[axis];
          return (
            <g key={field} className={`${styles.label} ${active === axis ? styles.labelOn : ''}`}>
              <text x={x} y={nameY} textAnchor={anchor} className={styles.labelName}>
                {statLabel(field)}
              </text>
              <text x={x} y={nameY + 17} textAnchor={anchor} className={`${styles.labelGrade} ${styles[gradeTone(index, grades.length)]}`}>
                {grades[index]}
              </text>
            </g>
          );
        })}
      </svg>
      {POTENTIAL_FIELDS.map((field, axis) => {
        const [x, y] = point(axis, radii[axis]);
        const index = indices[axis];
        return (
          <span
            key={field}
            ref={(el) => (handles.current[axis] = el)}
            className={`${styles.handle} ${active === axis ? styles.handleOn : ''} ${drag?.axis === axis ? styles.handleDrag : ''}`}
            style={{ left: `${(x / W) * 100}%`, top: `${(y / H) * 100}%` }}
            role={editable ? 'slider' : undefined}
            tabIndex={editable ? 0 : undefined}
            aria-label={editable ? t('editor.potentialOf', { stat: statLabel(field) }) : undefined}
            aria-valuemin={editable ? 0 : undefined}
            aria-valuemax={editable ? steps : undefined}
            aria-valuenow={editable ? index : undefined}
            aria-valuetext={editable ? grades[index] : undefined}
            onPointerDown={onHandleDown(axis)}
            onKeyDown={editable ? onKeyDown(axis) : undefined}
            onFocus={() => setFocused(axis)}
            onBlur={() => setFocused((f) => (f === axis ? null : f))}
          >
            <span className={styles.dot} />
          </span>
        );
      })}
      {bubble && (
        <span className={`${styles.bubble} ${bubble.soft ? styles.bubbleSoft : ''}`} style={{ left: `${(bubble.at[0] / W) * 100}%`, top: `${(bubble.at[1] / H) * 100}%` }} aria-hidden="true">
          {grades[bubble.index]}
        </span>
      )}
    </div>
  );
}
