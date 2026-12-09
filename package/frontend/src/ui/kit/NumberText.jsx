import { useEffect, useRef, useState } from 'react';
import { useReducedMotion } from '../../bridge/ui.js';

/** A number that eases from its previous value when it changes. */
export function NumberText({ value, format = (v) => v, duration = 420, className }) {
  const reduced = useReducedMotion();
  const [shown, setShown] = useState(value);
  const from = useRef(value);
  const raf = useRef(0);

  useEffect(() => {
    if (reduced || value == null || Number.isNaN(value) || from.current == null) {
      from.current = value;
      setShown(value);
      return undefined;
    }
    const start = performance.now();
    const origin = from.current;
    const step = (now) => {
      const p = Math.min(1, (now - start) / duration);
      const eased = 1 - (1 - p) ** 3;
      const current = origin + (value - origin) * eased;
      setShown(current);
      from.current = current;
      if (p < 1) raf.current = requestAnimationFrame(step);
    };
    cancelAnimationFrame(raf.current);
    raf.current = requestAnimationFrame(step);
    return () => cancelAnimationFrame(raf.current);
  }, [value, duration, reduced]);

  return <span className={className}>{format(shown)}</span>;
}
