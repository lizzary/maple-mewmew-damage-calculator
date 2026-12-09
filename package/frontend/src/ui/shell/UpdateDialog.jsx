import { useEffect, useState } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import { t } from '../../i18n/index.js';
import { site } from '../../config/site.js';
import { checkForUpdates, installUpdate, useUpdates } from '../../bridge/updates.js';
import { Dialog } from '../kit/Dialog.jsx';
import { Button } from '../kit/Button.jsx';
import { Spinner } from '../kit/Bits.jsx';
import { Icon } from '../icons/Icon.jsx';
import { PixelMaple } from '../mascot/PixelMaple.jsx';
import styles from './UpdateDialog.module.css';

/** Answers younger than this are shown as they are when the dialog opens. */
const FRESH_MS = 60 * 1000;
const WORKING = new Set(['installing', 'restarting', 'updated']);
const DETAILED = new Set(['github', 'install', 'server']);

const time = (ms) => new Date(ms).toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' });

function view(state, confirming) {
  const v = state.latest ?? '';
  switch (state.status) {
    case 'checking':
      return { tone: 'neutral', icon: <Spinner size={18} />, title: t('update.checking') };
    case 'current':
      return { tone: 'good', icon: 'check', title: t('update.upToDate'), note: state.checkedAt ? t('update.checkedAt', { time: time(state.checkedAt) }) : null };
    case 'available':
      return confirming
        ? { tone: 'maple', icon: 'download', title: t('update.confirm', { v }), note: t('update.confirmNote') }
        : { tone: 'maple', icon: 'sparkle', title: t('update.available', { v }), note: t('update.availableNote') };
    case 'installing':
      return { tone: 'maple', icon: <Spinner size={18} />, title: t('update.installing', { v }), note: t('update.installingNote'), progress: true };
    case 'restarting':
      return { tone: 'maple', icon: <Spinner size={18} />, title: t('update.restarting'), note: t('update.restartingNote'), progress: true };
    case 'updated':
      return { tone: 'good', icon: 'check', title: t('update.updated', { v: state.current ?? v }), note: t('update.updatedNote'), progress: true };
    case 'error': {
      const kind = state.error?.kind ?? 'server';
      return { tone: 'bad', icon: 'warning', title: t(`update.error.${kind}`), note: DETAILED.has(kind) ? state.error?.message || null : null };
    }
    default:
      return { tone: 'neutral', icon: 'info', title: t('update.never') };
  }
}

export function UpdateDialog({ open, onClose }) {
  const state = useUpdates();
  const [confirming, setConfirming] = useState(false);
  const working = WORKING.has(state.status);

  // Opening the dialog asks again, unless an answer just came in or an update is running.
  useEffect(() => {
    if (!open) return;
    setConfirming(false);
    const recent = state.checkedAt && Date.now() - state.checkedAt < FRESH_MS;
    if (!WORKING.has(state.status) && !(recent && (state.status === 'current' || state.status === 'available'))) checkForUpdates();
    // Only on opening: later state changes are the check's own progress.
  }, [open]);

  useEffect(() => {
    if (state.status !== 'available') setConfirming(false);
  }, [state.status]);

  const shown = view(state, confirming);
  const mood = state.status === 'error' ? 'error' : working && state.status !== 'updated' ? 'working' : state.status === 'updated' ? 'done' : 'idle';

  let actions;
  if (working) actions = null;
  else if (state.status === 'available' && confirming)
    actions = (
      <>
        <Button variant="ghost" onClick={() => setConfirming(false)}>
          {t('common.cancel')}
        </Button>
        <Button variant="primary" icon="download" onClick={installUpdate}>
          {t('update.confirmInstall')}
        </Button>
      </>
    );
  else if (state.status === 'available')
    actions = (
      <>
        <Button variant="ghost" icon="refresh" onClick={() => checkForUpdates()}>
          {t('update.check')}
        </Button>
        <Button variant="primary" icon="download" onClick={() => setConfirming(true)}>
          {t('update.install', { v: state.latest })}
        </Button>
      </>
    );
  else
    actions = (
      <Button variant={state.status === 'current' ? 'secondary' : 'primary'} icon="refresh" busy={state.status === 'checking'} disabled={state.status === 'checking'} onClick={() => checkForUpdates()}>
        {t('update.check')}
      </Button>
    );

  return (
    <Dialog
      open={open}
      onClose={onClose}
      width={440}
      title={
        <div className={styles.head}>
          <span className={styles.mascot}>
            <PixelMaple size={44} mood={mood} interactive={false} />
          </span>
          <span className={styles.headText}>
            <span className={styles.title}>{t('update.title')}</span>
            <span className={styles.version}>{state.current ? t('update.current', { v: state.current }) : t('update.unknownVersion')}</span>
          </span>
        </div>
      }
      footer={
        <>
          <a className={styles.releases} href={site.releases} target="_blank" rel="noreferrer noopener">
            {t('update.releases')}
            <Icon name="external" size={13} />
          </a>
          {actions}
        </>
      }
    >
      <AnimatePresence mode="wait" initial={false}>
        <motion.div
          key={`${state.status}-${confirming}-${state.error?.kind ?? ''}`}
          className={`${styles.status} ${styles[shown.tone]}`}
          initial={{ opacity: 0, y: 6 }}
          animate={{ opacity: 1, y: 0 }}
          exit={{ opacity: 0, y: -4, transition: { duration: 0.12 } }}
          transition={{ type: 'spring', stiffness: 520, damping: 38 }}
          role="status"
        >
          <span className={styles.statusIcon}>{typeof shown.icon === 'string' ? <Icon name={shown.icon} size={18} /> : shown.icon}</span>
          <span className={styles.statusText}>
            <strong>{shown.title}</strong>
            {shown.note && <span className={styles.note}>{shown.note}</span>}
          </span>
          {shown.progress && <span className={styles.progress} aria-hidden="true" />}
        </motion.div>
      </AnimatePresence>
    </Dialog>
  );
}
