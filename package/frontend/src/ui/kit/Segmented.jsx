import { useId } from 'react';
import { motion } from 'motion/react';
import styles from './Segmented.module.css';

/**
 * A row of mutually exclusive options with a sliding thumb.
 * options: [{value, label, title?, icon?}]
 */
export function Segmented({ options, value, onChange, size = 'md', ariaLabel, stretch = false, className = '' }) {
  const id = useId();
  return (
    <div role="radiogroup" aria-label={ariaLabel} className={`${styles.root} ${styles[size]} ${stretch ? styles.stretch : ''} ${className}`}>
      {options.map((option) => {
        const selected = option.value === value;
        return (
          <button
            key={String(option.value)}
            type="button"
            role="radio"
            aria-checked={selected}
            title={option.title}
            className={`${styles.option} ${selected ? styles.selected : ''}`}
            onClick={() => !selected && onChange(option.value)}
            disabled={option.disabled}
          >
            {selected && <motion.span layoutId={`seg-${id}`} className={styles.thumb} transition={{ type: 'spring', stiffness: 520, damping: 38 }} />}
            <span className={styles.label}>
              {option.icon}
              {option.label}
            </span>
          </button>
        );
      })}
    </div>
  );
}

// The knob travels the track width (34) minus padding (2 × 2) and its own width (16).
const KNOB_TRAVEL = 14;

export function Switch({ checked, onChange, label, size = 'md' }) {
  return (
    <label className={`${styles.switchRow} ${styles[`sw${size}`]}`}>
      <button type="button" role="switch" aria-checked={checked} className={`${styles.switch} ${checked ? styles.on : ''}`} onClick={() => onChange(!checked)}>
        {/* Animate only on toggle. A layout animation would also replay whenever the page
            shifted under a re-render, which made the knob jump during playback. */}
        <motion.span className={styles.knob} initial={false} animate={{ x: checked ? KNOB_TRAVEL : 0 }} transition={{ type: 'spring', stiffness: 600, damping: 34 }} />
      </button>
      {label && <span className={styles.switchLabel}>{label}</span>}
    </label>
  );
}
