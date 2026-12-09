import { Icon } from './Icon.jsx';
import { elementLabel } from '../../data/labels.js';
import styles from './ElementIcon.module.css';

/** An element glyph in its own colour, optionally on a soft tile. */
export function ElementIcon({ element = 'none', size = 16, tile = false, title = true }) {
  const label = title ? elementLabel(element) : undefined;
  if (!tile) {
    return <Icon name={`el-${element}`} size={size} label={label} style={{ color: `var(--el-${element}-ink)` }} />;
  }
  return (
    <span className={styles.tile} style={{ '--tile': `${size + 10}px`, background: `var(--el-${element}-soft)`, color: `var(--el-${element}-ink)` }} title={label}>
      <Icon name={`el-${element}`} size={size} />
    </span>
  );
}

export function RoleIcon({ role, size = 16 }) {
  return <Icon name={`role-${role}`} size={size} label={role} />;
}
