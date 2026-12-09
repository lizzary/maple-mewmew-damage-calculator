import { useSyncExternalStore } from 'react';
import { createPortal } from 'react-dom';
import { AnimatePresence, motion } from 'motion/react';
import { createStore } from '../../data/store.js';
import { Icon } from '../icons/Icon.jsx';
import styles from './Toast.module.css';

const toasts = createStore([]);
let seq = 0;

const dismiss = (id) => toasts.set((list) => list.filter((t) => t.id !== id));

/**
 * Show a short message. tone: 'info' | 'good' | 'warn' | 'bad'. `action` ({label, onClick})
 * adds a button, such as an undo; a toast with one stays a little longer.
 */
export function toast(message, { tone = 'info', duration, action } = {}) {
  const id = ++seq;
  toasts.set((list) => [...list.slice(-2), { id, message, tone, action }]);
  setTimeout(() => dismiss(id), duration ?? (action ? 5200 : 2600));
}

const ICON = { info: 'info', good: 'check', warn: 'warning', bad: 'warning' };

export function Toaster() {
  const list = useSyncExternalStore(toasts.subscribe, toasts.get);
  return createPortal(
    <div className={styles.stack} aria-live="polite">
      <AnimatePresence initial={false}>
        {list.map((item) => (
          <motion.div
            key={item.id}
            layout
            className={`${styles.toast} ${styles[item.tone]}`}
            initial={{ opacity: 0, y: 16, scale: 0.96 }}
            animate={{ opacity: 1, y: 0, scale: 1 }}
            exit={{ opacity: 0, y: 8, scale: 0.98, transition: { duration: 0.15 } }}
            transition={{ type: 'spring', stiffness: 480, damping: 34 }}
          >
            <Icon name={ICON[item.tone]} size={16} />
            <span>{item.message}</span>
            {item.action && (
              <button
                type="button"
                className={styles.action}
                onClick={() => {
                  dismiss(item.id);
                  item.action.onClick();
                }}
              >
                {item.action.label}
              </button>
            )}
          </motion.div>
        ))}
      </AnimatePresence>
    </div>,
    document.body,
  );
}
