import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { motion } from 'motion/react';
import { Icon } from '../../icons/Icon.jsx';
import styles from './EditMenu.module.css';

/**
 * The rotation's edit menu, opened at a point (a right click, or a long press on touch).
 * `items` lists {id, icon, label, keys?, disabled?, danger?, run} and 'rule' separators.
 * Arrow keys move between items; Escape, a press elsewhere or scrolling closes it.
 */
export function EditMenu({ at, items, onClose }) {
  const panel = useRef(null);
  const [pos, setPos] = useState(null);

  useLayoutEffect(() => {
    const box = panel.current?.getBoundingClientRect();
    if (!box) return;
    let left = at.x + 2;
    let top = at.y + 2;
    if (left + box.width > window.innerWidth - 8) left = Math.max(8, at.x - box.width - 2);
    if (top + box.height > window.innerHeight - 8) top = Math.max(8, at.y - box.height - 2);
    setPos({ left, top, originX: left < at.x ? 'right' : 'left', originY: top < at.y ? 'bottom' : 'top' });
  }, [at]);

  useEffect(() => {
    const inside = (e) => panel.current?.contains(e.target);
    const onDown = (e) => !inside(e) && onClose();
    const onScroll = (e) => !inside(e) && onClose();
    const onKey = (e) => {
      const buttons = [...(panel.current?.querySelectorAll('button:not(:disabled)') ?? [])];
      const current = buttons.indexOf(document.activeElement);
      if (e.key === 'Escape') onClose();
      else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
        const step = e.key === 'ArrowDown' ? 1 : -1;
        buttons[(current + step + buttons.length) % buttons.length]?.focus();
      } else if ((e.key === 'Enter' || e.key === ' ') && current >= 0) buttons[current].click();
      else if (e.key !== 'Tab') {
        // Any other key closes the menu and does what it always does.
        onClose();
        return;
      }
      // Keys used here never reach the editor's shortcuts.
      e.preventDefault();
      e.stopPropagation();
    };
    document.addEventListener('pointerdown', onDown, true);
    window.addEventListener('keydown', onKey, true);
    window.addEventListener('scroll', onScroll, true);
    window.addEventListener('resize', onClose);
    window.addEventListener('blur', onClose);
    return () => {
      document.removeEventListener('pointerdown', onDown, true);
      window.removeEventListener('keydown', onKey, true);
      window.removeEventListener('scroll', onScroll, true);
      window.removeEventListener('resize', onClose);
      window.removeEventListener('blur', onClose);
    };
  }, [onClose]);

  return createPortal(
    <motion.div
      ref={panel}
      role="menu"
      className={styles.menu}
      style={pos ? { left: pos.left, top: pos.top, transformOrigin: `${pos.originY} ${pos.originX}` } : { left: -9999, top: -9999 }}
      initial={{ opacity: 0, scale: 0.96 }}
      animate={{ opacity: 1, scale: 1 }}
      transition={{ type: 'spring', stiffness: 640, damping: 38 }}
      onContextMenu={(e) => e.preventDefault()}
    >
      {items.map((item, i) =>
        item === 'rule' ? (
          <span key={`rule-${i}`} className={styles.rule} role="separator" />
        ) : (
          <button
            key={item.id}
            type="button"
            role="menuitem"
            className={`${styles.item} ${item.danger ? styles.danger : ''}`}
            disabled={item.disabled}
            onClick={() => {
              onClose();
              item.run();
            }}
          >
            <Icon name={item.icon} size={16} className={styles.icon} />
            <span className={styles.label}>{item.label}</span>
            {item.keys && <span className={styles.keys}>{item.keys}</span>}
          </button>
        ),
      )}
    </motion.div>,
    document.body,
  );
}
