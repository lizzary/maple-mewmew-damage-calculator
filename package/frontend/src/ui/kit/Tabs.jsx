import { useId } from 'react';
import { motion } from 'motion/react';
import styles from './Tabs.module.css';

/** Underlined tabs: [{value, label, icon?, badge?}] */
export function Tabs({ tabs, value, onChange, size = 'md', className = '' }) {
  const id = useId();
  return (
    <div role="tablist" className={`${styles.root} ${styles[size]} ${className}`}>
      {tabs.map((tab) => {
        const selected = tab.value === value;
        return (
          <button key={tab.value} type="button" role="tab" aria-selected={selected} className={`${styles.tab} ${selected ? styles.selected : ''}`} onClick={() => onChange(tab.value)}>
            {tab.icon}
            <span>{tab.label}</span>
            {tab.badge != null && <span className={styles.badge}>{tab.badge}</span>}
            {selected && <motion.span layoutId={`tabs-${id}`} className={styles.indicator} transition={{ type: 'spring', stiffness: 500, damping: 40 }} />}
          </button>
        );
      })}
    </div>
  );
}
