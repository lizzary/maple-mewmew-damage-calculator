import { useEffect, useRef, useState } from 'react';
import { useDevicePixelRatio } from '../../bridge/ui.js';
import { BELL_PIVOT, EYES, LAYERS, SIZE } from './mapleSprite.js';
import styles from './PixelMaple.module.css';

// Pixel hearts and sparkles, on the sprite's own pixel grid.
const HEART = ['.##.##.', '#######', '#######', '.#####.', '..###..', '...#...'];
const SPARK = ['..#..', '..#..', '#####', '..#..', '..#..'];
const DROP = ['..#..', '.###.', '##o##', '#####', '.###.'];

function Pixels({ shape, x, y, color, accent = '#ffffff' }) {
  return shape.flatMap((row, dy) =>
    [...row].map((k, dx) => (k === '.' ? null : <rect key={`${dx},${dy}`} x={x + dx} y={y + dy} width={1} height={1} fill={k === 'o' ? accent : color} />)),
  );
}

const LOOKS = ['open', 'blink', 'happy', 'wink'];

/**
 * Hard pixel edges suit whole multiples of the sprite; any other scale is drawn smooth,
 * which keeps every pixel of the face instead of dropping rows of it.
 */
function useCrisp(size) {
  const ratio = (size * useDevicePixelRatio()) / SIZE;
  return ratio >= 3 || (ratio >= 0.95 && Math.abs(ratio - Math.round(ratio)) < 0.08);
}

/**
 * The project mascot, an original pixel drawing of 枫糖. She blinks now and then,
 * twitches her ears under the pointer, rings her bell and sends hearts when clicked,
 * bobs along while something is computing, winks when it is done and sweats on errors.
 * @param {{size?: number, mood?: 'idle'|'working'|'done'|'error', interactive?: boolean, className?: string}} props
 */
export function PixelMaple({ size = 56, mood = 'idle', interactive = true, className = '' }) {
  const [blink, setBlink] = useState(false);
  const [poke, setPoke] = useState(0);
  const timers = useRef([]);
  const crisp = useCrisp(size);

  // Natural blinking at irregular intervals.
  useEffect(() => {
    let alive = true;
    const schedule = () => {
      const id = setTimeout(() => {
        if (!alive) return;
        setBlink(true);
        timers.current.push(setTimeout(() => alive && setBlink(false), 130));
        schedule();
      }, 2600 + Math.random() * 3800);
      timers.current.push(id);
    };
    schedule();
    return () => {
      alive = false;
      timers.current.forEach(clearTimeout);
      timers.current = [];
    };
  }, []);

  useEffect(() => {
    if (!poke) return undefined;
    const id = setTimeout(() => setPoke(0), 900);
    return () => clearTimeout(id);
  }, [poke]);

  let look = 'open';
  if (mood === 'working' || poke) look = 'happy';
  else if (mood === 'done') look = 'wink';
  else if (blink) look = 'blink';

  const layer = (name, src) => <img className={styles[name]} src={src} alt="" draggable={false} decoding="sync" />;
  return (
    <span
      className={`${styles.root} ${styles[mood] ?? ''} ${poke ? styles.poked : ''} ${interactive ? styles.interactive : ''} ${crisp ? styles.crisp : ''} ${className}`}
      style={{ width: size, height: size, '--bell-x': `${(BELL_PIVOT[0] / SIZE) * 100}%`, '--bell-y': `${(BELL_PIVOT[1] / SIZE) * 100}%` }}
      onClick={interactive ? () => setPoke((n) => n + 1) : undefined}
      aria-hidden="true"
    >
      <span className={styles.body}>
        {layer('earL', LAYERS.earL)}
        {layer('earR', LAYERS.earR)}
        {layer('base', LAYERS.base)}
        {layer('ahoge', LAYERS.ahoge)}
        {/* Every look is in place at once, so a blink never waits for an image. */}
        {LOOKS.map((name) => (
          <img key={name} className={`${styles.eyes} ${name === look ? styles.shown : ''}`} src={EYES[name]} alt="" draggable={false} decoding="sync" />
        ))}
        {layer('bell', LAYERS.bell)}
      </span>
      {(mood === 'error' || mood === 'done' || poke > 0) && (
        <svg className={styles.fx} viewBox={`-12 -12 ${SIZE + 24} ${SIZE + 24}`} shapeRendering="crispEdges">
          {mood === 'error' && (
            <g className={styles.sweat}>
              <Pixels shape={DROP} x={53} y={16} color="#9fc3ea" />
            </g>
          )}
          {mood === 'done' && (
            <g className={styles.sparkles}>
              <Pixels shape={SPARK} x={-7} y={12} color="#f3c463" />
              <Pixels shape={SPARK} x={64} y={4} color="#f3c463" />
            </g>
          )}
          {poke > 0 && (
            <g key={poke} className={styles.hearts}>
              <Pixels shape={HEART} x={-8} y={4} color="#f2a1b5" />
              <Pixels shape={HEART} x={63} y={-2} color="#f2a1b5" />
            </g>
          )}
        </svg>
      )}
    </span>
  );
}
