import { useState } from 'react';
import { t } from '../../../i18n/index.js';
import { factorChoices, kiboFieldValue, kiboSkillLevel } from '../../../data/catalog.js';
import { elementLabel, gearSkillLabel } from '../../../data/labels.js';
import { isTopPotential } from '../../../data/team.js';
import { trim } from '../../../data/format.js';
import { teamActions } from '../../../bridge/session.js';
import { LevelRuler } from '../../kit/LevelRuler.jsx';
import { Segmented } from '../../kit/Segmented.jsx';
import { Button } from '../../kit/Button.jsx';
import { Portrait } from '../../kit/Portrait.jsx';
import { Chip, SearchField } from '../../kit/Bits.jsx';
import { ElementIcon } from '../../icons/ElementIcon.jsx';
import { Block, EmptyNote } from './editorParts.jsx';
import { FactorPicker } from './Factor.jsx';
import { KiboPotential } from './Potential.jsx';
import { gearValueText } from './values.js';
import { ROMAN } from './quality.js';
import styles from './GearTabs.module.css';

export function KiboTab({ position, member, catalog }) {
  const kibo = member.kibo && catalog.kiboById[member.kibo.id];
  const level = kibo ? kiboSkillLevel(kibo, member.kibo.sourceLevel, member.kibo.skillLevel) : 1;
  return (
    <>
      {kibo ? (
        <Block
          title={t('editor.kibo')}
          aside={
            <Button variant="ghost" size="sm" icon="close" onClick={() => teamActions.setKibo(position, null)}>
              {t('editor.unequip')}
            </Button>
          }
        >
          <div className={styles.current}>
            <Portrait src={kibo.portrait} name={kibo.name} size={56} />
            <div className={styles.currentText}>
              <span className={styles.currentName}>{kibo.name}</span>
              <span className={styles.currentMeta}>
                <Chip tone="maple">{kibo.rarity}</Chip>
                <KiboElements kibo={kibo} />
                <Chip tone="sky">
                  {t('editor.activeSkill')} · {kibo.activeSkill}
                </Chip>
                {kibo.cooldown != null && <Chip icon="clock">{t('editor.cooldown', { n: trim(kibo.cooldown / 1000, 1) })}</Chip>}
              </span>
              <span className={styles.traits}>
                {t('editor.traits')}
                {kibo.traits.map((trait) => (
                  <span key={trait}>{trait}</span>
                ))}
              </span>
            </div>
          </div>
          <LevelRuler values={kibo.levels} value={member.kibo.level} onChange={(lv) => teamActions.updateKibo(position, { level: lv })} label={t('editor.level')} format={(v) => `Lv.${v}`} accent="var(--el-wind)" />
          <div className={styles.controlRow}>
            <span className={styles.controlLabel}>{t('editor.source')}</span>
            <Segmented
              size="sm"
              value={member.kibo.sourceLevel ?? 0}
              onChange={(sourceLevel) => teamActions.updateKibo(position, { sourceLevel })}
              ariaLabel={t('editor.source')}
              options={ROMAN.map((numeral, i) => ({ value: i, label: i === 0 ? t('editor.sourceInitial') : numeral }))}
            />
          </div>
          <div className={styles.controlRow}>
            <span className={styles.controlLabel}>{t('editor.skillLevel')}</span>
            <Segmented
              size="sm"
              value={member.kibo.skillLevel ?? 0}
              onChange={(v) => teamActions.updateKibo(position, { skillLevel: v || null })}
              ariaLabel={t('editor.skillLevel')}
              options={[{ value: 0, label: `${t('editor.skillAuto')} · Lv.${kiboSkillLevel(kibo, member.kibo.sourceLevel)}` }, ...[1, 2, 3, 4, 5].map((n) => ({ value: n, label: `Lv.${n}` }))]}
            />
          </div>
          <ul className={styles.values}>
            {Object.keys(kibo.skills).map((key) => (
              <li key={key}>
                <span>{gearSkillLabel(key, kibo.id).label}</span>
                <strong>{gearValueText(key, kiboFieldValue(kibo, key, level, member.kibo.level))}</strong>
              </li>
            ))}
          </ul>
        </Block>
      ) : (
        <EmptyNote>{t('common.none')}</EmptyNote>
      )}
      {kibo && catalog.potentialTiers.length > 0 && (
        <Block
          title={t('editor.potential')}
          aside={
            !isTopPotential(member.kibo) && (
              <Button variant="ghost" size="sm" icon="refresh" onClick={() => teamActions.resetKiboPotential(position)}>
                {t('editor.potentialTop', { grade: catalog.potentialTiers.at(-1).grade })}
              </Button>
            )
          }
        >
          <KiboPotential kibo={kibo} build={member.kibo} catalog={catalog} onChange={(field, grade) => teamActions.setKiboPotential(position, field, grade)} />
        </Block>
      )}
      {kibo && <Factors position={position} member={member} kibo={kibo} catalog={catalog} />}
      <Block title={t('editor.kibo')}>
        <KiboPicker position={position} member={member} catalog={catalog} />
      </Block>
    </>
  );
}

/** The element of a kibo's own hits, and the second element it counts as having. */
export function KiboElements({ kibo }) {
  return [kibo.element, kibo.secondaryElement]
    .filter((el) => el && el !== 'none')
    .map((el, i) => (
      <Chip key={el} className={`${styles.elementChip} ${i ? styles.secondaryElement : ''}`}>
        <ElementIcon element={el} size={13} title={false} />
        {elementLabel(el)}
      </Chip>
    ));
}

/**
 * The kibo's factors: exactly one innate factor, its first candidate until another is
 * picked, and at most one flash factor, none until one is picked.
 */
function Factors({ position, member, kibo, catalog }) {
  const initial = factorChoices(kibo, 'initial', catalog);
  const flash = factorChoices(kibo, 'flash', catalog);
  const set = (slot) => (factorId) => teamActions.setKiboFactor(position, slot, factorId);
  return (
    <>
      {initial.length > 0 && (
        <Block title={t('editor.initialFactor')}>
          <FactorPicker factors={initial} value={member.kibo.initial} onChange={set('initial')} />
        </Block>
      )}
      {flash.length > 0 && (
        <Block
          title={t('editor.flashFactor')}
          className={styles.factorBlock}
          aside={
            member.kibo.flash && (
              <Button variant="ghost" size="sm" icon="close" onClick={() => set('flash')(null)}>
                {t('editor.unequip')}
              </Button>
            )
          }
        >
          <FactorPicker optional factors={flash} value={member.kibo.flash} onChange={set('flash')} />
        </Block>
      )}
    </>
  );
}

function KiboPicker({ position, member, catalog }) {
  const [query, setQuery] = useState('');
  const list = catalog.kibo.filter((k) => !query || k.name.includes(query.trim()) || k.activeSkill?.includes(query.trim()));
  return (
    <div className={styles.picker}>
      <SearchField value={query} onChange={setQuery} placeholder={t('common.search')} className={styles.search} />
      <div className={styles.kiboGrid}>
        {list.map((k) => {
          const selected = member.kibo?.id === k.id;
          return (
            <button key={k.id} type="button" className={`${styles.kiboTile} ${selected ? styles.selected : ''}`} onClick={() => teamActions.setKibo(position, k.id)} aria-pressed={selected} title={[k.name, k.activeSkill, k.cooldown != null && t('editor.cooldown', { n: trim(k.cooldown / 1000, 1) })].filter(Boolean).join(' · ')}>
              <Portrait src={k.portrait} name={k.name} size={56} />
              <span className={styles.kiboName}>{k.name}</span>
              <span className={styles.kiboStars}>{k.rarity}</span>
            </button>
          );
        })}
      </div>
    </div>
  );
}
