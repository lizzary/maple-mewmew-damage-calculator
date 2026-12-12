import { useState } from 'react';
import { t } from '../../../i18n/index.js';
import { ROLES, SPIRIT_FIELDS, tierValue } from '../../../data/catalog.js';
import { gearSkillLabel, roleLabel } from '../../../data/labels.js';
import { spiritPassiveActive } from '../../../data/team.js';
import { teamActions } from '../../../bridge/session.js';
import { LevelRuler } from '../../kit/LevelRuler.jsx';
import { Stars } from '../../kit/Stars.jsx';
import { Button } from '../../kit/Button.jsx';
import { Chip, SearchField } from '../../kit/Bits.jsx';
import { SpiritPortrait } from '../../kit/Portrait.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { RoleIcon } from '../../icons/ElementIcon.jsx';
import { Block, FilterChips, Moving, StatGrid, EmptyNote } from './editorParts.jsx';
import { gearValueText, statRows } from './values.js';
import styles from './GearTabs.module.css';

export function SpiritTab({ position, member, catalog }) {
  const spirit = member.spirit && catalog.spirit[member.spirit.id];
  const character = catalog.character[member.id];
  const passive = spiritPassiveActive(member, catalog);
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
              <span className={styles.currentMeta}>
                <Chip tone={spirit.rarity === '金色' ? 'maple' : 'berry'}>{spirit.rarity}</Chip>
                <Chip tone={passive ? 'good' : 'warn'} icon={passive ? 'check' : 'warning'}>
                  {passive ? t('editor.passiveOn') : t('editor.passiveOff')}
                </Chip>
                <span className={styles.role}>
                  {spirit.role ? <RoleIcon role={spirit.role} size={13} /> : null}
                  {roleLabel(spirit.role)}
                </span>
              </span>
            </div>
          </div>
          <LevelRuler values={spirit.levels} value={member.spirit.level} onChange={(level) => teamActions.updateSpirit(position, { level })} label={t('editor.level')} format={(v) => `Lv.${v}`} accent="var(--el-thunder)" />
          <StatGrid rows={statRows(spirit.panels[member.spirit.level], SPIRIT_FIELDS)} columns={3} />
          {spirit.maxStars > 1 && (
            <div className={styles.controlRow}>
              <span className={styles.controlLabel}>{t('editor.stars')}</span>
              <Stars value={member.spirit.stars} min={1} max={spirit.maxStars} onChange={(stars) => teamActions.setSpiritStars(position, stars)} label={t('editor.stars')} />
            </div>
          )}
          {Object.keys(spirit.skills).length > 0 && (
            <ul className={styles.values}>
              {Object.entries(spirit.skills).map(([key, values]) => {
                // Each passive value has one entry per star.
                const value = tierValue(values, member.spirit.stars);
                return (
                  <li key={key}>
                    <span>{gearSkillLabel(key).label}</span>
                    <strong>
                      <Moving value={value}>{gearValueText(key, value)}</Moving>
                    </strong>
                  </li>
                );
              })}
            </ul>
          )}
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
