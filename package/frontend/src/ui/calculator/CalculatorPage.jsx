import { useCallback, useEffect, useRef, useState } from 'react';
import { motion } from 'motion/react';
import { t } from '../../i18n/index.js';
import { useRun } from '../../bridge/session.js';
import { playback } from '../../bridge/playback.js';
import { useIsDesktop, useIsMobile, useRevealReplay } from '../../bridge/ui.js';
import { Icon } from '../icons/Icon.jsx';
import { TeamPanel } from './team/TeamPanel.jsx';
import { Composer } from './composer/Composer.jsx';
import { Replay } from './replay/Replay.jsx';
import styles from './CalculatorPage.module.css';

export function CalculatorPage() {
  const mobile = useIsMobile();
  const desktop = useIsDesktop();
  const replayRef = useRef(null);

  const onComputed = useCallback(() => {
    playback.arm();
    const el = replayRef.current;
    if (el && el.getBoundingClientRect().top > window.innerHeight - 80) {
      el.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }
  }, []);

  // A run restored from the history or favorites: show its result.
  useRevealReplay(() => replayRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' }), !mobile);

  if (mobile) return <MobileCalculator />;

  return (
    <main className={`${styles.page} ${desktop ? styles.wide : styles.medium}`}>
      <aside className={styles.rail}>
        <TeamPanel layout={desktop ? 'rail' : 'strip'} />
      </aside>
      <div className={styles.work}>
        <Composer onComputed={onComputed} />
        <div ref={replayRef} className={styles.replayAnchor}>
          <Replay />
        </div>
      </div>
    </main>
  );
}

const TABS = [
  { value: 'team', icon: 'user' },
  { value: 'composer', icon: 'calculator' },
  { value: 'replay', icon: 'play' },
];

function MobileCalculator() {
  const [tab, setTab] = useState('composer');
  const run = useRun();
  const [unseen, setUnseen] = useState(false);
  const lastRun = useRef(run.id);

  useEffect(() => {
    if (run.id !== lastRun.current) {
      lastRun.current = run.id;
      if (tab !== 'replay') setUnseen(true);
    }
  }, [run.id, tab]);

  const go = (next) => {
    setTab(next);
    if (next === 'replay') setUnseen(false);
    window.scrollTo({ top: 0 });
  };
  useRevealReplay(() => go('replay'));

  return (
    <main className={styles.mobile}>
      <div className={styles.pane} key={tab}>
        {tab === 'team' && <TeamPanel layout="mobile" />}
        {tab === 'composer' && (
          <Composer
            onComputed={() => {
              playback.arm();
              go('replay');
            }}
          />
        )}
        {tab === 'replay' && <Replay />}
      </div>
      <nav className={styles.mobileNav} aria-label="sections">
        {TABS.map((item) => {
          const active = tab === item.value;
          return (
            <button key={item.value} type="button" className={`${styles.navItem} ${active ? styles.navActive : ''}`} onClick={() => go(item.value)} aria-current={active ? 'page' : undefined}>
              {active && <motion.span layoutId="mobile-nav" className={styles.navPill} transition={{ type: 'spring', stiffness: 520, damping: 40 }} />}
              <span className={styles.navIcon}>
                <Icon name={item.icon} size={20} />
                {item.value === 'replay' && unseen && <span className={styles.navDot} />}
              </span>
              <span className={styles.navLabel}>{t(`nav.${item.value}`)}</span>
            </button>
          );
        })}
      </nav>
    </main>
  );
}
