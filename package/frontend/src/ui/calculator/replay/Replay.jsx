import { useEffect } from 'react';
import { t } from '../../../i18n/index.js';
import { useCatalogModel, useRun, useStale, useTeam, compute } from '../../../bridge/session.js';
import { playback } from '../../../bridge/playback.js';
import { useHotkeys, useIsMobile } from '../../../bridge/ui.js';
import { showLibrary } from '../../../bridge/library.js';
import { dayAndTime } from '../../../data/format.js';
import { Button, IconButton } from '../../kit/Button.jsx';
import { SectionTitle, Spinner } from '../../kit/Bits.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { PixelDummy } from '../../mascot/PixelDummy.jsx';
import { FavoriteToggle } from '../../library/FavoriteToggle.jsx';
import { Summary } from './Summary.jsx';
import { Stage } from './Stage.jsx';
import { Inspector } from './Inspector.jsx';
import { Transport } from './Transport.jsx';
import { Timeline } from './Timeline.jsx';
import { EventLog } from './EventLog.jsx';
import { Breakdown } from './Breakdown.jsx';
import styles from './Replay.module.css';

export function Replay() {
  const run = useRun();
  const stale = useStale();
  const catalog = useCatalogModel();
  const team = useTeam();
  const mobile = useIsMobile();
  const replay = run.replay;

  // With automatic calculation on, a run that follows an added input cues the end of the run.
  const cue = run.cue ?? null;
  const runId = run.id;
  useEffect(() => {
    if (replay) playback.load(replay.duration, { cue, run: runId });
  }, [replay, cue, runId]);

  useHotkeys({ ' ': playback.toggle }, Boolean(replay) && !mobile, { zone: 'replay' });

  const error = run.status === 'error' ? run.error : null;
  const staleNotice = replay && stale && (
    <span className={styles.stale}>
      <Icon name="info" size={15} />
      <span className={styles.staleText}>{t('replay.stale')}</span>
      <Button size="sm" variant="soft" icon="refresh" onClick={compute} busy={run.status === 'running'}>
        {t('composer.recompute')}
      </Button>
    </span>
  );

  return (
    <section className={styles.replay} aria-label={t('replay.title')} data-zone="replay">
      <SectionTitle
        aside={
          <>
            {!mobile && staleNotice}
            {replay && !stale && run.origin && !mobile && <Origin origin={run.origin} />}
            {replay && <FavoriteToggle run={run} />}
            <IconButton icon="history" size="sm" label={t('library.history')} onClick={() => showLibrary('history')} />
          </>
        }
      >
        {t('replay.title')}
        {run.status === 'running' && <Spinner size={16} />}
      </SectionTitle>
      {/* Phones have no room beside the title: the notice gets a row of its own. */}
      {mobile && staleNotice && <div className={styles.staleRow}>{staleNotice}</div>}

      {error && (
        <div className={styles.error} role="alert">
          <Icon name="warning" size={16} />
          <span>{error.kind === 'step' ? t('composer.stepFailed', { n: error.index + 1 }) : error.kind === 'invalidSlot' ? t('composer.invalidSlot', { n: error.position + 1 }) : null}</span>
          <span className={styles.errorText}>{error.kind === 'offline' ? t('status.offline') : error.message}</span>
        </div>
      )}

      {!replay ? (
        <div className={styles.empty}>
          <PixelDummy width={72} />
          <p>{t('replay.empty')}</p>
        </div>
      ) : (
        <div className={`${styles.body} ${stale ? styles.dimmed : ''}`}>
          <Summary replay={replay} />
          <div className={styles.view}>
            <Stage replay={replay} catalog={catalog} team={team} />
            <Inspector replay={replay} catalog={catalog} team={team} />
          </div>
          <Transport replay={replay} />
          <Timeline replay={replay} catalog={catalog} team={team} />
          <div className={styles.bottom}>
            <EventLog replay={replay} catalog={catalog} team={team} />
            <Breakdown replay={replay} catalog={catalog} team={team} />
          </div>
        </div>
      )}
    </section>
  );
}

/** Where a restored result came from: the history (when it ran) or a favorite (its name). */
function Origin({ origin }) {
  const favorite = origin.kind === 'favorites';
  return (
    <span className={styles.origin}>
      <Icon name={favorite ? 'bookmark' : 'history'} size={14} />
      <span className={styles.originText}>{favorite ? t('library.origin.favorites', { name: origin.name }) : t('library.origin.history', { time: dayAndTime(origin.savedAt) })}</span>
    </span>
  );
}
