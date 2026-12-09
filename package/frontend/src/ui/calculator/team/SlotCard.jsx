import { Reorder, useDragControls } from 'motion/react';
import { t } from '../../../i18n/index.js';
import { ITEM_SLOTS, WEAPON_SLOT } from '../../../data/catalog.js';
import { setBonuses, spiritPassiveActive } from '../../../data/team.js';
import { elementLabel, itemSlotLabel, rarityLabel, roleLabel } from '../../../data/labels.js';
import { ItemPortrait, Portrait, SpiritPortrait } from '../../kit/Portrait.jsx';
import { Tooltip } from '../../kit/Tooltip.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { ElementIcon, RoleIcon } from '../../icons/ElementIcon.jsx';
import { QUALITY_COLOR, ROMAN } from './quality.js';
import styles from './SlotCard.module.css';

/**
 * One team position, also an item of the team's Reorder.Group. `slot` is where the
 * card stands now, so its number and colour follow it while it is dragged. A mouse
 * drags from anywhere on the card, touch from the grip (the rest of the card still
 * scrolls the page); the keyboard grabs with Space and moves with the arrow keys.
 */
export function SlotCard({ value, slot: index, member, catalog, active, error, lifted, onOpen, onDragStart, onDragEnd, hintId }) {
  const controls = useDragControls();
  const slot = index + 1;
  const style = { '--slot': `var(--slot-${slot})`, '--slot-soft': `var(--slot-${slot}-soft)`, '--slot-ink': `var(--slot-${slot}-ink)` };

  if (!member) {
    return (
      <Reorder.Item
        as="div"
        value={value}
        drag={false}
        dragListener={false}
        role="button"
        className={`${styles.card} ${styles.empty}`}
        style={style}
        onClick={() => onOpen('character')}
        onKeyDown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), onOpen('character'))}
        aria-label={`${t('team.slot', { n: slot })} ${t('team.add')}`}
      >
        <span className={styles.badge}>{slot}</span>
        <span className={styles.addIcon}>
          <Icon name="plus" size={18} />
        </span>
        <span className={styles.addLabel}>{t('team.add')}</span>
      </Reorder.Item>
    );
  }

  const character = catalog.character[member.id];
  const spirit = member.spirit && catalog.spirit[member.spirit.id];
  const kibo = member.kibo && catalog.kiboById[member.kibo.id];
  const passive = spiritPassiveActive(member, catalog);
  const sets = setBonuses(member, catalog).filter((s) => s.two);
  const stop = (tab) => (e) => {
    e.stopPropagation();
    onOpen(tab);
  };
  const startDrag = (e) => {
    if (e.button !== 0) return;
    e.stopPropagation();
    controls.start(e);
  };

  return (
    <Reorder.Item
      as="div"
      value={value}
      dragListener={false}
      dragControls={controls}
      onDragStart={onDragStart}
      onDragEnd={onDragEnd}
      whileDrag={{ scale: 1.025 }}
      transition={{ type: 'spring', stiffness: 520, damping: 40 }}
      role="button"
      className={`${styles.card} ${active ? styles.active : ''} ${error ? styles.invalid : ''} ${lifted ? styles.lifted : ''}`}
      style={style}
      onPointerDown={(e) => e.pointerType === 'mouse' && startDrag(e)}
      onClick={() => onOpen('character')}
      // Space is the keyboard grab for reordering; Enter opens the editor.
      onKeyDown={(e) => e.key === 'Enter' && (e.preventDefault(), onOpen('character'))}
      aria-label={`${t('team.slot', { n: slot })} ${character.name}`}
      aria-describedby={hintId}
    >
      <span className={styles.grip} onPointerDown={startDrag} onClick={(e) => e.stopPropagation()} aria-hidden="true" title={t('team.dragHint')}>
        <Icon name="grip" size={16} />
      </span>
      <div className={styles.head}>
        <span className={styles.portraitWrap}>
          <Portrait src={character.portrait} name={character.name} element={character.element} size={58} />
          <span className={styles.badge}>{slot}</span>
        </span>
        <div className={styles.identity}>
          <div className={styles.nameRow}>
            <span className={styles.name}>{character.name}</span>
            {active && (
              <span className={styles.activeTag}>
                <span className={styles.pulse} />
                {t('team.active')}
              </span>
            )}
          </div>
          <div className={styles.meta}>
            {character.elements.map((el) => (
              <span key={el} className={styles.element} title={elementLabel(el)}>
                <ElementIcon element={el} size={14} title={false} />
              </span>
            ))}
            <span className={styles.role}>
              <RoleIcon role={character.role} size={14} />
              {roleLabel(character.role)}
            </span>
            <span className={styles.level}>
              {member.ascension > 0 && <span className={styles.rank}>{t('editor.rankValue', { n: member.ascension })}</span>}
              {t('common.lv', { n: member.level })}
            </span>
          </div>
        </div>
      </div>

      <div className={styles.loadout}>
        <button type="button" className={`${styles.gear} ${spirit ? '' : styles.gearEmpty}`} onClick={stop('spirit')}>
          {spirit ? <SpiritPortrait spirit={spirit} size={18} shape="round" /> : <Icon name="spirit" size={15} />}
          <span className={styles.gearName}>{spirit ? spirit.name : t('team.spirit')}</span>
          {spirit && passive === false && (
            <Tooltip content={t('editor.passiveOff')}>
              <span className={styles.warn}>
                <Icon name="warning" size={14} />
              </span>
            </Tooltip>
          )}
        </button>
        <button type="button" className={`${styles.gear} ${kibo ? '' : styles.gearEmpty}`} onClick={stop('kibo')}>
          {kibo ? <Portrait src={kibo.portrait} name={kibo.name} size={18} shape="round" /> : <Icon name="paw" size={15} />}
          <span className={styles.gearName}>{kibo ? kibo.name : t('team.kibo')}</span>
          {kibo && member.kibo.sourceLevel > 0 && <span className={styles.gearTag}>{ROMAN[member.kibo.sourceLevel]}</span>}
        </button>
        <div className={styles.sockets}>
          {ITEM_SLOTS.map((itemSlot) => {
            const piece = member.items[itemSlot];
            const item = piece && catalog.item[piece.id];
            const color = item ? (QUALITY_COLOR[piece.quality] ?? QUALITY_COLOR.传奇) : null;
            const detail = item && [itemSlotLabel(itemSlot), item.name, item.weapon ? rarityLabel(item.rarity) : item.set, piece.stars ? t('editor.starCount', { n: piece.stars }) : null];
            return (
              <Tooltip key={itemSlot} content={item ? detail.filter(Boolean).join(' · ') : itemSlotLabel(itemSlot)}>
                <button
                  type="button"
                  className={`${styles.socket} ${item ? styles.filled : ''} ${itemSlot === WEAPON_SLOT ? styles.weaponSocket : ''}`}
                  style={color ? { background: color.fill, color: color.ink } : undefined}
                  onClick={stop('items')}
                  aria-label={itemSlotLabel(itemSlot)}
                >
                  {item ? <ItemPortrait item={item} size={28} tint={color.fill} ink={color.ink} className={styles.socketArt} /> : <Icon name={itemSlot} size={15} />}
                  {piece?.stars > 0 && <span className={styles.stars}>{piece.stars}</span>}
                </button>
              </Tooltip>
            );
          })}
          {sets.map((set) => (
            <span key={set.name} className={styles.set} title={set.name}>
              {set.name}
              <span className={styles.setCount}>{set.four ? 4 : 2}</span>
            </span>
          ))}
        </div>
      </div>
      {error && (
        <p className={styles.error}>
          <Icon name="warning" size={14} />
          {error}
        </p>
      )}
    </Reorder.Item>
  );
}
