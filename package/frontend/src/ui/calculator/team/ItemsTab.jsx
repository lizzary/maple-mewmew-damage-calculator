import { useState } from 'react';
import { t, tOr } from '../../../i18n/index.js';
import { ARMOR_SLOTS, ELEMENTS, ITEM_RARITIES, WEAPON_SLOT } from '../../../data/catalog.js';
import { elementBonusLabel, elementLabel, itemSlotLabel, rarityLabel, statLabel } from '../../../data/labels.js';
import { itemElementBonus, itemMainStats, memberAffixes, setBonuses, setsByWorn, weaponFits } from '../../../data/team.js';
import { percent } from '../../../data/format.js';
import { teamActions, prefActions, useItemColumns } from '../../../bridge/session.js';
import { Segmented } from '../../kit/Segmented.jsx';
import { Stars } from '../../kit/Stars.jsx';
import { Button } from '../../kit/Button.jsx';
import { ItemPortrait } from '../../kit/Portrait.jsx';
import { Tooltip } from '../../kit/Tooltip.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { ElementIcon } from '../../icons/ElementIcon.jsx';
import { Block, FilterChips } from './editorParts.jsx';
import { statText } from './values.js';
import { QUALITY_COLOR, RARITY_TONE } from './quality.js';
import styles from './GearTabs.module.css';

/** "攻击加成 +4.5%" from an affix name and its two curve columns. */
export function affixDescription(name, [a, b]) {
  const text = tOr(`glossary.affix.${name}.text`, name);
  const kindA = tOr(`glossary.affix.${name}.a`, 'flat');
  const kindB = tOr(`glossary.affix.${name}.b`, 'flat');
  const show = (value, kind) => (kind === 'pct' ? percent(value, 2) : `${Math.round(value * 100) / 100}`);
  return text.replace('{a}', show(a, kindA)).replace('{b}', show(b, kindB));
}

/** The extra effect an affix gains at its threshold level, or ''. */
export const affixBonus = (name) => tOr(`glossary.affix.${name}.bonus`, '');

/** "攻击加成 30%" or "攻击 268 · 暴击率 10.7%": an item's legendary main stats in one line. */
export function mainStatSummary(item) {
  return Object.entries(item.main)
    .filter(([, value]) => value)
    .map(([field, value]) => `${statLabel(field)} ${statText(field, value)}`)
    .join(' · ');
}

/** A small "金色" / "紫色" tag in the rarity's colour. */
export function RarityTag({ rarity }) {
  const tone = RARITY_TONE[rarity] ?? RARITY_TONE.金色;
  return (
    <span className={styles.rarity} style={{ background: tone.tagFill, color: tone.tagInk }}>
      {rarityLabel(rarity)}
    </span>
  );
}

export function ItemsTab({ position, member, catalog }) {
  const [picking, setPicking] = useState(null);
  const columns = useItemColumns();
  const sets = setBonuses(member, catalog).filter((s) => s.two);
  const affixes = memberAffixes(member, catalog);
  const character = catalog.character[member.id];
  const slot = (key) => (
    <ItemSlot
      key={key}
      slot={key}
      position={position}
      member={member}
      character={character}
      catalog={catalog}
      picking={picking === key}
      columns={columns}
      onPick={(open) => setPicking(open ? key : null)}
    />
  );
  return (
    <>
      <div className={styles.slotList}>
        {slot(WEAPON_SLOT)}
        <div className={styles.armor}>{ARMOR_SLOTS.map(slot)}</div>
      </div>
      {sets.length > 0 && (
        <Block title={t('editor.setBonus')}>
          <div className={styles.sets}>
            {sets.map((set) => (
              <div key={set.name} className={styles.setCard}>
                <div className={styles.setHead}>
                  <Icon name="set" size={16} />
                  <span>{set.name}</span>
                  <span className={styles.setCount}>{t('editor.pieces', { n: set.count })}</span>
                </div>
                <p className={set.two ? styles.on : styles.off}>
                  <span className={styles.piece}>{t('editor.twoPiece')}</span>
                  {tOr(`glossary.set.${set.name}.two`, '')}
                </p>
                <p className={set.four ? styles.on : styles.off}>
                  <span className={styles.piece}>{t('editor.fourPiece')}</span>
                  {tOr(`glossary.set.${set.name}.four`, '')}
                </p>
              </div>
            ))}
          </div>
        </Block>
      )}
      {affixes.length > 0 && (
        <Block title={t('editor.affixes')}>
          <AffixList affixes={affixes} />
        </Block>
      )}
    </>
  );
}

function ItemSlot({ slot, position, member, character, catalog, picking, columns, onPick }) {
  const piece = member.items[slot];
  const item = piece && catalog.item[piece.id];
  const color = item ? (QUALITY_COLOR[piece.quality] ?? QUALITY_COLOR.传奇) : null;
  const elementBonus = item ? itemElementBonus(item, piece.quality, catalog) : 0;
  const fits = item?.weapon && weaponFits(item, character);
  return (
    <section className={`${styles.itemSlot} ${item ? styles.itemFilled : ''} ${slot === WEAPON_SLOT ? styles.weaponSlot : ''}`}>
      <header className={styles.itemHead}>
        {item ? (
          <ItemPortrait item={item} size={40} tint={color.fill} ink={color.ink} />
        ) : (
          <span className={styles.slotIcon}>
            <Icon name={slot} size={18} />
          </span>
        )}
        <div className={styles.itemTitle}>
          <span className={styles.slotName}>{itemSlotLabel(slot)}</span>
          {item ? (
            <span className={styles.itemName}>
              <span className={styles.itemNameText}>{item.name}</span>
              {item.weapon ? <RarityTag rarity={item.rarity} /> : <span className={styles.itemSet}>{item.set}</span>}
            </span>
          ) : null}
        </div>
        <div className={styles.itemActions}>
          {item && <Button variant="ghost" size="sm" icon="close" onClick={() => teamActions.setItem(position, slot, null)} aria-label={t('editor.unequip')} />}
          {picking && <ColumnsToggle value={columns} />}
          <Button variant={item ? 'secondary' : 'soft'} size="sm" icon={picking ? 'chevronUp' : item ? 'swap' : 'plus'} onClick={() => onPick(!picking)}>
            {picking ? t('common.less') : item ? t('editor.change') : t('editor.pick', { slot: itemSlotLabel(slot) })}
          </Button>
        </div>
      </header>
      {item && (
        <div className={styles.itemBody}>
          <div className={styles.itemStats}>
            <span className={styles.enhance}>{t('editor.enhance', { n: item.level })}</span>
            {itemMainStats(item, piece.quality, catalog).map((s) => (
              <span key={s.field} className={styles.mainStat}>
                {statLabel(s.field)} <strong>{statText(s.field, s.value)}</strong>
              </span>
            ))}
            {elementBonus > 0 && (
              <span className={styles.mainStat}>
                <ElementIcon element={item.element} size={13} title={false} />
                {elementBonusLabel(item.element)} <strong>{percent(elementBonus, 1)}</strong>
                {fits && <span className={styles.fitTag}>{t('editor.sameElement')}</span>}
              </span>
            )}
          </div>
          <div className={styles.itemControls}>
            <Segmented
              size="sm"
              value={piece.quality}
              onChange={(quality) => teamActions.updateItem(position, slot, { quality })}
              ariaLabel={t('editor.quality')}
              options={catalog.qualities.map((q) => ({ value: q.name, label: q.name, title: `×${q.factor}` }))}
            />
            <Stars value={piece.stars ?? 0} max={item.maxStars} onChange={(stars) => teamActions.updateItem(position, slot, { stars })} label={t('editor.stars')} />
          </div>
        </div>
      )}
      {picking &&
        (slot === WEAPON_SLOT ? (
          <WeaponPicker position={position} current={piece?.id} character={character} catalog={catalog} columns={columns} onDone={() => onPick(false)} />
        ) : (
          <ItemPicker slot={slot} position={position} member={member} catalog={catalog} columns={columns} onDone={() => onPick(false)} />
        ))}
    </section>
  );
}

/** One column or two in the pickers; the choice holds for every slot and is remembered. */
function ColumnsToggle({ value }) {
  const option = (columns, icon, label) => ({ value: columns, icon: <Icon name={icon} size={15} />, label: <span className="visually-hidden">{label}</span>, title: label });
  return (
    <Segmented
      size="sm"
      value={value}
      onChange={prefActions.setItemColumns}
      ariaLabel={t('editor.layout')}
      className={styles.columnsToggle}
      options={[option(1, 'columnsOne', t('editor.layoutSingle')), option(2, 'columnsTwo', t('editor.layoutDouble'))]}
    />
  );
}

/**
 * A group of pieces under a heading. In two columns, a group of one piece takes half a
 * row, so sets with one piece for the slot sit side by side. Given `peek`, the heading
 * shows it on hover, focus or a tap: what a set gives.
 */
function PickGroup({ title, count, peek, children }) {
  return (
    <div className={`${styles.pickGroup} ${count === 1 ? styles.pickLone : ''}`}>
      <div className={styles.pickSet}>
        {peek ? (
          <Tooltip tone="paper" touch="tap" delay={200} content={peek}>
            <span className={styles.pickSetName} tabIndex={0}>
              {title}
              <Icon name="info" size={11} className={styles.pickSetInfo} />
            </span>
          </Tooltip>
        ) : (
          title
        )}
      </div>
      {children}
    </div>
  );
}

/** What a set gives at two and at four pieces, as the glossary words it; none it has no words for. */
function setTiers(name) {
  return [
    { label: t('editor.twoPiece'), text: tOr(`glossary.set.${name}.two`, '') },
    { label: t('editor.fourPiece'), text: tOr(`glossary.set.${name}.four`, '') },
  ].filter((tier) => tier.text);
}

/** A set's bonuses, read from its heading in the piece pickers. */
function SetPeek({ name, tiers }) {
  return (
    <span className={styles.setPeek}>
      <span className={styles.setPeekName}>
        <Icon name="set" size={14} />
        {name}
      </span>
      {tiers.map((tier) => (
        <span key={tier.label} className={styles.setPeekTier}>
          <span className={styles.piece}>{tier.label}</span>
          <span>{tier.text}</span>
        </span>
      ))}
    </span>
  );
}

/** A piece to pick: one line in a single column, a two-line tile in two. */
function PickItem({ item, stat, fits = false, selected, tile, onPick }) {
  const affixes = Object.keys(item.affixes).join(' · ');
  if (tile) {
    return (
      <button type="button" className={`${styles.pickTile} ${selected ? styles.selected : ''}`} onClick={onPick} aria-pressed={selected}>
        <span className={styles.tileArt}>
          <ItemPortrait item={item} size={34} />
          {/* On a phone the tile is narrow: the tag becomes a check on the picture's corner. */}
          {fits && (
            <span className={styles.tileArtFit} aria-hidden="true">
              <Icon name="check" size={10} strokeWidth={2.6} />
            </span>
          )}
        </span>
        <span className={styles.tileText}>
          <span className={styles.tileTitle}>
            <span className={styles.pickName}>{item.name}</span>
            {item.element && <ElementIcon element={item.element} size={13} />}
            {fits && <span className={`${styles.fitTag} ${styles.tileFit}`}>{t('editor.sameElement')}</span>}
          </span>
          <span className={styles.tileDetail}>
            {stat && <span className={styles.pickStat}>{stat}</span>}
            <span className={styles.pickAffixes}>{affixes}</span>
          </span>
        </span>
      </button>
    );
  }
  return (
    <button type="button" className={`${styles.pickRow} ${selected ? styles.selected : ''}`} onClick={onPick} aria-pressed={selected}>
      <ItemPortrait item={item} size={30} />
      <span className={styles.pickName}>{item.name}</span>
      {item.element && <ElementIcon element={item.element} size={13} />}
      {stat && <span className={styles.pickStat}>{stat}</span>}
      {fits && <span className={styles.fitTag}>{t('editor.sameElement')}</span>}
      <span className={styles.pickAffixes}>{affixes}</span>
    </button>
  );
}

/** Pieces for an armour slot by set, the sets the member already wears first. */
function ItemPicker({ slot, position, member, catalog, columns, onDone }) {
  const current = member.items[slot]?.id;
  return (
    <div className={`${styles.itemPicker} ${columns === 2 ? styles.double : ''}`}>
      {setsByWorn(member, catalog).map((set) => {
        const items = set.bySlot[slot];
        if (!items?.length) return null;
        const tiers = setTiers(set.name);
        return (
          <PickGroup key={set.name} title={set.name} count={items.length} peek={tiers.length > 0 && <SetPeek name={set.name} tiers={tiers} />}>
            {items.map((item) => {
              const main = Object.entries(item.main).filter(([, v]) => v)[0];
              return (
                <PickItem
                  key={item.id}
                  item={item}
                  stat={main ? `${statLabel(main[0])} ${statText(main[0], main[1])}` : null}
                  selected={current === item.id}
                  tile={columns === 2}
                  onPick={() => {
                    teamActions.setItem(position, slot, item.id);
                    onDone();
                  }}
                />
              );
            })}
          </PickGroup>
        );
      })}
    </div>
  );
}

/**
 * Weapons by rarity. Those whose element the character has come first in each
 * group, since only their element damage bonus applies to the wearer's own hits.
 */
function WeaponPicker({ position, current, character, catalog, columns, onDone }) {
  const [element, setElement] = useState(null);
  const elements = ELEMENTS.filter((el) => catalog.weapons.some((w) => w.element === el));
  const groups = ITEM_RARITIES.map((rarity) => ({
    rarity,
    rows: catalog.weapons
      .filter((w) => w.rarity === rarity && (!element || w.element === element))
      .map((item) => ({ item, fits: weaponFits(item, character) }))
      .sort((a, b) => Number(b.fits) - Number(a.fits)),
  })).filter((group) => group.rows.length);
  return (
    <div className={`${styles.itemPicker} ${columns === 2 ? styles.double : ''}`}>
      <div className={styles.pickFilter}>
        <FilterChips
          iconOnly
          allLabel={t('common.all')}
          value={element}
          onChange={setElement}
          options={elements.map((el) => ({ value: el, label: elementLabel(el), icon: <ElementIcon element={el} size={14} title={false} /> }))}
        />
      </div>
      {groups.map(({ rarity, rows }) => (
        <PickGroup key={rarity} title={t('editor.rarityWeapons', { rarity: rarityLabel(rarity) })} count={rows.length}>
          {rows.map(({ item, fits }) => (
            <PickItem
              key={item.id}
              item={item}
              stat={mainStatSummary(item)}
              fits={fits}
              selected={current === item.id}
              tile={columns === 2}
              onPick={() => {
                teamActions.setItem(position, WEAPON_SLOT, item.id);
                onDone();
              }}
            />
          ))}
        </PickGroup>
      ))}
    </div>
  );
}

/** Combined affixes; those with a threshold show how close the build is to unlocking it. */
function AffixList({ affixes }) {
  return (
    <ul className={styles.affixes}>
      {affixes.map((affix) => {
        const bonus = affix.threshold ? affixBonus(affix.name) : '';
        return (
          <li key={affix.name}>
            <span className={styles.affixName}>{affix.name}</span>
            <span className={styles.affixLevel}>Lv.{affix.level}</span>
            <span className={styles.affixText}>{affixDescription(affix.name, affix.value)}</span>
            {bonus && (
              <span className={`${styles.affixBonus} ${affix.unlocked ? styles.unlocked : ''}`}>
                <span className={styles.pips} role="img" aria-label={`${Math.min(affix.level, affix.threshold)} / ${affix.threshold}`}>
                  {Array.from({ length: affix.threshold }, (_, i) => (
                    <span key={i} className={i < affix.level ? styles.pipOn : ''} style={{ '--i': i }} />
                  ))}
                </span>
                <span className={styles.affixGate}>
                  {affix.unlocked ? <Icon name="check" size={12} strokeWidth={2.2} /> : null}
                  {t('editor.affixUnlock', { n: affix.threshold })}
                </span>
                <span className={styles.affixBonusText}>{bonus}</span>
              </span>
            )}
          </li>
        );
      })}
    </ul>
  );
}
