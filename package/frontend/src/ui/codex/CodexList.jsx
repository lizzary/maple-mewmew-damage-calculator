import { useMemo, useRef, useState } from 'react';
import { t } from '../../i18n/index.js';
import { ELEMENTS, ITEM_RARITIES, ITEM_SLOTS, ROLES, WEAPON_SLOT } from '../../data/catalog.js';
import { elementLabel, itemSlotLabel, rarityLabel, roleLabel, statLabel } from '../../data/labels.js';
import { statText } from '../calculator/team/values.js';
import { ItemPortrait, Portrait, SpiritPortrait } from '../kit/Portrait.jsx';
import { SearchField } from '../kit/Bits.jsx';
import { Icon } from '../icons/Icon.jsx';
import { ElementIcon, RoleIcon } from '../icons/ElementIcon.jsx';
import { FilterChips } from '../calculator/team/editorParts.jsx';
import styles from './CodexList.module.css';

export function CodexList({ tab, entries, catalog, selected, onSelect }) {
  const [query, setQuery] = useState('');
  const [filterA, setFilterA] = useState(null);
  const [filterB, setFilterB] = useState(null);
  const list = useRef(null);

  const q = query.trim();
  const filtered = useMemo(
    () =>
      entries.filter((entry) => {
        if (q && !entry.name.includes(q) && !String(entry.id).includes(q.toLowerCase()) && !(entry.set ?? '').includes(q) && !(entry.activeSkill ?? '').includes(q)) return false;
        if (tab === 'characters') return (!filterA || entry.elements.includes(filterA)) && (!filterB || entry.role === filterB);
        if (tab === 'spirits') return (!filterA || entry.rarity === filterA) && (filterB == null || (filterB === '' ? !entry.role : entry.role === filterB));
        if (tab === 'items') return (!filterA || entry.slot === filterA) && (!filterB || (filterA === WEAPON_SLOT ? entry.rarity === filterB : entry.set === filterB));
        return true;
      }),
    [entries, q, tab, filterA, filterB],
  );

  const onKeyDown = (e) => {
    if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
    e.preventDefault();
    const index = filtered.findIndex((x) => x.id === selected);
    const next = filtered[Math.min(filtered.length - 1, Math.max(0, index + (e.key === 'ArrowDown' ? 1 : -1)))];
    if (next) {
      onSelect(next.id);
      requestAnimationFrame(() => list.current?.querySelector(`[data-id="${CSS.escape(next.id)}"]`)?.scrollIntoView({ block: 'nearest' }));
    }
  };

  return (
    <aside className={styles.panel}>
      <div className={styles.controls}>
        <SearchField value={query} onChange={setQuery} placeholder={t('common.search')} />
        {tab === 'characters' && (
          <>
            <FilterChips iconOnly allLabel={t('common.all')} value={filterA} onChange={setFilterA} options={ELEMENTS.filter((el) => entries.some((c) => c.elements.includes(el))).map((el) => ({ value: el, label: elementLabel(el), icon: <ElementIcon element={el} size={13} title={false} /> }))} />
            <FilterChips allLabel={t('common.all')} value={filterB} onChange={setFilterB} options={ROLES.map((r) => ({ value: r, label: roleLabel(r), icon: <RoleIcon role={r} size={13} /> }))} />
          </>
        )}
        {tab === 'spirits' && (
          <>
            <FilterChips allLabel={t('common.all')} value={filterA} onChange={setFilterA} options={['金色', '紫色'].map((r) => ({ value: r, label: r }))} />
            <FilterChips allLabel={t('common.all')} value={filterB} onChange={setFilterB} options={[...ROLES.map((r) => ({ value: r, label: roleLabel(r) })), { value: '', label: t('editor.passiveAny') }]} />
          </>
        )}
        {tab === 'items' && (
          <>
            <FilterChips
              allLabel={t('common.all')}
              value={filterA}
              onChange={(slot) => {
                // Weapons have a rarity and no set, so the second row changes meaning.
                if ((slot === WEAPON_SLOT) !== (filterA === WEAPON_SLOT)) setFilterB(null);
                setFilterA(slot);
              }}
              options={ITEM_SLOTS.map((s) => ({ value: s, label: itemSlotLabel(s), icon: <Icon name={s} size={13} /> }))}
            />
            <FilterChips
              allLabel={t('common.all')}
              value={filterB}
              onChange={setFilterB}
              options={filterA === WEAPON_SLOT ? ITEM_RARITIES.map((r) => ({ value: r, label: rarityLabel(r) })) : catalog.sets.map((s) => ({ value: s.name, label: s.name }))}
            />
          </>
        )}
      </div>
      <div className={styles.list} ref={list} role="listbox" tabIndex={0} onKeyDown={onKeyDown} aria-label={t(`codex.tabs.${tab}`)}>
        {filtered.length === 0 && <p className={styles.none}>{t('common.empty')}</p>}
        {tab === 'items'
          ? groupItems(filtered).map(({ key, weapon, items }) => (
              <div key={key} className={styles.group}>
                <div className={styles.groupHead}>
                  <Icon name={weapon ? 'weapon' : 'set'} size={13} />
                  {weapon ? t('editor.rarityWeapons', { rarity: rarityLabel(key) }) : key}
                  <span>{items.length}</span>
                </div>
                {items.map((entry) => (
                  <Row key={entry.id} entry={entry} tab={tab} selected={entry.id === selected} onSelect={onSelect} />
                ))}
              </div>
            ))
          : filtered.map((entry) => <Row key={entry.id} entry={entry} tab={tab} selected={entry.id === selected} onSelect={onSelect} />)}
      </div>
    </aside>
  );
}

/** Weapons by rarity, then armour by set, in catalog order. */
function groupItems(items) {
  const groups = new Map();
  for (const item of items) {
    const key = item.weapon ? item.rarity : item.set;
    if (!groups.has(key)) groups.set(key, { key, weapon: item.weapon, items: [] });
    groups.get(key).items.push(item);
  }
  return [...groups.values()];
}

function Row({ entry, tab, selected, onSelect }) {
  return (
    <button type="button" role="option" aria-selected={selected} data-id={entry.id} className={`${styles.row} ${selected ? styles.selected : ''}`} onClick={() => onSelect(entry.id)}>
      {tab === 'characters' && (
        <>
          <Portrait src={entry.portrait} name={entry.name} element={entry.element} size={36} />
          <span className={styles.name}>{entry.name}</span>
          <span className={styles.meta}>
            {entry.elements.map((el) => (
              <ElementIcon key={el} element={el} size={13} title={false} />
            ))}
            <RoleIcon role={entry.role} size={13} />
          </span>
        </>
      )}
      {tab === 'spirits' && (
        <>
          <SpiritPortrait spirit={entry} size={36} />
          <span className={styles.name}>{entry.name}</span>
          <span className={styles.meta}>{roleLabel(entry.role)}</span>
        </>
      )}
      {tab === 'kibo' && (
        <>
          <Portrait src={entry.portrait} name={entry.name} size={36} />
          <span className={styles.name}>
            {entry.name}
            <span className={styles.sub}>{entry.activeSkill}</span>
          </span>
          <span className={styles.stars}>{entry.rarity}</span>
        </>
      )}
      {tab === 'items' && (
        <>
          <ItemPortrait item={entry} size={36} />
          <span className={styles.name}>
            {entry.name}
            <span className={styles.sub}>{entry.weapon && entry.primary ? `${statLabel(entry.primary)} ${statText(entry.primary, entry.main[entry.primary])}` : itemSlotLabel(entry.slot)}</span>
          </span>
          {entry.element && <ElementIcon element={entry.element} size={13} />}
        </>
      )}
    </button>
  );
}
