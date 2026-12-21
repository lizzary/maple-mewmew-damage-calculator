import { useMemo, useState } from 'react';
import { t } from '../../i18n/index.js';
import { RANK_FIELDS, STAT_FIELDS, isMissing, skillLevelAt } from '../../data/catalog.js';
import { characterResourceLabel, characterSkillLabel, elementLabel, roleLabel, skillGroup, statLabel } from '../../data/labels.js';
import { number, trim } from '../../data/format.js';
import { LevelRuler } from '../kit/LevelRuler.jsx';
import { Stepper } from '../kit/Stepper.jsx';
import { Segmented } from '../kit/Segmented.jsx';
import { Portrait } from '../kit/Portrait.jsx';
import { Chip } from '../kit/Bits.jsx';
import { ElementIcon, RoleIcon } from '../icons/ElementIcon.jsx';
import { StatGrid } from '../calculator/team/editorParts.jsx';
import { TuningNodes } from '../calculator/team/Tuning.jsx';
import { rankIncrement, statRows, statText } from '../calculator/team/values.js';
import { DetailHeader, Section, Spark, ValueTable } from './parts.jsx';
import styles from './Detail.module.css';

const GROUPS = ['normal', 'e', 'q', 'carry', 'other'];

export function CharacterDetail({ character }) {
  const [level, setLevel] = useState(character.levels.includes(90) ? 90 : character.levels.at(-1));
  const [statView, setStatView] = useState('level');
  const [skillLevel, setSkillLevel] = useState(1);
  const [skillView, setSkillView] = useState('level');
  const tiers = Math.max(...Object.values(character.skills).map((v) => v.length));

  const groups = useMemo(() => {
    const out = Object.fromEntries(GROUPS.map((g) => [g, []]));
    for (const key of Object.keys(character.skills)) out[skillGroup(character.id, key)].push(key);
    return GROUPS.filter((g) => out[g].length).map((g) => ({ group: g, keys: out[g] }));
  }, [character]);

  // One column per skill group a rank sets: light and heavy share one level, entry and exit another.
  const rankGroups = useMemo(() => {
    const first = new Map();
    for (const key of character.skillKeys) {
      const group = skillGroup(character.id, key);
      if (!first.has(group)) first.set(group, key);
    }
    return [...first].map(([group, key]) => ({ group, key }));
  }, [character]);

  const groupTitle = (group) => {
    const name = { normal: character.normalAttack, e: character.actions.e, q: character.actions.q, carry: character.actions.entry ?? character.actions.exit }[group];
    return `${t(`glossary.skillGroup.${group}`)}${name ? ` · ${name}` : ''}`;
  };

  return (
    <div className={styles.detail}>
      <DetailHeader media={<Portrait src={character.portrait} name={character.name} element={character.element} size={92} />} title={character.name}>
        {character.elements.map((el) => (
          <Chip key={el} icon={undefined} className={styles.elementChip}>
            <ElementIcon element={el} size={13} title={false} />
            {elementLabel(el)}
          </Chip>
        ))}
        <Chip>
          <RoleIcon role={character.role} size={13} />
          {roleLabel(character.role)}
        </Chip>
        <Chip tone="neutral">
          {t('editor.breakPower')} {isMissing(character.breakPower) ? t('common.missing') : number(character.breakPower)}
        </Chip>
      </DetailHeader>

      <Section
        title={t('codex.baseStats')}
        aside={<Segmented size="sm" value={statView} onChange={setStatView} options={[{ value: 'level', label: t('common.level') }, { value: 'all', label: t('codex.allLevels') }]} />}
      >
        {statView === 'level' ? (
          <>
            <LevelRuler values={character.levels} value={level} onChange={setLevel} label={t('common.level')} format={(v) => `Lv.${v}`} />
            <StatGrid rows={statRows(character.panels[level], STAT_FIELDS, { skipZero: false })} columns={3} />
          </>
        ) : (
          <ValueTable
            columns={[{ key: 'level', label: t('common.level') }, ...STAT_FIELDS.map((f) => ({ key: f, label: statLabel(f) }))]}
            rows={character.levels.map((lv) => ({
              key: lv,
              highlight: lv === level,
              cells: { level: `Lv.${lv}`, ...Object.fromEntries(STAT_FIELDS.map((f) => [f, statText(f, character.panels[lv]?.[f])])) },
              missing: Object.fromEntries(STAT_FIELDS.map((f) => [f, isMissing(character.panels[lv]?.[f])])),
            }))}
          />
        )}
      </Section>

      <Section title={t('codex.ranks')}>
        <ValueTable
          columns={[
            { key: 'rank', label: t('editor.rank') },
            { key: 'stars', label: t('editor.starGifts') },
            ...RANK_FIELDS.map((field) => ({ key: field, label: statLabel(field) })),
            ...rankGroups.map(({ group }) => ({ key: group, label: t(`glossary.skillGroup.${group}`) })),
          ]}
          rows={character.ascensions.map((a) => ({
            key: a.rank,
            cells: {
              rank: a.rank,
              stars: a.stars,
              ...Object.fromEntries(RANK_FIELDS.map((field) => [field, rankIncrement(field, a[field])])),
              ...Object.fromEntries(rankGroups.map(({ group, key }) => [group, `Lv.${skillLevelAt(character, a.rank, key)}`])),
            },
          }))}
        />
      </Section>

      {character.tunings.length > 0 && (
        <Section title={t('codex.tunings')}>
          <TuningNodes nodes={character.tunings} />
        </Section>
      )}

      <Section
        title={t('codex.skillTables')}
        aside={
          <>
            {skillView === 'level' && <Stepper value={skillLevel} min={1} max={tiers} onChange={setSkillLevel} label={t('codex.skillLevel')} prefix="Lv." size="sm" />}
            <Segmented size="sm" value={skillView} onChange={setSkillView} options={[{ value: 'level', label: t('codex.skillLevel') }, { value: 'all', label: t('codex.allLevels') }]} />
          </>
        }
        note={t('codex.skillValueHint')}
      >
        {groups.map(({ group, keys }) => (
          <div key={group} className={styles.group}>
            <h4 className={styles.groupTitle}>{groupTitle(group)}</h4>
            {skillView === 'level' ? (
              <ul className={styles.rows}>
                {keys.map((key) => {
                  const values = character.skills[key];
                  const index = Math.min(values.length, skillLevel) - 1;
                  return (
                    <li key={key} className={styles.row}>
                      <span className={styles.rowLabel}>{characterSkillLabel(character.id, key)}</span>
                      <Spark values={values} index={index} />
                      <span className={styles.rowValue}>{trim(values[index], 2)}%</span>
                    </li>
                  );
                })}
              </ul>
            ) : (
              <ValueTable
                dense
                columns={[{ key: 'name', label: '' }, ...Array.from({ length: tiers }, (_, i) => ({ key: `l${i + 1}`, label: `Lv.${i + 1}` }))]}
                rows={keys.map((key) => ({
                  key,
                  cells: { name: characterSkillLabel(character.id, key), ...Object.fromEntries(character.skills[key].map((v, i) => [`l${i + 1}`, trim(v, 2)])) },
                }))}
                highlight={`l${skillLevel}`}
              />
            )}
          </div>
        ))}
      </Section>

      {Object.keys(character.resources).length > 0 && (
        <Section title={t('codex.resources')}>
          <ValueTable
            columns={[
              { key: 'name', label: t('codex.resourceKey') },
              { key: 'hits', label: t('glossary.resource.hits') },
              { key: 'energy', label: t('glossary.resource.energyGain') },
              // What the same hits give each kibo, landed by the member on the field; left out as 0.
              { key: 'kiboEnergy', label: t('glossary.resource.kiboEnergyGain') },
              { key: 'toughness', label: t('glossary.resource.toughnessRatio') },
            ]}
            rows={Object.entries(character.resources).map(([key, r]) => ({
              key,
              cells: {
                name: <ResourceName character={character} resourceKey={key} element={r.element} />,
                hits: number(r.hits ?? 1),
                energy: isMissing(r.energyGain) ? t('common.missing') : trim(r.energyGain, 4),
                kiboEnergy: isMissing(r.kiboEnergyGain) ? t('common.missing') : trim(r.kiboEnergyGain ?? 0, 4),
                toughness: isMissing(r.toughnessRatio) ? t('common.missing') : trim(r.toughnessRatio, 4),
              },
              missing: { energy: isMissing(r.energyGain), kiboEnergy: isMissing(r.kiboEnergyGain), toughness: isMissing(r.toughnessRatio) },
            }))}
          />
        </Section>
      )}
    </div>
  );
}

/** An entry of the resource table; its element is named when it breaks toughness as another element. */
function ResourceName({ character, resourceKey, element }) {
  const other = element && element !== character.element;
  return (
    <span className={styles.resourceName}>
      {characterResourceLabel(character.id, resourceKey)}
      {other && (
        <span className={styles.resourceElement} style={{ '--el-ink': `var(--el-${element}-ink)` }}>
          <ElementIcon element={element} size={12} title={false} />
          {elementLabel(element)}
        </span>
      )}
    </span>
  );
}
