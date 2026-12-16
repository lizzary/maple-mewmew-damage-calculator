import { useId, useState } from 'react';
import { t } from '../../../i18n/index.js';
import { number } from '../../../data/format.js';
import { HP_MODES, MAX_TARGET_LEVEL, MIN_TARGET_LEVEL, TARGET_STATS, TOUGHNESS_MODES, isCustomStat, levelStat, targetStat } from '../../../data/team.js';
import { teamActions } from '../../../bridge/session.js';
import { PixelDummy } from '../../mascot/PixelDummy.jsx';
import { LevelRuler } from '../../kit/LevelRuler.jsx';
import { Segmented } from '../../kit/Segmented.jsx';
import { Stepper } from '../../kit/Stepper.jsx';
import { NumberField } from '../../kit/NumberField.jsx';
import { NumberText } from '../../kit/NumberText.jsx';
import { IconButton } from '../../kit/Button.jsx';
import { Icon } from '../../icons/Icon.jsx';
import styles from './TargetCard.module.css';

// Labelled ticks on the level ruler; every whole level between them can be picked.
const ANCHORS = [1, 20, 40, 60, 80, 100];
const STATS = Object.keys(TARGET_STATS);
const modeOptions = (modes) => modes.map((mode) => ({ value: mode, label: t(`target.${mode}`), title: t(`target.${mode}Hint`) }));
const grouped = (v) => number(v);

/** What replaces a stat for the chosen modes: infinite health, infinite or broken toughness, or nothing. */
function fixedBy(target, stat) {
  if (stat === 'hp') return target.hpMode === 'infinite' ? 'infinite' : null;
  if (stat === 'toughness') return target.toughnessMode === 'finite' ? null : target.toughnessMode;
  return null;
}

/**
 * The training dummy: the stats it fights with and how its health and toughness behave.
 * Its level and its own HP, defense and toughness are set in a section that opens on
 * demand; it starts closed whenever the card appears.
 */
export function TargetCard({ target, catalog, wide = false }) {
  const [open, setOpen] = useState(false);
  const sectionId = useId();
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
        {STATS.map((stat) => {
          const fixed = fixedBy(target, stat);
          const own = isCustomStat(target, stat);
          return (
            <div key={stat}>
              <dt>{t(`target.${stat}`)}</dt>
              <dd title={own && !fixed ? t('target.custom') : undefined}>
                {fixed ? (
                  <span className={fixed === 'broken' ? styles.broken : styles.inf}>{t(`target.${fixed}`)}</span>
                ) : (
                  <NumberText value={targetStat(target, stat, catalog)} format={grouped} className={own ? styles.own : undefined} />
                )}
              </dd>
            </div>
          );
        })}
      </dl>
      <div className={styles.modes}>
        <span className={styles.modeLabel}>{t('target.hpMode')}</span>
        <Segmented
          size="sm"
          value={target.hpMode}
          onChange={(hpMode) => teamActions.setTarget({ hpMode })}
          ariaLabel={t('target.hpMode')}
          options={modeOptions(HP_MODES)}
        />
        <span className={styles.modeLabel}>{t('target.toughnessMode')}</span>
        <Segmented
          size="sm"
          value={target.toughnessMode}
          onChange={(toughnessMode) => teamActions.setTarget({ toughnessMode })}
          ariaLabel={t('target.toughnessMode')}
          options={modeOptions(TOUGHNESS_MODES)}
        />
      </div>
      <button type="button" className={`${styles.toggle} ${open ? styles.toggleOpen : ''}`} aria-expanded={open} aria-controls={sectionId} onClick={() => setOpen((o) => !o)}>
        <Icon name="sliders" size={15} />
        <span className={styles.toggleText}>{t('target.customize')}</span>
        <Icon name="chevronDown" size={14} className={styles.chevron} />
      </button>
      {/* Closed, the section keeps its height at zero and its fields out of the tab order. */}
      <div id={sectionId} className={`${styles.custom} ${open ? styles.open : ''}`} inert={!open}>
        <div className={styles.clip}>
          <div className={styles.customBody}>
            <div className={styles.levelBlock}>
              <div className={styles.field}>
                <span className={styles.fieldLabel}>{t('target.level')}</span>
                <Stepper value={target.level} min={MIN_TARGET_LEVEL} max={MAX_TARGET_LEVEL} onChange={(level) => teamActions.setTarget({ level })} label={t('target.level')} prefix="Lv." size="sm" />
              </div>
              <LevelRuler min={MIN_TARGET_LEVEL} max={MAX_TARGET_LEVEL} marks={ANCHORS} value={target.level} onChange={(level) => teamActions.setTarget({ level })} label={t('target.level')} format={(v) => `Lv.${v}`} accent="var(--el-earth)" />
            </div>
            <div className={styles.statFields}>
              {STATS.map((stat) => (
                <StatField key={stat} stat={stat} target={target} catalog={catalog} />
              ))}
            </div>
          </div>
        </div>
      </div>
    </section>
  );
}

/**
 * One stat to type. It shows the level's value until the dummy has its own; then the undo
 * button brings the level's back, as does emptying the field. A mode that replaces the
 * stat (infinite health, say) shows that instead and keeps any value set for later.
 */
function StatField({ stat, target, catalog }) {
  const [min, max] = TARGET_STATS[stat];
  const fixed = fixedBy(target, stat);
  const own = isCustomStat(target, stat) && !fixed;
  const label = t(`target.${stat}`);
  return (
    <div className={`${styles.field} ${own ? styles.ownField : ''}`}>
      <span className={styles.fieldLabel}>{label}</span>
      <NumberField
        value={targetStat(target, stat, catalog)}
        min={min}
        max={max}
        onChange={(value) => teamActions.setTargetStat(stat, value)}
        label={label}
        format={grouped}
        disabled={Boolean(fixed)}
        disabledText={fixed ? t(`target.${fixed}`) : ''}
        className={styles.number}
      />
      <span className={styles.reset}>
        {own && <IconButton icon="undo" size="sm" label={t('target.resetStat', { value: grouped(levelStat(target.level, stat, catalog)) })} onClick={() => teamActions.setTargetStat(stat, null)} />}
      </span>
    </div>
  );
}
