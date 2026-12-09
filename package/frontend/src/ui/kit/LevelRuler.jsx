import { useCallback, useRef } from 'react';
import styles from './LevelRuler.module.css';

const buzz = () => navigator.vibrate?.(4);

/**
 * A ruler for picking a level. Either `values` (discrete tiers, evenly spaced)
 * or `min`/`max` (a linear scale with `marks` drawn as reference ticks). On a linear
 * scale `stops` limits the choice to those values; otherwise every integer counts.
 */
export function LevelRuler({ values, min, max, marks = [], stops, value, onChange, label, format = (v) => v, accent = 'var(--maple-500)' }) {
  const track = useRef(null);
  const discrete = Array.isArray(values);
  const lo = discrete ? 0 : min;
  const hi = discrete ? values.length - 1 : max;
  const index = discrete ? Math.max(0, values.indexOf(value)) : value;
  const fraction = hi === lo ? 0 : (index - lo) / (hi - lo);
  const last = useRef(value);

  const commit = useCallback(
    (next) => {
      if (next === last.current) return;
      last.current = next;
      buzz();
      onChange(next);
    },
    [onChange],
  );

  const snapped = !discrete && Array.isArray(stops) && stops.length > 0;
  const nearestStop = (v) => stops.reduce((best, stop) => (Math.abs(stop - v) < Math.abs(best - v) ? stop : best));
  // Index of the current value among the stops, for keyboard steps.
  const stopIndex = snapped ? stops.indexOf(nearestStop(value)) : -1;

  const fromPointer = (clientX) => {
    const rect = track.current.getBoundingClientRect();
    const f = Math.min(1, Math.max(0, (clientX - rect.left) / rect.width));
    if (snapped) return nearestStop(lo + f * (hi - lo));
    const i = Math.round(lo + f * (hi - lo));
    return discrete ? values[i] : i;
  };

  const onPointerDown = (e) => {
    if (e.button !== 0) return;
    e.currentTarget.setPointerCapture(e.pointerId);
    last.current = value;
    commit(fromPointer(e.clientX));
  };
  const onPointerMove = (e) => {
    if (!e.currentTarget.hasPointerCapture(e.pointerId)) return;
    commit(fromPointer(e.clientX));
  };
  const onKeyDown = (e) => {
    const step = { ArrowRight: 1, ArrowUp: 1, ArrowLeft: -1, ArrowDown: -1, PageUp: 10, PageDown: -10 }[e.key];
    if (e.key === 'Home' || e.key === 'End') {
      e.preventDefault();
      const home = e.key === 'Home';
      commit(discrete ? values[home ? 0 : values.length - 1] : snapped ? stops[home ? 0 : stops.length - 1] : home ? min : max);
      return;
    }
    if (!step) return;
    e.preventDefault();
    if (snapped) {
      // Arrows move one stop, Page keys two.
      const i = Math.min(stops.length - 1, Math.max(0, stopIndex + Math.sign(step) * (Math.abs(step) > 1 ? 2 : 1)));
      commit(stops[i]);
      return;
    }
    const i = Math.min(hi, Math.max(lo, index + step));
    commit(discrete ? values[i] : i);
  };

  const ticks = discrete ? values.map((v, i) => ({ value: v, at: i / Math.max(1, values.length - 1) })) : marks.map((v) => ({ value: v, at: (v - min) / (max - min) }));

  return (
    <div className={styles.root} style={{ '--accent': accent }}>
      <div
        ref={track}
        className={styles.track}
        role="slider"
        tabIndex={0}
        aria-label={label}
        aria-valuemin={discrete ? values[0] : snapped ? stops[0] : min}
        aria-valuemax={discrete ? values.at(-1) : snapped ? stops.at(-1) : max}
        aria-valuenow={value}
        aria-valuetext={String(format(value))}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onKeyDown={onKeyDown}
      >
        <div className={styles.rail}>
          <div className={styles.fill} style={{ width: `${fraction * 100}%` }} />
        </div>
        {ticks.map((tick) => (
          <span key={tick.value} className={`${styles.tick} ${tick.value <= value ? styles.passed : ''}`} style={{ left: `${tick.at * 100}%` }} />
        ))}
        <div className={styles.thumb} style={{ left: `${fraction * 100}%` }}>
          <span className={styles.bubble}>{format(value)}</span>
        </div>
      </div>
      <div className={styles.labels} aria-hidden="true">
        {ticks.map((tick) => (
          <button
            type="button"
            tabIndex={-1}
            key={tick.value}
            className={`${styles.label} ${tick.value === value ? styles.current : ''}`}
            style={{ left: `${tick.at * 100}%` }}
            onClick={() => commit(snapped ? nearestStop(tick.value) : tick.value)}
          >
            {tick.value}
          </button>
        ))}
      </div>
    </div>
  );
}
