import { useMemo, useState } from 'react';
import { t } from '../../../i18n/index.js';
import { ELEMENTS, ROLES } from '../../../data/catalog.js';
import { characterSkills } from '../../../data/descriptions.js';
import { elementLabel, roleLabel } from '../../../data/labels.js';
import { teamActions, prefActions, usePrefs } from '../../../bridge/session.js';
import { useSkillTexts } from '../../../bridge/descriptions.js';
import { LevelRuler } from '../../kit/LevelRuler.jsx';
import { Segmented } from '../../kit/Segmented.jsx';
import { Portrait } from '../../kit/Portrait.jsx';
import { SearchField } from '../../kit/Bits.jsx';
import { ElementIcon, RoleIcon } from '../../icons/ElementIcon.jsx';
import { Block, DetailsToggle, FilterChips, SkillLevel } from './editorParts.jsx';
import { SkillCard, SkillText } from './SkillText.jsx';
import { TuningNodes } from './Tuning.jsx';
import styles from './CharacterTab.module.css';

export function CharacterTab({ position, member, catalog, team }) {
  const character = member && catalog.character[member.id];
  return (
    <>
      {character && (
        <>
          <Block title={t('editor.level')}>
            <LevelRuler values={character.levels} value={member.level} onChange={(level) => teamActions.setLevel(position, level)} label={t('editor.level')} format={(v) => `Lv.${v}`} accent={`var(--slot-${position + 1})`} />
          </Block>
          <Block title={t('editor.rank')}>
            <LevelRuler values={character.ranks} value={member.ascension} onChange={(rank) => teamActions.setAscension(position, rank)} label={t('editor.rank')} format={(v) => t('editor.rankValue', { n: v })} accent="var(--bell)" />
          </Block>
          <Skills member={member} character={character} />
          {character.tunings.length > 0 && <Tuning position={position} member={member} character={character} />}
        </>
      )}
      <Block title={character ? t('editor.character') : t('editor.chooseCharacter')}>
        <CharacterPicker position={position} catalog={catalog} team={team} />
      </Block>
    </>
  );
}

// The calculator's skill a group goes by, as a glyph and a kind.
const SKILL_ICON = { light: 'light', e: 'e', q: 'q', entry: 'entry', exit: 'exit', passive: 'passive' };
const kindOf = (skill) => (skill.group === 'normal' ? t('glossary.skillGroup.normal') : t(`glossary.skill.${skill.key}`));

/**
 * The skills as the game groups them, each at the level the rank sets, and the passive.
 * The heading's switch opens or folds every description; a skill's own head opens or folds
 * just that one until the switch is used again.
 */
function Skills({ member, character }) {
  const texts = useSkillTexts();
  const open = Boolean(usePrefs().skillDetails);
  // Skills opened or folded on their own, against the switch.
  const [flipped, setFlipped] = useState(() => new Set());
  const skills = characterSkills(character, member.ascension, texts);
  const flip = (group) =>
    setFlipped((set) => {
      const next = new Set(set);
      if (next.has(group)) next.delete(group);
      else next.add(group);
      return next;
    });
  return (
    <Block
      title={t('editor.skills')}
      aside={
        <DetailsToggle
          open={open}
          onChange={(next) => {
            setFlipped(new Set());
            prefActions.setSkillDetails(next);
          }}
        />
      }
    >
      <div className={styles.skills}>
        {skills.map((skill) => (
          <SkillCard
            key={skill.group}
            icon={SKILL_ICON[skill.key]}
            kind={kindOf(skill)}
            name={skill.name}
            meta={skill.level != null ? <SkillLevel level={skill.level} /> : null}
            accent={character.element}
            open={Boolean(skill.description) && open !== flipped.has(skill.group)}
            onToggle={skill.description ? () => flip(skill.group) : undefined}
          >
            <SkillText description={skill.description} />
          </SkillCard>
        ))}
      </div>
    </Block>
  );
}

/**
 * The tuning (定弦): the number in the heading picks it directly, and so does each node.
 * The heading's switch shows or folds what each node does.
 */
function Tuning({ position, member, character }) {
  const set = (tuning) => teamActions.setTuning(position, tuning);
  const details = Boolean(usePrefs().tuningDetails);
  return (
    <Block
      title={t('editor.tuning')}
      aside={
        <>
          <DetailsToggle open={details} onChange={prefActions.setTuningDetails} />
          <Segmented
            size="sm"
            value={member.tuning}
            onChange={set}
            ariaLabel={t('editor.tuning')}
            className={styles.tuningPicker}
            options={[0, ...character.tunings.map((node) => node.level)].map((n) => ({ value: n, label: n }))}
          />
        </>
      }
    >
      <TuningNodes nodes={character.tunings} value={member.tuning} onChange={set} details={details} />
    </Block>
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
