// Small presentational pieces shared across the interface.
import { Icon } from '../icons/Icon.jsx';
import styles from './Bits.module.css';

export function Keycap({ children, className = '' }) {
  return <kbd className={`${styles.keycap} ${className}`}>{children}</kbd>;
}

export function Chip({ tone = 'neutral', icon, children, className = '', title }) {
  return (
    <span className={`${styles.chip} ${styles[tone]} ${className}`} title={title}>
      {icon && <Icon name={icon} size={13} />}
      {children}
    </span>
  );
}

/** A thin progress bar. `value` is 0..1. */
export function Meter({ value, color = 'var(--maple-500)', track = 'var(--paper-3)', height = 6, className = '' }) {
  return (
    <span className={`${styles.meter} ${className}`} style={{ height, background: track }}>
      <span className={styles.meterFill} style={{ width: `${Math.max(0, Math.min(1, value)) * 100}%`, background: color }} />
    </span>
  );
}

export function SearchField({ value, onChange, placeholder, className = '' }) {
  return (
    <label className={`${styles.search} ${className}`}>
      <Icon name="search" size={16} />
      <input value={value} onChange={(e) => onChange(e.target.value)} placeholder={placeholder} type="search" enterKeyHint="search" />
      {value && (
        <button type="button" aria-label="clear" onClick={() => onChange('')}>
          <Icon name="close" size={14} />
        </button>
      )}
    </label>
  );
}

export function Spinner({ size = 16 }) {
  return (
    <span className={styles.spinner} style={{ width: size, height: size }} aria-hidden="true">
      <span />
      <span />
      <span />
    </span>
  );
}

export function SectionTitle({ children, aside, className = '' }) {
  return (
    <div className={`${styles.sectionTitle} ${className}`}>
      <h2>{children}</h2>
      {aside && <div className={styles.aside}>{aside}</div>}
    </div>
  );
}
