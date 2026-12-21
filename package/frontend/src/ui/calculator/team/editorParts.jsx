// Pieces shared by the loadout editor tabs.
import { useState } from 'react';
import { t } from '../../../i18n/index.js';
import { useIsMobile } from '../../../bridge/ui.js';
import { Icon } from '../../icons/Icon.jsx';
import styles from './editorParts.module.css';

export function Block({ title, aside, children, className = '' }) {
  return (
    <section className={`${styles.block} ${className}`}>
      {(title || aside) && (
        <header className={styles.blockHead}>
          {title && <h3>{title}</h3>}
          {aside && <div className={styles.aside}>{aside}</div>}
        </header>
      )}
      {children}
    </section>
  );
}

/** A row of toggle chips; `value` null means "all". */
export function FilterChips({ options, value, onChange, allLabel, iconOnly = false }) {
  return (
    <div className={styles.chips} role="group">
      {allLabel && (
        <button type="button" className={`${styles.chip} ${value == null ? styles.chipOn : ''}`} onClick={() => onChange(null)}>
          {allLabel}
        </button>
      )}
      {options.map((option) => (
        <button
          key={option.value}
          type="button"
          title={option.title ?? (iconOnly ? option.label : undefined)}
          aria-label={iconOnly ? option.label : undefined}
          aria-pressed={value === option.value}
          className={`${styles.chip} ${iconOnly && option.icon ? styles.iconChip : ''} ${value === option.value ? styles.chipOn : ''}`}
          onClick={() => onChange(value === option.value ? null : option.value)}
        >
          {option.icon}
          {!(iconOnly && option.icon) && option.label}
        </button>
      ))}
    </div>
  );
}

/** Label / value pairs laid out as a compact sheet. */
export function StatGrid({ rows, columns: wanted = 3 }) {
  const columns = useIsMobile() ? Math.min(wanted, 2) : wanted;
  const remainder = rows.length % columns;
  return (
    <dl className={styles.statGrid} style={{ '--columns': columns }}>
      {rows.map((row, i) => (
        <div key={row.key} className={styles.stat} style={remainder && i === rows.length - 1 ? { gridColumn: `span ${columns - remainder + 1}` } : undefined}>
          <dt>{row.label}</dt>
          <dd className={row.missing ? styles.missing : ''}>{row.value}</dd>
        </div>
      ))}
    </dl>
  );
}

/**
 * Which way a value last moved, 'up' or 'down'; null until it first changes, so
 * opening the editor plays nothing.
 */
function useMoved(value) {
  const [seen, setSeen] = useState(value);
  const [moved, setMoved] = useState(null);
  if (value !== seen) {
    setSeen(value);
    setMoved(value > seen ? 'up' : 'down');
  }
  return moved;
}

/** A number another control sets: it rises or settles as that control moves it. */
export function Moving({ value, children, className = '' }) {
  const moved = useMoved(value);
  return (
    <span key={value} className={`${styles.moving} ${moved ? styles[moved] : ''} ${className}`}>
      {children ?? value}
    </span>
  );
}

/** A skill level something else sets (the rank, the source stage): read only, it rises or settles as that moves it. */
export function SkillLevel({ level }) {
  return (
    <span className={styles.level}>
      <span className={styles.levelPrefix}>Lv.</span>
      <Moving value={level} className={styles.levelValue} />
    </span>
  );
}

/** Opens or folds a section's descriptions; pressed while they are open. */
export function DetailsToggle({ open, onChange }) {
  return (
    <button type="button" className={`${styles.details} ${open ? styles.detailsOn : ''}`} aria-pressed={open} onClick={() => onChange(!open)} title={open ? t('skill.hideDetails') : t('skill.showDetails')}>
      <Icon name="notes" size={15} />
      <span>{t('skill.details')}</span>
    </button>
  );
}

export function EmptyNote({ children }) {
  return <p className={styles.empty}>{children}</p>;
}
