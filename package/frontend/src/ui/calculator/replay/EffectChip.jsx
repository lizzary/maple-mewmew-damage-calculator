import { t } from '../../../i18n/index.js';
import { elementLabel, modifierLabel, sourceKindLabel, targetLabel, actionLabel } from '../../../data/labels.js';
import { number, signedPercent, trim, seconds } from '../../../data/format.js';
import { effectLeft } from '../../../data/replay.js';
import { Tooltip } from '../../kit/Tooltip.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { useCoarseTime } from './useReplayTime.js';
import styles from './EffectChip.module.css';

const SOURCE_ICON = { character: 'user', spirit: 'spirit', kibo: 'paw', initial: 'factor', flash: 'factor', item: 'ring', weapon: 'weapon', set: 'set', affix: 'affix', reaction: 'reaction', unknown: 'sparkle' };

export function sourceIcon(source) {
  return SOURCE_ICON[source?.kind] ?? 'sparkle';
}

export function modifierText(m, effect) {
  const value = m.flat ? `${m.value < 0 ? '−' : '+'}${trim(Math.abs(m.value), 1)}` : signedPercent(m.value, 2);
  const scope = [effect.element && `${elementLabel(effect.element)}`, effect.actionFilter && actionLabel(effect.actionFilter), effect.kiboOnly && t('replay.kiboHit')].filter(Boolean).join('·');
  return { label: `${scope ? `${scope} ` : ''}${modifierLabel(m.field)}`, value };
}

/** Rich description of an effect for tooltips. */
export function EffectDetails({ effect, replay, now }) {
  const owner = replay.memberAt[effect.position];
  const recipient = effect.targetPosition != null ? replay.memberAt[effect.targetPosition] : null;
  const sourceName = effect.source.kind === 'reaction' ? `${elementLabel(effect.source.element)}${t('replay.marks')}` : effect.source.name;
  // Effects count down on the dungeon timer: what is left holds still through a time stop.
  const remaining = now != null ? effectLeft(replay, effect, now) : null;
  return (
    <div className={styles.details}>
      <div className={styles.detailsHead}>
        <strong>{effect.name}</strong>
      </div>
      <div className={styles.detailsRow}>
        <Icon name={sourceIcon(effect.source)} size={13} />
        <span>
          {sourceKindLabel(effect.source.kind)} · {sourceName}
          {owner ? `（${owner.name}）` : ''}
        </span>
      </div>
      {effect.modifiers.length > 0 && (
        <ul className={styles.mods}>
          {effect.modifiers.map((m) => {
            const text = modifierText(m, effect);
            return (
              <li key={m.field}>
                <span>{text.label}</span>
                <span className={styles.modValue}>{text.value}</span>
              </li>
            );
          })}
        </ul>
      )}
      {effect.shield > 0 && (
        <div className={styles.detailsRow}>
          <Icon name="shield" size={13} />
          {t('replay.event.shield', { value: number(effect.shield) })}
        </div>
      )}
      <div className={styles.detailsMeta}>
        {t('replay.effectTarget')} {recipient ? recipient.name : effect.partnerOnly && effect.target === 'team' ? t('glossary.target.teamCharacters') : targetLabel(effect.target)}
        {effect.ownerElement ? ` · ${elementLabel(effect.ownerElement)}` : ''}
        {' · '}
        {effect.duration > 0 ? t('common.seconds', { n: trim(effect.duration / 1000, 1) }) : t('replay.permanent')}
        {remaining != null && remaining > 0 ? ` · ${seconds(remaining)}` : ''}
      </div>
    </div>
  );
}

export function EffectChip({ effect, replay, compact = false }) {
  const now = useCoarseTime(100);
  const left = effectLeft(replay, effect, now);
  const remaining = left != null ? Math.max(0, left) : null;
  const fraction = remaining != null && effect.duration > 0 ? remaining / effect.duration : 1;
  const owner = replay.memberAt[effect.position];
  return (
    <Tooltip content={<EffectDetails effect={effect} replay={replay} now={now} />}>
      <span
        className={`${styles.chip} ${compact ? styles.compact : ''} ${effect.target === 'enemy' ? styles.enemy : ''}`}
        style={{ '--slot': owner ? `var(--slot-${owner.position + 1})` : 'var(--ink-3)', '--fraction': fraction }}
        tabIndex={0}
      >
        <span className={styles.icon}>
          <Icon name={sourceIcon(effect.source)} size={12} />
        </span>
        <span className={styles.name}>{effect.name}</span>
        {remaining != null ? <span className={styles.timer} aria-hidden="true" /> : <span className={styles.infinite} aria-hidden="true" />}
      </span>
    </Tooltip>
  );
}
