import { useEffect, useRef } from 'react';
import { createPortal } from 'react-dom';
import { AnimatePresence, motion } from 'motion/react';
import { useIsMobile } from '../../bridge/ui.js';
import { IconButton } from './Button.jsx';
import { t } from '../../i18n/index.js';
import styles from './Dialog.module.css';

// Open dialogs, oldest first. A dialog opened from another (a confirmation over a
// panel) takes the keyboard: only the one on top closes on Escape and holds Tab.
const openDialogs = [];

/**
 * Modal surface. Centred card on wide screens, bottom sheet on phones.
 * `placement="side"` slides in from the right edge on wide screens. `label` names
 * the dialog for assistive technology when `title` is not plain text.
 */
export function Dialog({ open, onClose, title, label, children, footer, width = 520, placement = 'center', closable = true, labelledBy, className = '', bare = false }) {
  const mobile = useIsMobile();
  const panel = useRef(null);
  const sheet = mobile || placement === 'sheet';
  const side = !mobile && (placement === 'side' || placement === 'left');
  const fromLeft = placement === 'left';
  // Read through a ref: callers pass a new onClose on every render, and re-running the
  // effect below would pull the focus out of whatever field inside is being edited.
  const closeRef = useRef(onClose);
  closeRef.current = onClose;

  useEffect(() => {
    if (!open) return undefined;
    const previous = document.activeElement;
    const token = {};
    openDialogs.push(token);
    const onKey = (e) => {
      if (openDialogs.at(-1) !== token) return;
      if (e.key === 'Escape' && closable) closeRef.current?.();
      if (e.key === 'Tab' && panel.current) {
        const focusable = panel.current.querySelectorAll('button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])');
        if (!focusable.length) return;
        const first = focusable[0];
        const last = focusable[focusable.length - 1];
        if (e.shiftKey && document.activeElement === first) {
          last.focus();
          e.preventDefault();
        } else if (!e.shiftKey && document.activeElement === last) {
          first.focus();
          e.preventDefault();
        }
      }
    };
    document.addEventListener('keydown', onKey);
    const overflow = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    requestAnimationFrame(() => panel.current?.focus());
    return () => {
      openDialogs.splice(openDialogs.indexOf(token), 1);
      document.removeEventListener('keydown', onKey);
      document.body.style.overflow = overflow;
      previous?.focus?.();
    };
  }, [open, closable]);

  const motionProps = sheet
    ? { initial: { y: '100%' }, animate: { y: 0 }, exit: { y: '100%' }, transition: { type: 'spring', stiffness: 380, damping: 40 } }
    : side
      ? { initial: { x: fromLeft ? -40 : 40, opacity: 0 }, animate: { x: 0, opacity: 1 }, exit: { x: fromLeft ? -32 : 32, opacity: 0, transition: { duration: 0.16 } }, transition: { type: 'spring', stiffness: 420, damping: 40 } }
      : { initial: { y: 14, opacity: 0, scale: 0.98 }, animate: { y: 0, opacity: 1, scale: 1 }, exit: { y: 8, opacity: 0, scale: 0.98, transition: { duration: 0.14 } }, transition: { type: 'spring', stiffness: 460, damping: 36 } };

  return createPortal(
    <AnimatePresence>
      {open && (
        <div className={`${styles.layer} ${sheet ? styles.sheetLayer : side ? (fromLeft ? styles.leftLayer : styles.sideLayer) : ''}`} data-modal-open="true">
          <motion.div className={styles.backdrop} initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0 }} onClick={closable ? onClose : undefined} />
          <motion.div
            ref={panel}
            role="dialog"
            aria-modal="true"
            aria-labelledby={labelledBy}
            aria-label={labelledBy ? undefined : (label ?? (typeof title === 'string' ? title : undefined))}
            tabIndex={-1}
            className={`${styles.panel} ${sheet ? styles.sheet : side ? styles.side : styles.center} ${className}`}
            style={sheet ? undefined : { width: side ? Math.min(width, 720) : width }}
            {...motionProps}
            drag={sheet && closable ? 'y' : false}
            dragConstraints={{ top: 0, bottom: 0 }}
            dragElastic={{ top: 0, bottom: 0.6 }}
            onDragEnd={(_, info) => {
              if (sheet && (info.offset.y > 120 || info.velocity.y > 600)) onClose?.();
            }}
          >
            {sheet && <div className={styles.grabber} />}
            {(title || closable) && (
              <header className={`${styles.header} ${bare ? styles.bare : ''}`}>
                {title && <div className={styles.title}>{title}</div>}
                {closable && <IconButton icon="close" label={t('common.close')} onClick={onClose} className={styles.close} />}
              </header>
            )}
            <div className={styles.body}>{children}</div>
            {footer && <footer className={styles.footer}>{footer}</footer>}
          </motion.div>
        </div>
      )}
    </AnimatePresence>,
    document.body,
  );
}
