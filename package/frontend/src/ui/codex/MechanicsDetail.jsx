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

// The damage model of timeline/damage.go, in three steps: the panel a hit reads, the
// factors it passes through, and how the three kinds of damage combine them.
const FORMULA = [
  {
    title: '面板',
    rows: [
      ['局外攻击', '白字攻击 × (1 + 局外攻击加成) + 装备固定攻击'],
      ['实时攻击', '局外攻击 × (1 + 战斗攻击加成 + 0.5% × 火印记) + 战斗固定攻击'],
      ['实时超限强度 S', '局外超限强度 × (1 + 战斗强度加成) + 战斗固定强度'],
      ['基础当量 B', '实时攻击 × 技能倍率 + 另计基础值'],
    ],
  },
  {
    title: '乘区',
    rows: [
      ['等级基数 G', '500 + 5 × 角色等级'],
      ['有效防御', '人偶防御 × max(0, 1 − 减防) × max(0, 1 − 穿透 − 0.3% × 冰印记)'],
      ['防御因子', 'G ÷ (G + 有效防御)'],
      ['属性因子', 'max(0, 1 + 全属性增伤 + 对应属性增伤 + 对应属性易伤 + 0.4% × 暗印记)'],
      ['通用因子', 'max(0, 1 + 通用增伤 + 动作增伤 + 本击增伤 + 通用易伤 + 0.4% × 水印记)，超限命中另加超限增伤'],
      ['精通因子', '1 + S ÷ 4000'],
      ['暴击期望', '1 + 暴击率 × (暴击伤害 − 1)，暴击率含 0.2% × 雷印记、取 0 至 100%，暴击伤害含 0.4% × 雷印记'],
      ['会心期望', '1 + 超限会心率，含 0.2% × 木印记、取 0 至 100%'],
      ['破韧因子', '破韧时 1.5，否则 1'],
      ['追击因子', '破韧时 1 + 10% × 趁胜追击层数（至多 6 层），否则 1'],
    ],
  },
  {
    title: '三类伤害',
    rows: [
      ['普通伤害', 'B × 防御因子 × 属性因子 × 通用因子 × 精通因子 × 暴击期望 × 破韧因子 × 追击因子'],
      ['超限伤害', 'B × 防御因子 × 属性因子 × 通用因子 × max(1, 1 + S ÷ 100) × 会心期望 × 破韧因子'],
      ['真实伤害', 'B × 精通因子 × 破韧因子 × 追击因子'],
    ],
  },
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

      <Section title={t('codex.marks')} note={t('codex.marksNote')}>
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
        {FORMULA.map((group) => (
          <div key={group.title} className={styles.group}>
            <h4 className={styles.groupTitle}>{group.title}</h4>
            <dl className={styles.formula}>
              {group.rows.map(([term, expression]) => (
                <div key={term}>
                  <dt>{term}</dt>
                  <dd>{expression}</dd>
                </div>
              ))}
            </dl>
          </div>
        ))}
      </Section>
    </div>
  );
}
