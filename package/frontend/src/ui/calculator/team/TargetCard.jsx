import { t } from '../../../i18n/index.js';
import { number } from '../../../data/format.js';
import { TARGET_LEVELS } from '../../../data/team.js';
import { teamActions } from '../../../bridge/session.js';
import { PixelDummy } from '../../mascot/PixelDummy.jsx';
import { LevelRuler } from '../../kit/LevelRuler.jsx';
import { Segmented } from '../../kit/Segmented.jsx';
import { NumberText } from '../../kit/NumberText.jsx';
import styles from './TargetCard.module.css';

// Labelled ticks; the level itself snaps to TARGET_LEVELS (1, 10, 20 … 100).
const ANCHORS = [1, 20, 40, 60, 80, 100];

export function TargetCard({ target, catalog, wide = false }) {
  const row = catalog.target[target.level - 1];
  const hp = target.hpMode === 'infinite' ? null : row?.hp;
  const toughness = target.toughnessMode === 'finite' ? row?.toughness : null;
  return (
    <section className={`${styles.card} ${wide ? styles.wide : ''}`} aria-label={t('target.title')}>
      <header className={styles.head}>
        <PixelDummy width={34} />
        <div className={styles.titleBlock}>
          <span className={styles.title}>{t('target.title')}</span>
          <span className={styles.level}>{t('common.lv', { n: target.level })}</span>
        </div>
      </header>
      <dl className={styles.stats}>
        <div>
          <dt>{t('target.hp')}</dt>
          <dd>{hp == null ? <span className={styles.inf}>{t('target.infinite')}</span> : <NumberText value={hp} format={(v) => number(v)} />}</dd>
        </div>
        <div>
          <dt>{t('target.defense')}</dt>
          <dd>{row ? <NumberText value={row.defense} format={(v) => number(v)} /> : '—'}</dd>
        </div>
        <div>
          <dt>{t('target.toughness')}</dt>
          <dd>
            {target.toughnessMode === 'broken' ? (
              <span className={styles.broken}>{t('target.broken')}</span>
            ) : toughness == null ? (
              <span className={styles.inf}>{t('target.infinite')}</span>
            ) : (
              <NumberText value={toughness} format={(v) => number(v)} />
            )}
          </dd>
        </div>
      </dl>
      <div className={styles.ruler}>
        <LevelRuler min={1} max={100} marks={ANCHORS} stops={TARGET_LEVELS} value={target.level} onChange={(level) => teamActions.setTarget({ level })} label={t('target.level')} format={(v) => `Lv.${v}`} accent="var(--el-earth)" />
      </div>
      <div className={styles.modes}>
        <span className={styles.modeLabel}>{t('target.hpMode')}</span>
        <Segmented
          size="sm"
          value={target.hpMode}
          onChange={(hpMode) => teamActions.setTarget({ hpMode })}
          ariaLabel={t('target.hpMode')}
          options={[
            { value: 'finite', label: t('target.finite'), title: t('target.finiteHint') },
            { value: 'infinite', label: t('target.infinite'), title: t('target.infiniteHint') },
          ]}
        />
        <span className={styles.modeLabel}>{t('target.toughnessMode')}</span>
        <Segmented
          size="sm"
          value={target.toughnessMode}
          onChange={(toughnessMode) => teamActions.setTarget({ toughnessMode })}
          ariaLabel={t('target.toughnessMode')}
          options={[
            { value: 'finite', label: t('target.finite'), title: t('target.finiteHint') },
            { value: 'infinite', label: t('target.infinite'), title: t('target.infiniteHint') },
            { value: 'broken', label: t('target.broken'), title: t('target.brokenHint') },
          ]}
        />
      </div>
    </section>
  );
}
