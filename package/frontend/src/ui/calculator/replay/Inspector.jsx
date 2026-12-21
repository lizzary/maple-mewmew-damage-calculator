import { useMemo, useState } from 'react';
import { t, tOr } from '../../../i18n/index.js';
import { stateAt } from '../../../data/replay.js';
import { floorTenth, number, percent } from '../../../data/format.js';
import { panelLabel } from '../../../data/labels.js';
import { usePlayback } from '../../../bridge/playback.js';
import { Portrait } from '../../kit/Portrait.jsx';
import { NumberText } from '../../kit/NumberText.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { EffectChip } from './EffectChip.jsx';
import { useFrameIndex, useTimeLeft } from './useReplayTime.js';
import styles from './Inspector.module.css';

const KEY_STATS = ['attack', 'critRate', 'critDamage', 'overlimit'];
const MORE_STATS = ['defense', 'damageBonus', 'elementalBonus', 'overlimitCritRate', 'penetration', 'vulnerability', 'defenseReduction', 'energyRecharge', 'attackEnergyRecharge', 'autoEnergyRecharge', 'healingBonus', 'breakEfficiency', 'breakTaken', 'cooldownReduction', 'baseAttack'];
const PERCENT = new Set(['critRate', 'critDamage', 'overlimitCritRate', 'damageBonus', 'elementalBonus', 'penetration', 'vulnerability', 'defenseReduction', 'energyRecharge', 'attackEnergyRecharge', 'autoEnergyRecharge', 'healingBonus', 'breakEfficiency', 'breakTaken', 'cooldownReduction']);
/** Fields the backend leaves out of a panel while they are zero. */
const WHEN_SET = new Set(['attackEnergyRecharge', 'autoEnergyRecharge']);

/** A kibo's own sheet: its key stats first, then the rest while they are set (a shield only while it has one). */
const KIBO_KEY_STATS = ['attack', 'critRate', 'critDamage', 'overlimit'];
const KIBO_MORE_STATS = ['overlimitCritRate', 'breakPower', 'damageBonus', 'elementalBonus', 'penetration', 'breakEfficiency', 'energyRecharge', 'attackEnergyRecharge', 'autoEnergyRecharge', 'maxHp', 'shield', 'defense'];
/** A kibo's own recharge rates start from a few hundredths of a percent, so they keep two decimals. */
const KIBO_FINE = new Set(['energyRecharge', 'attackEnergyRecharge', 'autoEnergyRecharge']);

const statValue = (field, value) => (PERCENT.has(field) ? percent(value, 1) : number(value));
/** Energy to a tenth, rounded down (floorTenth): 99.96 is not yet the full gauge a skill needs. */
const energyText = (energy) => number(floorTenth(energy), 1);

export function Inspector({ replay }) {
  const frameIndex = useFrameIndex(replay);
  const state = useMemo(() => stateAt(replay, 0, frameIndex), [replay, frameIndex]);
  return (
    <div className={styles.inspector}>
      {state.members.map((m) => (
        <MemberCard key={m.position} member={m} info={replay.memberAt[m.position]} active={state.active === m.position} replay={replay} />
      ))}
    </div>
  );
}

function MemberCard({ member, info, active, replay }) {
  const [open, setOpen] = useState(false);
  const p = member.panel;
  const slot = member.position + 1;
  const total = replay.total || 1;
  return (
    <article className={`${styles.card} ${active ? styles.active : ''}`} style={{ '--slot': `var(--slot-${slot})`, '--slot-soft': `var(--slot-${slot}-soft)`, '--slot-ink': `var(--slot-${slot}-ink)` }}>
      <header className={styles.head}>
        <Portrait src={info.portrait} name={info.name} element={info.element} size={36} ring={active ? `var(--slot-${slot})` : undefined} />
        <div className={styles.who}>
          <span className={styles.name}>
            {info.name}
            {active && <span className={styles.onField}>{t('team.active')}</span>}
          </span>
          <span className={styles.dealt}>
            <NumberText value={member.damage} format={(v) => number(v)} duration={260} />
            <span className={styles.share}>{percent(member.damage / total, 1)}</span>
          </span>
        </div>
      </header>
      <div className={styles.meters}>
        <Meter icon="energy" label={t('replay.energy')} value={member.energy / 100} text={energyText(member.energy)} color="var(--maple-500)" />
        <Meter icon="heart" label={t('replay.hp')} value={1} text={number(p.maxHp)} color="#e48a7a" extra={p.shield > 0 ? p.shield / p.maxHp : 0} extraText={p.shield > 0 ? `+${number(p.shield)}` : null} />
        {info.kibo && (
          <div className={styles.kiboBlock}>
            <div className={styles.kibo} title={info.kibo.name}>
              <Icon name="paw" size={14} />
              <span className={styles.kiboName}>{info.kibo.name}</span>
              <span className={styles.kiboDealt}>
                <NumberText value={member.kiboDamage} format={(v) => number(v)} duration={260} />
              </span>
            </div>
            {/* Its own energy, under its name: the signature move needs the gauge full. */}
            {member.kibo?.maxEnergy && (
              <Meter label={t('replay.kiboEnergy', { name: info.kibo.name })} value={member.kibo.energy / member.kibo.maxEnergy} text={energyText(member.kibo.energy)} color="var(--berry-500)" />
            )}
          </div>
        )}
      </div>
      <dl className={styles.stats}>
        {KEY_STATS.map((field) => (
          <div key={field}>
            <dt>{panelLabel(field)}</dt>
            <dd>
              <NumberText value={p[field]} format={(v) => statValue(field, v)} duration={260} />
            </dd>
          </div>
        ))}
      </dl>
      {open && (
        <dl className={`${styles.stats} ${styles.more}`}>
          {MORE_STATS.filter((field) => !WHEN_SET.has(field) || p[field]).map((field) => (
            <div key={field}>
              <dt>{panelLabel(field)}</dt>
              <dd>{statValue(field, p[field])}</dd>
            </div>
          ))}
        </dl>
      )}
      {open && member.kibo && <KiboSheet kibo={member.kibo} name={info.kibo?.name ?? ''} />}
      <button type="button" className={styles.toggle} onClick={() => setOpen((o) => !o)} aria-expanded={open}>
        {t('replay.allStats')}
        <Icon name={open ? 'chevronUp' : 'chevronDown'} size={14} />
      </button>
      <Cooldowns cooldowns={member.cooldowns} />
      <div className={styles.effects}>
        {member.effects.length ? member.effects.map((effect) => <EffectChip key={effect.id} effect={effect} replay={replay} />) : <span className={styles.none}>{t('replay.noBuffs')}</span>}
      </div>
    </article>
  );
}

/** The kibo's own panel at this moment: what its hits read, apart from its partner's. */
function KiboSheet({ kibo, name }) {
  const sheet = { ...kibo.panel, breakPower: kibo.breakPower };
  const fields = [...KIBO_KEY_STATS, ...KIBO_MORE_STATS.filter((field) => sheet[field])];
  return (
    <div className={styles.kiboSheet}>
      <span className={styles.kiboSheetTitle}>
        <Icon name="paw" size={13} />
        {t('replay.kiboStats', { name })}
      </span>
      <dl className={styles.stats}>
        {fields.map((field) => (
          <div key={field}>
            <dt>{panelLabel(field)}</dt>
            <dd>{KIBO_FINE.has(field) ? percent(sheet[field], 2) : statValue(field, sheet[field])}</dd>
          </div>
        ))}
      </dl>
    </div>
  );
}

/** A gauge with its icon; one without an icon keeps the place, so its track lines up with the rest. */
function Meter({ icon, label, value, text, color, extra = 0, extraText }) {
  return (
    <div className={styles.meter} title={label}>
      {icon ? <Icon name={icon} size={14} /> : <span aria-hidden="true" />}
      <span className={styles.meterTrack}>
        <span className={styles.meterFill} style={{ width: `${Math.max(0, Math.min(1, value)) * 100}%`, background: color }} />
        {extra > 0 && <span className={styles.meterExtra} style={{ width: `${Math.min(1, extra) * 100}%` }} />}
      </span>
      <span className={styles.meterText}>
        {text}
        {extraText && <span className={styles.shieldText}>{extraText}</span>}
      </span>
    </div>
  );
}

/** The cooldowns still running, read against the playhead itself rather than a coarse time (see useTimeLeft). */
function Cooldowns({ cooldowns }) {
  const running = usePlayback((s) => cooldowns.some((c) => c.until > s.time));
  if (!running) return null;
  return (
    <div className={styles.cooldowns}>
      <Icon name="clock" size={13} />
      {cooldowns.map((c) => (
        <Cooldown key={c.key} cooldown={c} />
      ))}
    </div>
  );
}

/** One cooldown; it repaints only when the tenth of a second it shows goes by. */
function Cooldown({ cooldown }) {
  const left = useTimeLeft(cooldown.until);
  if (left <= 0) return null;
  return (
    <span className={styles.cooldown} style={{ '--fraction': Math.min(1, (left * 1000) / cooldown.total) }}>
      <span className={styles.cdDial} />
      {tOr(`action.${cooldown.key}`, t('replay.innerCooldown'))}
      <span className={styles.cdTime}>{left.toFixed(1)}s</span>
    </span>
  );
}
