import { useState } from 'react';
import { t, tOr } from '../../i18n/index.js';
import { AFFIX_THRESHOLDS, affixLevelAt } from '../../data/catalog.js';
import { elementBonusLabel, elementLabel, itemSlotLabel, rarityLabel, statLabel } from '../../data/labels.js';
import { percent } from '../../data/format.js';
import { itemElementBonus, itemMainStats, weaponFits } from '../../data/team.js';
import { navigate } from '../../bridge/router.js';
import { Segmented } from '../kit/Segmented.jsx';
import { Stars } from '../kit/Stars.jsx';
import { Chip } from '../kit/Bits.jsx';
import { ItemPortrait, Portrait } from '../kit/Portrait.jsx';
import { Icon } from '../icons/Icon.jsx';
import { ElementIcon } from '../icons/ElementIcon.jsx';
import { StatGrid } from '../calculator/team/editorParts.jsx';
import { statText } from '../calculator/team/values.js';
import { affixBonus, affixDescription } from '../calculator/team/ItemsTab.jsx';
import { DetailHeader, Section, ValueTable } from './parts.jsx';
import styles from './Detail.module.css';

export function ItemDetail({ item, catalog }) {
  const [quality, setQuality] = useState('传奇');
  const [wanted, setStars] = useState(item.maxStars);
  // The mobile sheet keeps this component while the selection changes.
  const stars = Math.min(wanted, item.maxStars);
  const set = item.set ? catalog.set[item.set] : null;
  const main = itemMainStats(item, quality, catalog).map((s) => ({ key: s.field, label: statLabel(s.field), value: statText(s.field, s.value) }));
  const elementBonus = itemElementBonus(item, quality, catalog);
  if (elementBonus) main.push({ key: 'element', label: elementBonusLabel(item.element), value: percent(elementBonus, 2) });
  const affixes = Object.keys(item.affixes);
  const wielders = item.weapon ? catalog.characters.filter((c) => weaponFits(item, c)) : [];

  return (
    <div className={styles.detail}>
      <DetailHeader media={<ItemPortrait item={item} size={92} />} title={item.name}>
        {item.weapon ? (
          <Chip tone={item.rarity === '紫色' ? 'berry' : 'maple'}>{rarityLabel(item.rarity)}</Chip>
        ) : (
          <Chip tone="maple">
            <Icon name="set" size={13} />
            {item.set}
          </Chip>
        )}
        <Chip>
          <Icon name={item.slot} size={13} />
          {itemSlotLabel(item.slot)}
        </Chip>
        {item.element && (
          <Chip>
            <ElementIcon element={item.element} size={13} title={false} />
            {elementLabel(item.element)}
          </Chip>
        )}
        <Chip>{t('editor.enhance', { n: item.level })}</Chip>
      </DetailHeader>

      <Section title={t('codex.mainStatAt', { n: item.level })} aside={<Segmented size="sm" value={quality} onChange={setQuality} options={catalog.qualities.map((q) => ({ value: q.name, label: q.name, title: `×${q.factor}` }))} />}>
        <StatGrid rows={main} columns={Math.min(3, Math.max(1, main.length))} />
      </Section>

      {affixes.length > 0 && (
        <Section title={t('codex.affixAtStars', { n: stars })} aside={<Stars value={stars} max={item.maxStars} onChange={setStars} label={t('editor.stars')} />} note={t('codex.combinedHint')}>
          <ValueTable
            dense
            columns={[{ key: 'name', label: '' }, ...Array.from({ length: item.maxStars + 1 }, (_, i) => ({ key: `s${i}`, label: `${i}` }))]}
            rows={affixes.map((name) => ({
              key: name,
              cells: { name, ...Object.fromEntries(Array.from({ length: item.maxStars + 1 }, (_, i) => [`s${i}`, affixLevelAt(item, name, i) || '·'])) },
            }))}
            highlight={`s${stars}`}
          />
          <ul className={styles.rows}>
            {affixes.map((name) => {
              const level = affixLevelAt(item, name, stars);
              const curve = catalog.affixCurves[name] ?? [];
              return (
                <li key={name} className={styles.row}>
                  <span className={styles.rowLabel}>
                    {name}
                    <span className={styles.rowSub}>{level ? t('codex.affixLevel', { n: level }) : '—'}</span>
                  </span>
                  <span className={styles.rowValue}>{level ? affixDescription(name, curve[Math.min(level, curve.length) - 1] ?? [0, 0]) : '—'}</span>
                </li>
              );
            })}
          </ul>
        </Section>
      )}

      {affixes.length > 0 && (
        <Section title={t('codex.affixCurve')}>
          {affixes.map((name) => {
            const curve = catalog.affixCurves[name] ?? [];
            const bonus = affixBonus(name);
            return (
              <details key={name} className={styles.curve}>
                <summary>
                  {name}
                  <span className={styles.rowSub}>{tOr(`glossary.affix.${name}.text`, '').replace(/\{a\}|\{b\}/g, '…')}</span>
                </summary>
                <ValueTable
                  dense
                  columns={[
                    { key: 'level', label: t('common.level') },
                    { key: 'text', label: '' },
                  ]}
                  rows={curve.map((value, i) => ({ key: i, cells: { level: `Lv.${i + 1}`, text: affixDescription(name, value) } }))}
                />
                {bonus && (
                  <p className={styles.curveBonus}>
                    <span className={styles.piece}>{t('editor.affixUnlock', { n: AFFIX_THRESHOLDS[name] })}</span>
                    {bonus}
                  </p>
                )}
              </details>
            );
          })}
        </Section>
      )}

      {wielders.length > 0 && (
        <Section title={t('codex.sameElementCharacters')}>
          <div className={styles.wielders}>
            {wielders.map((c) => (
              <button key={c.id} type="button" className={styles.wielder} onClick={() => navigate(`/codex/characters/${c.id}`)}>
                <Portrait src={c.portrait} name={c.name} element={c.element} size={28} />
                {c.name}
              </button>
            ))}
          </div>
        </Section>
      )}

      {set && (
        <Section title={`${t('codex.setBonuses')} · ${set.name}`}>
          <div className={styles.setBox}>
            <p>
              <span className={styles.piece}>{t('editor.twoPiece')}</span>
              {tOr(`glossary.set.${set.name}.two`, '')}
            </p>
            <p>
              <span className={styles.piece}>{t('editor.fourPiece')}</span>
              {tOr(`glossary.set.${set.name}.four`, '')}
            </p>
          </div>
          <div className={styles.pieces}>
            {set.items.map((piece) =>
              piece.id === item.id ? (
                <span key={piece.id} className={`${styles.pieceChip} ${styles.pieceCurrent}`} aria-current="true">
                  <ItemPortrait item={piece} size={22} />
                  {piece.name}
                </span>
              ) : (
                <button key={piece.id} type="button" className={styles.pieceChip} onClick={() => navigate(`/codex/items/${piece.id}`)} title={itemSlotLabel(piece.slot)}>
                  <ItemPortrait item={piece} size={22} />
                  {piece.name}
                </button>
              ),
            )}
          </div>
        </Section>
      )}
    </div>
  );
}
