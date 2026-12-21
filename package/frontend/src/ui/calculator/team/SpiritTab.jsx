import { useState } from 'react';
import { t } from '../../../i18n/index.js';
import { ROLES, SPIRIT_FIELDS } from '../../../data/catalog.js';
import { spiritPassive } from '../../../data/descriptions.js';
import { roleLabel } from '../../../data/labels.js';
import { spiritPassiveActive } from '../../../data/team.js';
import { teamActions } from '../../../bridge/session.js';
import { useSkillTexts } from '../../../bridge/descriptions.js';
import { LevelRuler } from '../../kit/LevelRuler.jsx';
import { Stars } from '../../kit/Stars.jsx';
import { Button } from '../../kit/Button.jsx';
import { SearchField } from '../../kit/Bits.jsx';
import { Tooltip } from '../../kit/Tooltip.jsx';
import { SpiritPortrait } from '../../kit/Portrait.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { RoleIcon } from '../../icons/ElementIcon.jsx';
import { Block, FilterChips, StatGrid, EmptyNote } from './editorParts.jsx';
import { SkillCard, SkillText } from './SkillText.jsx';
import { statRows } from './values.js';
import styles from './GearTabs.module.css';

export function SpiritTab({ position, member, catalog }) {
  const texts = useSkillTexts();
  const spirit = member.spirit && catalog.spirit[member.spirit.id];
  const character = catalog.character[member.id];
  const active = spiritPassiveActive(member, catalog);
  const passive = spirit && spiritPassive(spirit, member.spirit.stars, texts);
  return (
    <>
      {spirit ? (
        <Block
          title={t('editor.spirit')}
          aside={
            <Button variant="ghost" size="sm" icon="close" onClick={() => teamActions.setSpirit(position, null)}>
              {t('editor.unequip')}
            </Button>
          }
        >
          <div className={styles.current}>
            <SpiritPortrait spirit={spirit} size={56} />
            <div className={styles.currentText}>
              <span className={styles.currentName}>{spirit.name}</span>
              <PassiveState characterRole={character.role} spiritRole={spirit.role} active={active} />
            </div>
          </div>
          <LevelRuler values={spirit.levels} value={member.spirit.level} onChange={(level) => teamActions.updateSpirit(position, { level })} label={t('editor.level')} format={(v) => `Lv.${v}`} accent="var(--el-thunder)" />
          <StatGrid rows={statRows(spirit.panels[member.spirit.level], SPIRIT_FIELDS)} columns={3} />
          {/* Stars raise only the passive's numbers, so they sit on its card. */}
          <SkillCard
            icon="passive"
            kind={t('editor.passive')}
            name={passive.name !== spirit.name ? passive.name : null}
            accent="thunder"
            muted={!active}
            meta={spirit.maxStars > 1 && <Stars value={member.spirit.stars} min={1} max={spirit.maxStars} onChange={(stars) => teamActions.setSpiritStars(position, stars)} label={t('editor.stars')} size={17} />}
          >
            {passive.description && <SkillText description={passive.description} unit="star" muted={!active} />}
          </SkillCard>
        </Block>
      ) : (
        <EmptyNote>{t('common.none')}</EmptyNote>
      )}
      <Block title={t('editor.spirit')}>
        <SpiritPicker position={position} member={member} catalog={catalog} characterRole={character.role} />
      </Block>
    </>
  );
}

/**
 * Whether the spirit's passive works for this character, said quietly: the class it asks
 * for ("通用" when any will do) after a small status light, lit while it works, a hollow
 * ring when the classes differ and only the spirit's stats count. Hover or tap says which.
 */
function PassiveState({ characterRole, spiritRole, active }) {
  const explain = !spiritRole
    ? t('editor.passiveUniversal')
    : active
      ? t('editor.passiveFits', { role: roleLabel(characterRole) })
      : t('editor.passiveMismatch', { need: roleLabel(spiritRole), role: roleLabel(characterRole) });
  return (
    <Tooltip tone="paper" touch="tap" delay={220} content={explain}>
      <span className={`${styles.passiveState} ${active ? '' : styles.passiveOff}`} tabIndex={0} role="img" aria-label={explain}>
        <span className={styles.stateLight} aria-hidden="true" />
        {spiritRole && <RoleIcon role={spiritRole} size={13} />}
        {roleLabel(spiritRole)}
      </span>
    </Tooltip>
  );
}

function SpiritPicker({ position, member, catalog, characterRole }) {
  const [rarity, setRarity] = useState(null);
  // Opens on the character's own role, the spirits whose passive works for them.
  const [role, setRole] = useState(ROLES.includes(characterRole) ? characterRole : null);
  const [query, setQuery] = useState('');
  const list = catalog.spirits
    .filter((s) => (!rarity || s.rarity === rarity) && (role == null || (role === '' ? !s.role : s.role === role)) && (!query || s.name.includes(query.trim())))
    .sort((a, b) => Number(Boolean(b.role === characterRole || !b.role)) - Number(Boolean(a.role === characterRole || !a.role)));
  return (
    <div className={styles.picker}>
      <SearchField value={query} onChange={setQuery} placeholder={t('common.search')} className={styles.search} />
      <FilterChips allLabel={t('common.all')} value={rarity} onChange={setRarity} options={['金色', '紫色'].map((r) => ({ value: r, label: r }))} />
      <FilterChips
        allLabel={t('common.all')}
        value={role}
        onChange={setRole}
        options={[...ROLES.map((r) => ({ value: r, label: roleLabel(r), icon: <RoleIcon role={r} size={14} /> })), { value: '', label: t('editor.passiveAny') }]}
      />
      <div className={styles.rows}>
        {list.map((s) => {
          const selected = member.spirit?.id === s.id;
          const fits = !s.role || s.role === characterRole;
          return (
            <button key={s.id} type="button" className={`${styles.row} ${selected ? styles.selected : ''}`} onClick={() => teamActions.setSpirit(position, s.id)} aria-pressed={selected}>
              <SpiritPortrait spirit={s} size={28} />
              <span className={styles.rowName}>{s.name}</span>
              <span className={`${styles.rowRole} ${fits ? styles.fits : ''}`}>
                {s.role ? <RoleIcon role={s.role} size={13} /> : null}
                {roleLabel(s.role)}
              </span>
              {selected && <Icon name="check" size={16} className={styles.check} />}
            </button>
          );
        })}
      </div>
    </div>
  );
}
