import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { AnimatePresence, motion } from 'motion/react';
import styles from './Popover.module.css';

/**
 * Click-to-open panel anchored to a trigger. `trigger` is a render function
 * receiving {open, toggle, ref}; `children` may be a function receiving close().
 */
export function Popover({ trigger, children, align = 'end', side = 'bottom', width, className = '' }) {
  const [open, setOpen] = useState(false);
  const [pos, setPos] = useState(null);
  const anchor = useRef(null);
  const panel = useRef(null);

  useLayoutEffect(() => {
    if (!open || !anchor.current || !panel.current) return;
    const a = anchor.current.getBoundingClientRect();
    const p = panel.current.getBoundingClientRect();
    let top = side === 'top' ? a.top - p.height - 8 : a.bottom + 8;
    if (top + p.height > window.innerHeight - 8) top = Math.max(8, a.top - p.height - 8);
    let left = align === 'start' ? a.left : align === 'center' ? a.left + a.width / 2 - p.width / 2 : a.right - p.width;
    left = Math.max(8, Math.min(window.innerWidth - p.width - 8, left));
    setPos({ top, left });
  }, [open, align, side]);

  useEffect(() => {
    if (!open) return undefined;
    const onDown = (e) => {
      if (panel.current?.contains(e.target) || anchor.current?.contains(e.target)) return;
      setOpen(false);
    };
    const onKey = (e) => e.key === 'Escape' && setOpen(false);
    document.addEventListener('pointerdown', onDown);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('pointerdown', onDown);
      document.removeEventListener('keydown', onKey);
    };
  }, [open]);

  const close = () => setOpen(false);
  return (
    <>
      {trigger({ open, toggle: () => setOpen((o) => !o), ref: anchor })}
      {createPortal(
        <AnimatePresence>
          {open && (
            <motion.div
              ref={panel}
              className={`${styles.panel} ${className}`}
              style={{ top: pos?.top ?? -9999, left: pos?.left ?? -9999, width }}
              initial={{ opacity: 0, y: side === 'top' ? 6 : -6, scale: 0.98 }}
              animate={{ opacity: 1, y: 0, scale: 1 }}
              exit={{ opacity: 0, y: side === 'top' ? 4 : -4, scale: 0.98, transition: { duration: 0.12 } }}
              transition={{ type: 'spring', stiffness: 520, damping: 36 }}
            >
              {typeof children === 'function' ? children(close) : children}
            </motion.div>
          )}
        </AnimatePresence>,
        document.body,
      )}
    </>
  );
}

export function MenuItem({ icon, title, hint, onClick, href, end, disabled = false }) {
  const content = (
    <>
      {icon && <span className={styles.itemIcon}>{icon}</span>}
      <span className={styles.itemText}>
        <span className={styles.itemTitle}>{title}</span>
        {hint && <span className={styles.itemHint}>{hint}</span>}
      </span>
      {end}
    </>
  );
  if (href) {
    return (
      <a className={styles.item} href={href} target="_blank" rel="noreferrer noopener" onClick={onClick}>
        {content}
      </a>
    );
  }
  return (
    <button type="button" className={styles.item} onClick={onClick} disabled={disabled}>
      {content}
    </button>
  );
}

/** A hairline between groups of menu items. */
export function MenuRule() {
  return <span className={styles.rule} role="separator" />;
}
