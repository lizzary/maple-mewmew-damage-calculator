import { useMemo, useState } from 'react';
import { t } from '../../../i18n/index.js';
import { ELEMENTS, RANK_FIELDS, ROLES, ascensionAt } from '../../../data/catalog.js';
import { elementLabel, roleLabel, statLabel } from '../../../data/labels.js';
import { memberSkills } from '../../../data/team.js';
import { teamActions } from '../../../bridge/session.js';
import { LevelRuler } from '../../kit/LevelRuler.jsx';
import { Segmented } from '../../kit/Segmented.jsx';
import { Portrait } from '../../kit/Portrait.jsx';
import { SearchField } from '../../kit/Bits.jsx';
import { ElementIcon, RoleIcon } from '../../icons/ElementIcon.jsx';
import { Block, FilterChips, Moving, StatGrid } from './editorParts.jsx';
import { TuningNodes } from './Tuning.jsx';
import { rankIncrement } from './values.js';
import styles from './CharacterTab.module.css';

const SKILL_NAME = {
  light: (c) => c.normalAttack,
  heavy: (c) => c.actions.heavy,
  e: (c) => c.actions.e,
  q: (c) => c.actions.q,
  entry: (c) => c.actions.entry,
  exit: (c) => c.actions.exit,
};

export function CharacterTab({ position, member, catalog, team }) {
  const character = member && catalog.character[member.id];
  return (
    <>
      {character && (
        <>
          <Block title={t('editor.level')}>
            <LevelRuler values={character.levels} value={member.level} onChange={(level) => teamActions.setLevel(position, level)} label={t('editor.level')} format={(v) => `Lv.${v}`} accent={`var(--slot-${position + 1})`} />
          </Block>
          <Rank position={position} member={member} character={character} />
          <Block title={t('editor.skills')}>
            <div className={styles.skills}>
              {memberSkills(member, character).map(({ key, level }) => (
                <div key={key} className={styles.skill}>
                  <div className={styles.skillText}>
                    <span className={styles.skillKind}>{t(`glossary.skill.${key}`)}</span>
                    <span className={styles.skillName}>{SKILL_NAME[key]?.(character) ?? ''}</span>
                  </div>
                  <SkillLevel level={level} />
                </div>
              ))}
            </div>
          </Block>
          {character.tunings.length > 0 && <Tuning position={position} member={member} character={character} />}
        </>
      )}
      <Block title={character ? t('editor.character') : t('editor.chooseCharacter')}>
        <CharacterPicker position={position} catalog={catalog} team={team} />
      </Block>
    </>
  );
}

/** The rank (临阶) ruler, with the base stats the rank adds. */
function Rank({ position, member, character }) {
  const entry = ascensionAt(character, member.ascension);
  return (
    <Block title={t('editor.rank')}>
      <LevelRuler values={character.ranks} value={member.ascension} onChange={(rank) => teamActions.setAscension(position, rank)} label={t('editor.rank')} format={(v) => t('editor.rankValue', { n: v })} accent="var(--bell)" />
      <StatGrid rows={RANK_FIELDS.map((field) => ({ key: field, label: statLabel(field), value: rankIncrement(field, entry[field]) }))} columns={4} />
    </Block>
  );
}

/**
 * The tuning (定弦): the number in the heading picks it directly, and so does each node,
 * which also says what it adds.
 */
function Tuning({ position, member, character }) {
  const set = (tuning) => teamActions.setTuning(position, tuning);
  return (
    <Block
      title={t('editor.tuning')}
      aside={
        <Segmented
          size="sm"
          value={member.tuning}
          onChange={set}
          ariaLabel={t('editor.tuning')}
          className={styles.tuningPicker}
          options={[0, ...character.tunings.map((node) => node.level)].map((n) => ({ value: n, label: n }))}
        />
      }
    >
      <TuningNodes nodes={character.tunings} value={member.tuning} onChange={set} />
    </Block>
  );
}

/** A skill level the rank sets: read only, and it rises or settles as the rank moves it. */
function SkillLevel({ level }) {
  return (
    <span className={styles.level}>
      <span className={styles.levelPrefix}>Lv.</span>
      <Moving value={level} className={styles.levelValue} />
    </span>
  );
}

function CharacterPicker({ position, catalog, team }) {
  const [element, setElement] = useState(null);
  const [role, setRole] = useState(null);
  const [query, setQuery] = useState('');
  const present = useMemo(() => ELEMENTS.filter((el) => catalog.characters.some((c) => c.elements.includes(el))), [catalog]);
  const list = catalog.characters.filter(
    (c) => (!element || c.elements.includes(element)) && (!role || c.role === role) && (!query || c.name.includes(query.trim()) || c.id.includes(query.trim().toLowerCase())),
  );
  const occupied = Object.fromEntries(team.slots.map((m, i) => [m?.id, i]).filter(([id]) => id));

  return (
    <div className={styles.picker}>
      <div className={styles.filters}>
        <SearchField value={query} onChange={setQuery} placeholder={t('common.search')} className={styles.search} />
        <FilterChips
          iconOnly
          allLabel={t('common.all')}
          value={element}
          onChange={setElement}
          options={present.map((el) => ({ value: el, label: elementLabel(el), icon: <ElementIcon element={el} size={14} title={false} /> }))}
        />
        <FilterChips allLabel={t('common.all')} value={role} onChange={setRole} options={ROLES.map((r) => ({ value: r, label: roleLabel(r), icon: <RoleIcon role={r} size={14} /> }))} />
      </div>
      {list.length === 0 ? (
        <p className={styles.none}>{t('common.empty')}</p>
      ) : (
        <div className={styles.grid}>
          {list.map((c) => {
            const at = occupied[c.id];
            const here = at === position;
            const elsewhere = at != null && !here;
            return (
              <button
                key={c.id}
                type="button"
                className={`${styles.tile} ${here ? styles.current : ''}`}
                onClick={() => !here && teamActions.place(position, c.id)}
                title={elsewhere ? t('editor.swapWith', { n: at + 1 }) : c.name}
                aria-pressed={here}
              >
                <span className={styles.tilePortrait}>
                  <Portrait src={c.portrait} name={c.name} element={c.element} size={64} />
                  {elsewhere && <span className={styles.at} style={{ background: `var(--slot-${at + 1})` }}>{at + 1}</span>}
                </span>
                <span className={styles.tileName}>{c.name}</span>
                <span className={styles.tileMeta}>
                  {c.elements.map((el) => (
                    <ElementIcon key={el} element={el} size={12} title={false} />
                  ))}
                </span>
              </button>
            );
          })}
        </div>
      )}
    </div>
  );
}
