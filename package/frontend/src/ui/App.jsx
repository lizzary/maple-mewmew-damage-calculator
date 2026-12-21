import { lazy, Suspense, useEffect, useRef } from 'react';
import { t } from '../i18n/index.js';
import { useCatalog, useLoadFailures, usePrefs, start, prefActions } from '../bridge/session.js';
import { useRoute } from '../bridge/router.js';
import { useLanguage } from '../bridge/ui.js';
import { prefetchSkillTexts } from '../bridge/descriptions.js';
import { Header } from './shell/Header.jsx';
import { NoticeDialog } from './shell/NoticeDialog.jsx';
import { LoadState } from './shell/LoadState.jsx';
import { Toaster, toast } from './kit/Toast.jsx';
import { CalculatorPage } from './calculator/CalculatorPage.jsx';
import { LibraryPanel } from './library/LibraryPanel.jsx';
import { TeamDrop } from './transfer/TeamTransfer.jsx';
import styles from './App.module.css';

const CodexPage = lazy(() => import('./codex/CodexPage.jsx'));

export function App() {
  const lang = useLanguage();
  const catalog = useCatalog();
  const prefs = usePrefs();
  const { page } = useRoute();
  const loadFailures = useLoadFailures();
  const reported = useRef(0);

  // The loadout editor's skill descriptions load once the page has settled.
  const ready = catalog.status === 'ready';
  useEffect(() => {
    if (ready) prefetchSkillTexts();
  }, [ready]);

  // A saved team that would not load, the last one at start-up or a run from the history.
  useEffect(() => {
    if (loadFailures > reported.current) toast(t('team.expired'), { tone: 'warn', duration: 6000 });
    reported.current = loadFailures;
  }, [loadFailures]);

  return (
    <div className={styles.app} key={lang}>
      <Header />
      <div className={styles.content}>
        {catalog.status !== 'ready' ? (
          <LoadState status={catalog.status} error={catalog.error} onRetry={start} />
        ) : page === 'codex' ? (
          <Suspense fallback={<LoadState status="loading" />}>
            <CodexPage />
          </Suspense>
        ) : (
          <CalculatorPage />
        )}
      </div>
      <NoticeDialog open={catalog.status === 'ready' && !prefs.noticeSeen} onClose={prefActions.markNoticeSeen} />
      {catalog.status === 'ready' && <LibraryPanel />}
      {catalog.status === 'ready' && <TeamDrop />}
      <Toaster />
    </div>
  );
}
