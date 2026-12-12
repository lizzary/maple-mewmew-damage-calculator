// Team files: picking one from the team menu, or dropping one anywhere on the page.
import { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { AnimatePresence, motion } from 'motion/react';
import { t } from '../../i18n/index.js';
import { importTeamFile } from '../../bridge/session.js';
import { navigate, useRoute } from '../../bridge/router.js';
import { toast } from '../kit/Toast.jsx';
import { PixelMaple } from '../mascot/PixelMaple.jsx';
import styles from './TeamTransfer.module.css';

/** Import a team file and say how it went; true when the editor took it. */
export async function importTeam(file) {
  const { undo, failure } = await importTeamFile(file);
  if (failure) {
    // A team that no longer loads is reported by the app, like every saved team.
    if (failure === 'unreadable') toast(t('team.importFailed'), { tone: 'bad', duration: 4200 });
    return false;
  }
  toast(t('team.imported'), { tone: 'good', action: { label: t('common.undo'), onClick: undo } });
  return true;
}

/** A hidden picker for team files: [open, element]. */
export function useTeamFilePicker() {
  const input = useRef(null);
  const element = (
    <input
      ref={input}
      type="file"
      accept=".json,application/json"
      hidden
      onChange={(e) => {
        const file = e.target.files?.[0];
        // Clear it, so picking the same file again imports it again.
        e.target.value = '';
        if (file) importTeam(file);
      }}
    />
  );
  return [() => input.current?.click(), element];
}

const carriesFiles = (event) => Array.from(event.dataTransfer?.types ?? []).includes('Files');

/** While a file is dragged over the page, the page offers to import it; dropping it anywhere does. */
export function TeamDrop() {
  const [over, setOver] = useState(false);
  const { page } = useRoute();
  const pageRef = useRef(page);
  pageRef.current = page;

  useEffect(() => {
    // Entering a child fires before leaving its parent, so the drag is outside once the count is back to 0.
    let depth = 0;
    let watchdog = 0;
    const hide = () => {
      depth = 0;
      clearTimeout(watchdog);
      setOver(false);
    };
    const onEnter = (e) => {
      if (!carriesFiles(e)) return;
      e.preventDefault();
      depth += 1;
      setOver(true);
    };
    const onOver = (e) => {
      if (!carriesFiles(e)) return;
      e.preventDefault();
      e.dataTransfer.dropEffect = 'copy';
      setOver(true);
      // Browsers repeat this every few hundred milliseconds while the drag stays on the page;
      // when it stops, the drag has gone even if no one said so.
      clearTimeout(watchdog);
      watchdog = setTimeout(hide, 1200);
    };
    const onLeave = (e) => {
      if (!carriesFiles(e)) return;
      depth -= 1;
      if (depth <= 0) hide();
    };
    const onDrop = async (e) => {
      if (!carriesFiles(e)) return;
      // The browser would otherwise open the file in place of the calculator.
      e.preventDefault();
      hide();
      const file = e.dataTransfer.files[0];
      if (file && (await importTeam(file)) && pageRef.current !== 'calculator') navigate('/');
    };
    window.addEventListener('dragenter', onEnter);
    window.addEventListener('dragover', onOver);
    window.addEventListener('dragleave', onLeave);
    window.addEventListener('drop', onDrop);
    return () => {
      clearTimeout(watchdog);
      window.removeEventListener('dragenter', onEnter);
      window.removeEventListener('dragover', onOver);
      window.removeEventListener('dragleave', onLeave);
      window.removeEventListener('drop', onDrop);
    };
  }, []);

  return createPortal(
    <AnimatePresence>
      {over && (
        <motion.div className={styles.layer} initial={{ opacity: 0 }} animate={{ opacity: 1 }} exit={{ opacity: 0, transition: { duration: 0.14 } }}>
          <motion.div
            className={styles.frame}
            initial={{ scale: 0.97 }}
            animate={{ scale: 1 }}
            exit={{ scale: 0.985 }}
            transition={{ type: 'spring', stiffness: 420, damping: 32 }}
          >
            <PixelMaple size={128} mood="working" interactive={false} />
            <p className={styles.title}>{t('team.drop')}</p>
          </motion.div>
        </motion.div>
      )}
    </AnimatePresence>,
    document.body,
  );
}
