import { forwardRef, memo, useImperativeHandle, useRef, useState } from 'react';
import { BODY, EYES, HEIGHT, PALETTE, WIDTH } from './dummySprite.js';
import styles from './PixelDummy.module.css';

const Body = memo(function Body() {
  return BODY.map(([x, y, w, key], i) => <rect key={i} x={x} y={y} width={w} height={1} fill={PALETTE[key]} />);
});

const SHAKE = [{ transform: 'translateX(1px)' }, { transform: 'translateX(-1px)' }, { transform: 'translateX(0.5px)' }, { transform: 'none' }];
const KNOCK = [
  { transform: 'translateX(2px) rotate(3deg)' },
  { transform: 'translateX(-1.5px) rotate(-2deg)' },
  { transform: 'translateX(1px) rotate(1deg)' },
  { transform: 'translateX(-0.5px)' },
  { transform: 'none' },
];

/**
 * The training dummy. Call `ref.current.hit(heavy)` to play a hit reaction;
 * the sprite itself never re-renders for it.
 */
export const PixelDummy = forwardRef(function PixelDummy({ width = 112, broken = false, className = '' }, ref) {
  const group = useRef(null);
  const [hurt, setHurt] = useState(false);
  const timer = useRef(0);
  useImperativeHandle(ref, () => ({
    hit(heavy = false) {
      group.current?.animate(heavy ? KNOCK : SHAKE, { duration: heavy ? 340 : 180, easing: heavy ? 'steps(5)' : 'steps(3)' });
      setHurt(true);
      clearTimeout(timer.current);
      timer.current = setTimeout(() => setHurt(false), heavy ? 260 : 160);
    },
  }));
  // Broken, the dummy keeps the squint of a hit until it stands up again.
  const eyes = hurt || broken ? EYES.hit : EYES.open;
  return (
    <svg
      className={`${styles.root} ${broken ? styles.broken : ''} ${className}`}
      width={width}
      height={(width * HEIGHT) / WIDTH}
      viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
      shapeRendering="crispEdges"
      aria-hidden="true"
    >
      <g ref={group} className={styles.sprite}>
        <Body />
        {eyes.map(([x, y, w, key], i) => (
          <rect key={`e${i}`} x={x} y={y} width={w} height={1} fill={PALETTE[key]} />
        ))}
      </g>
    </svg>
  );
});
