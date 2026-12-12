import { useState } from 'react';
import { Icon } from '../icons/Icon.jsx';
import styles from './Stars.module.css';

/** Star rating from `min` to `max`. Clicking the current star clears it to one less, never below `min`. */
export function Stars({ value, min = 0, max = 6, onChange, label, size = 18 }) {
  const [hover, setHover] = useState(null);
  const shown = hover ?? value;
  return (
    <div className={styles.root} role="radiogroup" aria-label={label} onPointerLeave={() => setHover(null)}>
      {Array.from({ length: max }, (_, i) => {
        const n = i + 1;
        const lit = n <= shown;
        return (
          <button
            key={n}
            type="button"
            role="radio"
            aria-checked={value === n}
            aria-label={`${n}`}
            className={`${styles.star} ${lit ? styles.lit : ''} ${n <= value ? styles.set : ''}`}
            style={{ '--i': i }}
            onPointerEnter={(e) => e.pointerType === 'mouse' && setHover(n)}
            onClick={() => {
              const next = value === n ? n - 1 : n;
              if (next >= min) onChange(next);
            }}
          >
            <Icon name={lit ? 'starFilled' : 'star'} size={size} />
          </button>
        );
      })}
    </div>
  );
}
