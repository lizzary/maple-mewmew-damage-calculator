import { useState } from 'react';
import { t } from '../../i18n/index.js';
import { SPIRIT_FIELDS, isMissing } from '../../data/catalog.js';
import { gearSkillLabel, roleLabel, statLabel } from '../../data/labels.js';
import { LevelRuler } from '../kit/LevelRuler.jsx';
import { Segmented } from '../kit/Segmented.jsx';
import { Chip } from '../kit/Bits.jsx';
import { SpiritPortrait } from '../kit/Portrait.jsx';
import { RoleIcon } from '../icons/ElementIcon.jsx';
import { StatGrid } from '../calculator/team/editorParts.jsx';
import { gearValueText, statRows, statText } from '../calculator/team/values.js';
import { DetailHeader, Section, ValueTable } from './parts.jsx';
import styles from './Detail.module.css';

export function SpiritDetail({ spirit }) {
  const [level, setLevel] = useState(spirit.levels.includes(90) ? 90 : spirit.levels.at(-1));
  const [view, setView] = useState('level');
  const fields = SPIRIT_FIELDS.filter((f) => spirit.levels.some((lv) => spirit.panels[lv]?.[f]));
  return (
    <div className={styles.detail}>
      <DetailHeader
        media={
          <SpiritPortrait spirit={spirit} size={92} />
        }
        title={spirit.name}
      >
        <Chip tone={spirit.rarity === '金色' ? 'maple' : 'berry'}>{spirit.rarity}</Chip>
        <Chip>
          {spirit.role ? <RoleIcon role={spirit.role} size={13} /> : null}
          {t('codex.passive')} · {roleLabel(spirit.role)}
        </Chip>
        <Chip>{t('editor.tuning')} 0</Chip>
      </DetailHeader>

      <Section title={t('codex.panel')} aside={<Segmented size="sm" value={view} onChange={setView} options={[{ value: 'level', label: t('common.level') }, { value: 'all', label: t('codex.allLevels') }]} />}>
        {view === 'level' ? (
          <>
            <LevelRuler values={spirit.levels} value={level} onChange={setLevel} label={t('common.level')} format={(v) => `Lv.${v}`} accent="var(--el-thunder)" />
            <StatGrid rows={statRows(spirit.panels[level], fields, { skipZero: false })} columns={3} />
          </>
        ) : (
          <ValueTable
            columns={[{ key: 'level', label: t('common.level') }, ...fields.map((f) => ({ key: f, label: statLabel(f) }))]}
            rows={spirit.levels.map((lv) => ({
              key: lv,
              highlight: lv === level,
              cells: { level: `Lv.${lv}`, ...Object.fromEntries(fields.map((f) => [f, statText(f, spirit.panels[lv]?.[f])])) },
              missing: Object.fromEntries(fields.map((f) => [f, isMissing(spirit.panels[lv]?.[f])])),
            }))}
          />
        )}
      </Section>

      {Object.keys(spirit.skills).length > 0 && (
        <Section title={t('codex.skillValues')}>
          <ul className={styles.rows}>
            {Object.entries(spirit.skills).map(([key, values]) => (
              <li key={key} className={styles.row}>
                <span className={styles.rowLabel}>{gearSkillLabel(key).label}</span>
                <span className={styles.rowValue}>{gearValueText(key, values[0])}</span>
              </li>
            ))}
          </ul>
        </Section>
      )}
    </div>
  );
}
