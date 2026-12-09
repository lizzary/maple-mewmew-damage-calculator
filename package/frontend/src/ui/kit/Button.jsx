import { Icon } from '../icons/Icon.jsx';
import styles from './Button.module.css';

/**
 * @param {{variant?: 'primary'|'secondary'|'ghost'|'soft'|'danger', size?: 'sm'|'md'|'lg', icon?: string, iconEnd?: string, busy?: boolean}} props
 */
export function Button({ variant = 'secondary', size = 'md', icon, iconEnd, busy = false, className = '', children, ...rest }) {
  return (
    <button type="button" className={`${styles.button} ${styles[variant]} ${styles[size]} ${busy ? styles.busy : ''} ${className}`} {...rest}>
      {icon && <Icon name={icon} size={size === 'sm' ? 15 : 17} className={styles.icon} />}
      {children && <span className={styles.label}>{children}</span>}
      {iconEnd && <Icon name={iconEnd} size={size === 'sm' ? 14 : 16} className={styles.icon} />}
    </button>
  );
}

/** A square icon-only button. `label` is required for accessibility and the tooltip. */
export function IconButton({ icon, label, size = 'md', variant = 'ghost', active = false, className = '', iconSize, ...rest }) {
  return (
    <button
      type="button"
      aria-label={label}
      title={label}
      aria-pressed={active || undefined}
      className={`${styles.iconButton} ${styles[variant]} ${styles[`i${size}`]} ${active ? styles.active : ''} ${className}`}
      {...rest}
    >
      <Icon name={icon} size={iconSize ?? (size === 'sm' ? 16 : size === 'lg' ? 20 : 18)} />
    </button>
  );
}
