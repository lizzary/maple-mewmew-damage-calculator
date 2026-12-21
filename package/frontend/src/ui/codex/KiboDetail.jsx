import { useState } from 'react';
import { t } from '../../i18n/index.js';
import { KIBO_STAT_FIELDS, factorChoices, isLevelTierField, kiboSkillLevel, kiboStats, sourceBonusAt } from '../../data/catalog.js';
import { elementLabel, gearSkillLabel, statLabel } from '../../data/labels.js';
import { resetKiboPotential, setKiboPotential } from '../../data/team.js';
import { percent, trim } from '../../data/format.js';
import { LevelRuler } from '../kit/LevelRuler.jsx';
import { Segmented } from '../kit/Segmented.jsx';
import { Portrait } from '../kit/Portrait.jsx';
import { Button } from '../kit/Button.jsx';
import { Chip } from '../kit/Bits.jsx';
import { ElementIcon } from '../icons/ElementIcon.jsx';
import { gearValueText } from '../calculator/team/values.js';
import { ROMAN } from '../calculator/team/quality.js';
import { FactorList } from '../calculator/team/Factor.jsx';
import { KiboElements } from '../calculator/team/KiboTab.jsx';
import { KiboPotential, kiboStatText } from '../calculator/team/Potential.jsx';
import { DetailHeader, Section, ValueTable } from './parts.jsx';
import styles from './Detail.module.css';

const SOURCE_FIELDS = KIBO_STAT_FIELDS.filter((field) => field !== 'critDamage');
const sourceLabel = (i) => (i === 0 ? t('editor.sourceInitial') : ROMAN[i]);
const secondsText = (ms) => trim(ms / 1000, 2);

export function KiboDetail({ kibo, catalog }) {
  // What the panel is read at: a level, a source stage and a potential, like a configured kibo.
  const [build, setBuild] = useState(() => ({ level: kibo.levels.includes(90) ? 90 : kibo.levels.at(-1), sourceLevel: 6 }));
  const [statView, setStatView] = useState('level');
  const source = build.sourceLevel;
  const initial = factorChoices(kibo, 'initial', catalog);
  const flash = factorChoices(kibo, 'flash', catalog);
  const level = kiboSkillLevel(kibo, source);
  const entries = Object.entries(kibo.skills).filter(([key]) => !isLevelTierField(key));
  const label = (key) => gearSkillLabel(key, kibo.id).label;
  const tiered = entries.filter(([, v]) => v.length > 1);
  const fixed = entries.filter(([, v]) => v.length <= 1);
  const tiers = Math.max(1, ...tiered.map(([, v]) => v.length));
  const lowered = Boolean(build.potential);
  const sourceOptions = ROMAN.map((_, i) => ({ value: i, label: sourceLabel(i) }));
  // What it refills by itself each second while its partner is on the field (the same at every level).
  const regen = kibo.panels[build.level]?.energyPerSecond ?? 0;

  return (
    <div className={styles.detail}>
      <DetailHeader media={<Portrait src={kibo.portrait} name={kibo.name} size={92} />} title={kibo.name}>
        <Chip tone="maple">{kibo.rarity}</Chip>
        <KiboElements kibo={kibo} />
        <Chip tone="sky">
          {t('editor.activeSkill')} · {kibo.activeSkill}
        </Chip>
        {kibo.cooldown != null && <Chip icon="clock">{t('editor.cooldown', { n: trim(kibo.cooldown / 1000, 1) })}</Chip>}
        {kibo.traits.map((trait) => (
          <Chip key={trait}>
            {t('editor.traits')} · {trait}
          </Chip>
        ))}
      </DetailHeader>

      <Section
        title={t('codex.kiboPanel')}
        aside={
          <>
            {lowered && (
              <Button variant="ghost" size="sm" icon="refresh" onClick={() => setBuild((b) => resetKiboPotential(b))}>
                {t('editor.potentialTop', { grade: catalog.potentialTiers.at(-1)?.grade ?? '' })}
              </Button>
            )}
            <Segmented size="sm" value={statView} onChange={setStatView} options={[{ value: 'level', label: t('common.level') }, { value: 'all', label: t('codex.allLevels') }]} />
          </>
        }
      >
        <div className={styles.kiboControls}>
          <LevelRuler values={kibo.levels} value={build.level} onChange={(lv) => setBuild((b) => ({ ...b, level: lv }))} label={t('common.level')} format={(v) => `Lv.${v}`} accent="var(--el-wind)" />
          <div className={styles.controlRow}>
            <span className={styles.controlLabel}>{t('editor.source')}</span>
            <Segmented size="sm" value={source} onChange={(sourceLevel) => setBuild((b) => ({ ...b, sourceLevel }))} ariaLabel={t('editor.source')} options={sourceOptions} />
          </div>
        </div>
        {statView === 'level' ? (
          <KiboPotential kibo={kibo} build={build} catalog={catalog} onChange={(field, grade) => setBuild((b) => setKiboPotential(b, field, grade, catalog))} />
        ) : (
          <ValueTable
            columns={[{ key: 'level', label: t('common.level') }, ...KIBO_STAT_FIELDS.map((field) => ({ key: field, label: statLabel(field) }))]}
            rows={kibo.levels.map((lv) => {
              const stats = kiboStats(kibo, { ...build, level: lv }, catalog.potentialTiers);
              return { key: lv, highlight: lv === build.level, cells: { level: `Lv.${lv}`, ...Object.fromEntries(KIBO_STAT_FIELDS.map((field) => [field, kiboStatText(field, stats?.[field])])) } };
            })}
          />
        )}
      </Section>

      <Section title={t('editor.source')}>
        <ValueTable
          dense
          columns={[{ key: 'name', label: '' }, ...ROMAN.map((_, i) => ({ key: `s${i}`, label: sourceLabel(i) }))]}
          rows={[
            { key: 'skill', cells: { name: t('editor.skillLevel'), ...Object.fromEntries(ROMAN.map((_, i) => [`s${i}`, `Lv.${kiboSkillLevel(kibo, i)}`])) } },
            ...SOURCE_FIELDS.filter((field) => kibo.sourceBonuses.some((_, i) => sourceBonusAt(kibo, i)[field])).map((field) => ({
              key: field,
              cells: {
                name: statLabel(field),
                ...Object.fromEntries(
                  ROMAN.map((_, i) => {
                    const value = sourceBonusAt(kibo, i)[field];
                    return [`s${i}`, value ? `+${kiboStatText(field, value)}` : '—'];
                  }),
                ),
              },
            })),
          ]}
          highlight={`s${source}`}
        />
      </Section>

      <Section title={`${t('editor.activeSkill')} · ${kibo.activeSkill}`}>
        <div className={styles.moveMeta}>
          {kibo.castDuration > 0 && <Chip icon="clock">{t('codex.castFor', { n: secondsText(kibo.castDuration) })}</Chip>}
          {kibo.cooldown != null && <Chip>{t('editor.cooldown', { n: trim(kibo.cooldown / 1000, 1) })}</Chip>}
          {kibo.maxEnergy != null && <Chip icon="energy">{t('codex.energyCost', { n: trim(kibo.maxEnergy, 1) })}</Chip>}
          {regen > 0 && <Chip>{t('codex.energyRegen', { n: trim(regen, 4) })}</Chip>}
          {kibo.timeStops.map((stop) => (
            <Chip key={stop.start} icon="timeStop">
              {t('codex.stopAt', { from: secondsText(stop.start), to: secondsText(stop.end) })}
            </Chip>
          ))}
          {kibo.signature.length === 0 && <Chip tone="neutral">{t('codex.noDirectHit')}</Chip>}
        </div>
        {kibo.signature.length > 0 && <HitTable groups={kibo.signature} kibo={kibo} name={kibo.activeSkill} level={level} />}
      </Section>

      {kibo.jointStrike && (
        <Section title={`${t('action.jointStrike')} · ${kibo.jointStrike.name}`}>
          <div className={styles.moveMeta}>
            {kibo.jointStrike.cooldown != null && <Chip icon="clock">{t('editor.cooldown', { n: trim(kibo.jointStrike.cooldown / 1000, 1) })}</Chip>}
            {kibo.jointStrike.timeStops.map((stop) => (
              <Chip key={stop.start} icon="timeStop">
                {t('codex.stopAt', { from: secondsText(stop.start), to: secondsText(stop.end) })}
              </Chip>
            ))}
          </div>
          <HitTable groups={kibo.jointStrike.hits} kibo={kibo} name={kibo.jointStrike.name} level={level} />
        </Section>
      )}

      {tiered.length > 0 && (
        <Section title={t('codex.skillValues')} note={t('codex.skillValueHint')}>
          <ValueTable
            columns={[{ key: 'name', label: '' }, ...Array.from({ length: tiers }, (_, i) => ({ key: `l${i + 1}`, label: `Lv.${i + 1}` }))]}
            rows={tiered.map(([key, values]) => ({
              key,
              cells: { name: label(key), ...Object.fromEntries(values.map((v, i) => [`l${i + 1}`, gearValueText(key, v)])) },
            }))}
            highlight={`l${level}`}
          />
        </Section>
      )}

      {fixed.length > 0 && (
        <Section title={t('codex.passive')}>
          <ul className={styles.rows}>
            {fixed.map(([key, values]) => (
              <li key={key} className={styles.row}>
                <span className={styles.rowLabel}>{label(key)}</span>
                <span className={styles.rowValue}>{gearValueText(key, values[0])}</span>
              </li>
            ))}
          </ul>
        </Section>
      )}

      {initial.length > 0 && (
        <Section title={t('editor.initialFactor')}>
          <FactorList factors={initial} />
        </Section>
      )}

      {flash.length > 0 && (
        <Section title={t('editor.flashFactor')}>
          <FactorList factors={flash} />
        </Section>
      )}
    </div>
  );
}

/**
 * A move's hits: each group of equal hits with its element, how many it lands, how much
 * toughness each takes (a multiple of the kibo's break power) and its damage at every skill level.
 */
function HitTable({ groups, kibo, name, level }) {
  const levels = Math.max(1, ...groups.map((g) => g.percent.length));
  return (
    <ValueTable
      columns={[
        { key: 'name', label: t('codex.hit') },
        { key: 'element', label: t('codex.hitElement'), align: 'left' },
        { key: 'count', label: t('codex.hitCount') },
        { key: 'toughness', label: t('codex.toughnessRatio') },
        ...Array.from({ length: levels }, (_, i) => ({ key: `l${i + 1}`, label: `Lv.${i + 1}` })),
      ]}
      rows={groups.map((group, i) => {
        const element = group.element ?? kibo.element;
        return {
          key: i,
          cells: {
            name: group.name ?? name,
            element: (
              <span className={styles.markName}>
                <ElementIcon element={element} size={13} title={false} />
                {elementLabel(element)}
              </span>
            ),
            count: `×${group.count}`,
            toughness: group.toughnessRatio ? percent(group.toughnessRatio, 1) : '—',
            ...Object.fromEntries(group.percent.map((value, l) => [`l${l + 1}`, `${trim(value, 2)}%`])),
          },
        };
      })}
      highlight={`l${level}`}
    />
  );
}
