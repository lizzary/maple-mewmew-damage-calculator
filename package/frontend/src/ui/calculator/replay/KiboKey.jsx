import styles from './KiboKey.module.css';

/**
 * The legend key for a kibo's share of its partner's damage: a member's own part in their
 * colour, their kibo's in a lighter shade of it. Stripes stay for time stops.
 */
export function KiboKey({ className = '' }) {
  return (
    <span className={`${styles.key} ${className}`} aria-hidden="true">
      <span className={styles.own} />
      <span className={styles.kibo} />
    </span>
  );
}
