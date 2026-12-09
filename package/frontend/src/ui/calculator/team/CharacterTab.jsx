import { useMemo, useState } from 'react';
import { t } from '../../../i18n/index.js';
import { ELEMENTS, ROLES } from '../../../data/catalog.js';
import { elementLabel, roleLabel } from '../../../data/labels.js';
import { skillSpread } from '../../../data/team.js';
import { teamActions } from '../../../bridge/session.js';
import { LevelRuler } from '../../kit/LevelRuler.jsx';
import { Stepper } from '../../kit/Stepper.jsx';
import { Portrait } from '../../kit/Portrait.jsx';
import { SearchField } from '../../kit/Bits.jsx';
import { ElementIcon, RoleIcon } from '../../icons/ElementIcon.jsx';
import { Block, FilterChips, Locked } from './editorParts.jsx';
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
          <Block
            title={t('editor.skills')}
            aside={
              <>
                {character.configurable.length > 1 && <AllSkills position={position} member={member} character={character} />}
                <Locked label={t('editor.tuning')} value="0" hint={t('editor.tuningLocked')} />
              </>
            }
          >
            <div className={styles.skills}>
              {character.configurable.map((key) => (
                <div key={key} className={styles.skill}>
                  <div className={styles.skillText}>
                    <span className={styles.skillKind}>{t(`glossary.skill.${key}`)}</span>
                    <span className={styles.skillName}>{SKILL_NAME[key]?.(character) ?? ''}</span>
                  </div>
                  <Stepper value={member.skills[key] ?? 1} min={1} max={character.skills[key].length} onChange={(level) => teamActions.setSkill(position, key, level)} label={t(`glossary.skill.${key}`)} prefix="Lv." size="sm" />
                </div>
              ))}
            </div>
          </Block>
        </>
      )}
      <Block title={character ? t('editor.character') : t('editor.chooseCharacter')}>
        <CharacterPicker position={position} catalog={catalog} team={team} />
      </Block>
    </>
  );
}

/** One stepper for every skill: shows their shared level, or a dash while they differ. */
function AllSkills({ position, member, character }) {
  const { low, high, common } = skillSpread(member, character);
  const top = Math.max(...character.configurable.map((key) => character.skills[key].length));
  return (
    <span className={styles.all}>
      <span className={styles.allLabel}>{t('editor.allSkills')}</span>
      <Stepper value={common} spread={[low, high]} min={1} max={top} onChange={(level) => teamActions.setAllSkills(position, level)} label={t('editor.allSkillsLabel')} prefix="Lv." size="sm" />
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
