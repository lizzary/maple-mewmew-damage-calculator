import { useState } from 'react';
import { t } from '../../i18n/index.js';
import { factorChoices, isLevelTierField, kiboSkillLevel } from '../../data/catalog.js';
import { gearSkillLabel } from '../../data/labels.js';
import { trim } from '../../data/format.js';
import { Segmented } from '../kit/Segmented.jsx';
import { Portrait } from '../kit/Portrait.jsx';
import { Chip } from '../kit/Bits.jsx';
import { gearValueText } from '../calculator/team/values.js';
import { ROMAN } from '../calculator/team/quality.js';
import { FactorList } from '../calculator/team/Factor.jsx';
import { DetailHeader, Section, ValueTable } from './parts.jsx';
import styles from './Detail.module.css';

export function KiboDetail({ kibo, catalog }) {
  const [source, setSource] = useState(6);
  const initial = factorChoices(kibo, 'initial', catalog);
  const flash = factorChoices(kibo, 'flash', catalog);
  const level = kiboSkillLevel(kibo, source);
  const entries = Object.entries(kibo.skills).filter(([key]) => !isLevelTierField(key));
  // Base stats listed per level tier, not per skill level.
  const perLevel = Object.keys(kibo.skills).filter(isLevelTierField);
  const label = (key) => gearSkillLabel(key, kibo.id).label;
  const tiered = entries.filter(([, v]) => v.length > 1);
  const fixed = entries.filter(([, v]) => v.length <= 1);
  const tiers = Math.max(1, ...tiered.map(([, v]) => v.length));
  return (
    <div className={styles.detail}>
      <DetailHeader media={<Portrait src={kibo.portrait} name={kibo.name} size={92} />} title={kibo.name}>
        <Chip tone="maple">{kibo.rarity}</Chip>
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

      <Section title={t('codex.sourceToSkill')}>
        <Segmented value={source} onChange={setSource} size="sm" ariaLabel={t('editor.source')} options={ROMAN.map((numeral, i) => ({ value: i, label: i === 0 ? t('editor.sourceInitial') : numeral }))} />
        <ValueTable
          dense
          columns={[{ key: 'name', label: t('editor.source') }, ...ROMAN.map((numeral, i) => ({ key: `s${i}`, label: i === 0 ? t('editor.sourceInitial') : numeral }))]}
          rows={[{ key: 'skill', cells: { name: t('editor.skillLevel'), ...Object.fromEntries(ROMAN.map((_, i) => [`s${i}`, `Lv.${kiboSkillLevel(kibo, i)}`])) } }]}
          highlight={`s${source}`}
        />
      </Section>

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

      <Section title={t('codex.levelTiers')} note={t('editor.noKiboStats')}>
        {perLevel.length > 0 ? (
          <ValueTable
            columns={[{ key: 'level', label: t('common.level') }, ...perLevel.map((key) => ({ key, label: label(key) }))]}
            rows={kibo.levels.map((lv, i) => ({
              key: lv,
              cells: { level: `Lv.${lv}`, ...Object.fromEntries(perLevel.map((key) => [key, gearValueText(key, kibo.skills[key][i])])) },
            }))}
          />
        ) : (
          <div className={styles.tiers}>
            {kibo.levels.map((lv) => (
              <span key={lv} className={styles.tier}>
                Lv.{lv}
              </span>
            ))}
          </div>
        )}
      </Section>
    </div>
  );
}
