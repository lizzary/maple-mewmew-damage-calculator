import { useState } from 'react';
import { t } from '../../i18n/index.js';
import { MARK_ELEMENTS } from '../../data/catalog.js';
import { elementLabel } from '../../data/labels.js';
import { number } from '../../data/format.js';
import { LevelRuler } from '../kit/LevelRuler.jsx';
import { ElementIcon } from '../icons/ElementIcon.jsx';
import { PixelDummy } from '../mascot/PixelDummy.jsx';
import { StatGrid } from '../calculator/team/editorParts.jsx';
import { Section, ValueTable } from './parts.jsx';
import styles from './Detail.module.css';

const ANCHORS = [1, 10, 20, 30, 40, 50, 60, 70, 80, 85, 90, 100];

const FORMULA = [
  ['有效攻击', '面板攻击 × (1 + 攻击加成之和) + 固定攻击'],
  ['基础伤害', '(有效攻击 × 倍率 + 固定值) × 破韧乘数'],
  ['等级系数 G', '500 + 5 × 角色等级'],
  ['有效防御', '人偶防御 × (1 − 减防) × (1 − 穿透)'],
  ['超限强度 S', '(面板超限强度 + 固定强度) × (1 + 强度加成之和)'],
  ['共同伤害', '基础伤害 × G / (G + 有效防御) × (1 + 属性增伤) × (1 + 通用增伤) × (1 + 易伤) × (1 + S / 4000)'],
  ['普通伤害', '共同伤害 × [1 + 暴击率 × (暴击伤害 − 1)]'],
  ['超限伤害', '共同伤害 × (1 + S / 100) × (1 + 超限会心率) × (1 + 最终超限增伤)'],
  ['真实伤害', '基础伤害'],
];

export function MechanicsDetail({ catalog }) {
  const [level, setLevel] = useState(85);
  const row = catalog.target[level - 1];
  return (
    <div className={`${styles.detail} ${styles.mechanics}`}>
      <Section title={t('codex.targetTable')}>
        <div className={styles.targetHead}>
          <PixelDummy width={72} />
          <div className={styles.targetControls}>
            <LevelRuler min={1} max={100} marks={[1, 20, 40, 60, 80, 100]} value={level} onChange={setLevel} label={t('target.level')} format={(v) => `Lv.${v}`} accent="var(--el-earth)" />
            <StatGrid
              columns={3}
              rows={[
                { key: 'hp', label: t('target.hp'), value: number(row?.hp) },
                { key: 'def', label: t('target.defense'), value: number(row?.defense) },
                { key: 'tough', label: t('target.toughness'), value: number(row?.toughness) },
              ]}
            />
          </div>
        </div>
        <ValueTable
          columns={[
            { key: 'level', label: t('target.level') },
            { key: 'hp', label: t('target.hp') },
            { key: 'def', label: t('target.defense') },
            { key: 'tough', label: t('target.toughness') },
          ]}
          rows={ANCHORS.map((lv) => {
            const r = catalog.target[lv - 1];
            return { key: lv, highlight: lv === level, cells: { level: `Lv.${lv}`, hp: number(r?.hp), def: number(r?.defense), tough: number(r?.toughness) } };
          })}
        />
      </Section>

      <Section title={t('codex.marks')}>
        <ValueTable
          columns={[
            { key: 'el', label: '' },
            { key: 'hold', label: t('codex.hold'), align: 'left' },
            { key: 'burst', label: t('codex.burst'), align: 'left' },
          ]}
          rows={MARK_ELEMENTS.map((el) => ({
            key: el,
            cells: {
              el: (
                <span className={styles.markName}>
                  <ElementIcon element={el} size={14} title={false} />
                  {elementLabel(el)}
                </span>
              ),
              hold: <span className={styles.wrapText}>{t(`glossary.mark.${el}.hold`)}</span>,
              burst: <span className={styles.wrapText}>{t(`glossary.mark.${el}.burst`)}</span>,
            },
          }))}
        />
      </Section>

      <Section title={t('editor.quality')}>
        <ValueTable
          dense
          columns={[{ key: 'name', label: '' }, ...catalog.qualities.map((q) => ({ key: q.name, label: q.name }))]}
          rows={[{ key: 'factor', cells: { name: t('editor.mainStat'), ...Object.fromEntries(catalog.qualities.map((q) => [q.name, `×${q.factor}`])) } }]}
        />
      </Section>

      <Section title={t('codex.formula')}>
        <dl className={styles.formula}>
          {FORMULA.map(([term, expression]) => (
            <div key={term}>
              <dt>{term}</dt>
              <dd>{expression}</dd>
            </div>
          ))}
        </dl>
      </Section>
    </div>
  );
}
