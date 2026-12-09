import { useEffect, useMemo, useRef } from 'react';
import { motion } from 'motion/react';
import { t } from '../../../i18n/index.js';
import { phrases } from '../../../data/sequence.js';
import { sequenceActions } from '../../../bridge/session.js';
import { Portrait } from '../../kit/Portrait.jsx';
import { Tooltip } from '../../kit/Tooltip.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { PixelMaple } from '../../mascot/PixelMaple.jsx';
import { chipLabel, seconds } from './chipLabel.js';
import styles from './Tape.module.css';

const MAX_BAR = 46;

export function Tape({ team, catalog, sequence, model, start, emptyHint }) {
  const scroller = useRef(null);
  const steps = useMemo(() => new Map((model?.steps ?? []).map((s) => [s.uid, s])), [model]);
  const groups = useMemo(() => phrases(sequence.items, start), [sequence.items, start]);

  // Keep the caret in view while typing.
  useEffect(() => {
    const caret = scroller.current?.querySelector('[data-caret]');
    caret?.scrollIntoView({ block: 'nearest', inline: 'nearest', behavior: 'smooth' });
  }, [sequence.caret, sequence.items.length]);

  if (!sequence.items.length) {
    return (
      <div className={styles.empty} ref={scroller} onClick={() => sequenceActions.setCaret(0)}>
        <span className={styles.caret} data-caret />
        <PixelMaple size={52} interactive={false} />
        <p>{emptyHint}</p>
      </div>
    );
  }

  const caretAt = (index) => sequence.caret === index && <span key={`caret-${index}`} className={styles.caret} data-caret />;
  const startMember = team.slots[start];

  return (
    <div className={styles.tape} ref={scroller}>
      {groups.map((group, g) => {
        const member = team.slots[group.position];
        const character = member && catalog.character[member.id];
        const slot = group.position + 1;
        return (
          <div key={`${g}-${group.indices[0]}`} className={styles.phrase} style={{ '--slot': `var(--slot-${slot})`, '--slot-soft': `var(--slot-${slot}-soft)`, '--slot-ink': `var(--slot-${slot}-ink)` }}>
            {group.opener == null ? (
              g === 0 && startMember && (
                <span className={styles.lead} title={t('team.starter')}>
                  <Portrait src={character?.portrait} name={character?.name} element={character?.element} size={26} shape="round" />
                </span>
              )
            ) : null}
            {group.indices.map((index) => {
              const input = sequence.items[index];
              const step = steps.get(input.uid);
              return [
                caretAt(index),
                <Chip key={input.uid} index={index} input={input} step={step} team={team} catalog={catalog} character={character} />,
              ];
            })}
            {g === groups.length - 1 && caretAt(sequence.items.length)}
          </div>
        );
      })}
    </div>
  );
}

function Chip({ index, input, step, team, catalog, character }) {
  const state = step?.state ?? 'pending';
  const duration = step && step.end != null && step.start != null ? step.end - step.start : null;
  const place = (e) => {
    const rect = e.currentTarget.getBoundingClientRect();
    const before = e.clientX - rect.left < rect.width / 2;
    sequenceActions.setCaret(before ? index : index + 1);
  };
  const remove = (e) => {
    e.stopPropagation();
    sequenceActions.removeAt(index);
  };

  if (input.action === 'switch') {
    const member = team.slots[input.position];
    const target = member && catalog.character[member.id];
    const casts = step?.casts ?? [];
    const tip = (
      <div className={styles.tip}>
        <strong>{target ? t('composer.switchTo', { name: target.name }) : t('composer.invalidSlot', { n: input.position + 1 })}</strong>
        {casts.length > 0 ? casts.map((c, i) => <span key={i}>{`${catalog.character[team.slots[c.position]?.id]?.name ?? ''} · ${c.name}`}</span>) : step?.state === 'ok' && <span>{t('composer.noTrigger')}</span>}
        {step?.start != null && <span className={styles.tipTime}>{seconds(step.start)}</span>}
        {step?.reason && <span className={styles.tipError}>{step.reason}</span>}
      </div>
    );
    return (
      <motion.span className={styles.wrap} layout="position" initial={{ scale: 0.6, opacity: 0 }} animate={{ scale: 1, opacity: 1 }} transition={{ type: 'spring', stiffness: 600, damping: 30 }}>
        <Tooltip content={tip}>
          <button
            type="button"
            className={`${styles.switch} ${styles[state]}`}
            onClick={place}
            aria-label={target ? t('composer.switchTo', { name: target.name }) : t('composer.invalidSlot', { n: input.position + 1 })}
          >
            <Icon name="swap" size={13} className={styles.switchIcon} />
            {target ? <Portrait src={target.portrait} name={target.name} element={target.element} size={26} shape="round" /> : <span className={styles.ghost}>{input.position + 1}</span>}
            {casts.length > 0 && <span className={styles.triggers}>{(casts.find((c) => c.input === 'entry') ?? casts[0]).name}</span>}
          </button>
        </Tooltip>
        <button type="button" className={styles.remove} tabIndex={-1} aria-label={t('composer.remove')} onClick={remove}>
          <Icon name="close" size={11} strokeWidth={2.4} />
        </button>
      </motion.span>
    );
  }

  const label = chipLabel(input, step, character);
  const instant = input.action === 'kibo';
  const tip = (
    <div className={styles.tip}>
      <strong>{step?.casts?.[0]?.name ?? t(`action.${input.action}`)}</strong>
      <span>{t(`action.${input.action}`)}</span>
      {step?.start != null && <span className={styles.tipTime}>{instant ? seconds(step.start) : `${seconds(step.start)} → ${seconds(step.end)}`}</span>}
      {step?.reason && <span className={styles.tipError}>{step.reason}</span>}
      {state === 'skipped' && <span className={styles.tipError}>{t('composer.notRun')}</span>}
    </div>
  );
  return (
    <motion.span className={styles.wrap} layout="position" initial={{ scale: 0.6, opacity: 0, y: 4 }} animate={{ scale: 1, opacity: 1, y: 0 }} transition={{ type: 'spring', stiffness: 600, damping: 30 }}>
      <Tooltip content={tip}>
        <button type="button" className={`${styles.chip} ${styles[state]} ${instant ? styles.instant : ''} ${styles[`a-${input.action}`]}`} onClick={place}>
          <span className={styles.chipIcon}>
            <Icon name={input.action} size={15} />
          </span>
          <span className={styles.chipText}>
            <span className={styles.chipLabel}>{label}</span>
            {!instant && <span className={styles.bar} style={{ width: duration ? Math.max(6, Math.min(MAX_BAR, (duration / 1000) * 28)) : 6 }} />}
          </span>
          {state === 'failed' && <Icon name="warning" size={14} className={styles.failIcon} />}
        </button>
      </Tooltip>
      <button type="button" className={styles.remove} tabIndex={-1} aria-label={t('composer.remove')} onClick={remove}>
        <Icon name="close" size={11} strokeWidth={2.4} />
      </button>
    </motion.span>
  );
}
