import { useState } from 'react';
import { t } from '../../i18n/index.js';
import { MARK_ELEMENTS } from '../../data/catalog.js';
import { elementLabel, statLabel } from '../../data/labels.js';
import { number, signedPercent, trim } from '../../data/format.js';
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
      ['奇波白字', '奇波等级属性 × 潜能倍率，暴击率另加潜能加成；源脉加成计入固定值'],
      ['奇波命中', '只读奇波自己的等级、面板、增益与属性，角色的面板与装备不转给奇波'],
    ],
  },
  {
    title: '乘区',
    rows: [
      ['等级基数 G', '500 + 5 × 攻击方等级（奇波命中取奇波等级）'],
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

// Toughness (timeline/damage.go), 星决 energy and each kibo's own energy (timeline/energy.go, kibo.go).
const BREAK_AND_ENERGY = [
  {
    title: '削韧',
    rows: [
      ['单击削韧', '(破韧值 + 额外破韧值) × 本击削韧倍率 × 0.96^max(0, 人偶等级 − 攻击方等级) × (1 + 削韧效率) × (1 + 受到的削韧) × (1 + 对应属性受到的削韧)，逐击取整；奇波命中用奇波的破韧值'],
      ['削韧效率', '含 0.6% × 地印记'],
      ['破韧', '有限韧性打空后破韧 11 秒，受到的伤害 ×1.5，期间不再削韧'],
      ['起身', '破韧结束后起身 1 秒，结束时韧性回满、趁胜追击清零'],
    ],
  },
  {
    title: '星决能量',
    rows: [
      ['自然回复', '开战后每 100 毫秒一次：在场 0.0417 点、后台 0.02084 点，再 × (1 + 自动回能效率)'],
      ['命中回复', '本击回能 × (1 + 回能效率 + 攻击回能效率)；由在场角色打出时，其余队员各得这笔的 50%'],
      ['技能回复', '点数 × (1 + 回能效率)，固定回复不受加成'],
      ['回能效率', '含 0.4% × 风印记'],
      ['星决技', '需要 100 点能量，起手时扣除，施放期间的回复留给下一次'],
    ],
  },
  {
    title: '奇波能量',
    rows: [
      ['开局', '每只奇波有自己的能量，与星决能量分开，开局满能量（100 点）'],
      ['自然回复', '开战后每 100 毫秒一次：搭档在场时为奇波每秒回能的十分之一、后台 0.02084 点，再 × (1 + 奇波自动回能效率)'],
      ['命中回复', '在场角色每次命中，每只奇波各得这一击的奇波回能 × (1 + 奇波回能效率 + 奇波攻击回能效率)'],
      ['技能回复', '点数 × (1 + 奇波回能效率)，固定回复不受加成'],
      ['特技', '需要满能量且冷却结束，起手时清空能量，施放期间的回复留给下一次；星结合击不需要也不消耗能量'],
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

      {catalog.potentialTiers.length > 0 && (
        <Section title={t('codex.potentialTiers')}>
          <ValueTable
            dense
            columns={[{ key: 'name', label: '' }, ...catalog.potentialTiers.map((tier) => ({ key: tier.grade, label: tier.grade }))]}
            rows={[
              { key: 'scale', cells: { name: t('codex.potentialScale'), ...Object.fromEntries(catalog.potentialTiers.map((tier) => [tier.grade, `×${trim(tier.multiplier, 3)}`])) } },
              { key: 'crit', cells: { name: statLabel('critRate'), ...Object.fromEntries(catalog.potentialTiers.map((tier) => [tier.grade, signedPercent(tier.critRate, 1)])) } },
            ]}
          />
        </Section>
      )}

      <Section title={t('codex.formula')}>
        <FormulaGroups groups={FORMULA} />
      </Section>

      <Section title={t('codex.breakEnergy')}>
        <FormulaGroups groups={BREAK_AND_ENERGY} />
      </Section>
    </div>
  );
}

function FormulaGroups({ groups }) {
  return groups.map((group) => (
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
  ));
}
