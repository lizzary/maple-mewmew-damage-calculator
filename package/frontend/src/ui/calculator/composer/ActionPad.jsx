import { useEffect, useRef, useState } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import { t } from '../../../i18n/index.js';
import { optionName } from '../../../data/composer.js';
import { countdown } from '../../../data/format.js';
import { ACTION_KEYS, MAX_ACTIONS } from '../../../data/sequence.js';
import { useReducedMotion } from '../../../bridge/ui.js';
import { Portrait } from '../../kit/Portrait.jsx';
import { Tooltip } from '../../kit/Tooltip.jsx';
import { Keycap } from '../../kit/Bits.jsx';
import { Icon } from '../../icons/Icon.jsx';
import styles from './ActionPad.module.css';

const HOLD_MS = 380;
/**
 * How long after the joint strike comes in or folds away beside them the action buttons
 * ignore presses that start (ms): one aimed at a button that has just moved lands nowhere
 * rather than on its neighbour. A press already under way, and keys, are not affected.
 */
const SETTLE_MS = 300;

/** Remaining cooldown text such as 12.0s, rounded up so it never reads 0.0s while it runs. */
const secs = (ms) => `${countdown(ms).toFixed(1)}s`;

export function ActionPad({ team, catalog, model, ready, active, onInsert, shake, compact = false, full = false }) {
  const options = model?.options;
  const cursorMember = model?.cursor?.members?.[active];
  const member = active != null ? team.slots[active] : null;
  const kibo = member?.kibo && catalog.kiboById[member.kibo.id];
  // A joint strike is offered only while the dummy's toughness gives the chance for one at the caret.
  const jointStrike = Boolean(options?.jointStrike?.open);

  // On wide screens the buttons make room for the joint strike; on phones it takes a row of its own.
  const moved = useRef(-Infinity);
  const pressedAt = useRef(-Infinity);
  const shown = useRef(jointStrike);
  useEffect(() => {
    if (shown.current === jointStrike) return;
    shown.current = jointStrike;
    if (!compact) moved.current = performance.now();
  }, [jointStrike, compact]);
  // Each pointer press is weighed once; presses from the keyboard have none.
  const press = (...args) => {
    const since = pressedAt.current - moved.current;
    pressedAt.current = -Infinity;
    if (since >= 0 && since < SETTLE_MS) return;
    onInsert(...args);
  };

  const actionState = (action) => {
    // A full rotation blocks every input before the next check comes back.
    if (full) return { option: { ok: false, reason: t('composer.full', { n: MAX_ACTIONS }) }, blocked: true, name: null };
    const option = options?.[action];
    const blocked = ready && option && !option.ok;
    return { option, blocked, name: optionName(option) };
  };

  // E and the kibo skill both start a cooldown when cast; the sweep shows what is left.
  const cooldown = (key) => {
    const cd = cursorMember?.cooldowns?.[key];
    return cd && cd.remaining > 0 ? { sweep: cd.remaining / cd.total, sweepText: t('composer.cooldown', { s: secs(cd.remaining) }) } : null;
  };
  // Q and the kibo skill each need a full gauge of their own, 星决 energy or the kibo's; the ring shows how full.
  const gauge = (value, full) => ({ ring: value / full, ringText: value < full ? t('composer.energy', { v: Math.floor(value) }) : null });
  const energy = cursorMember?.energy ?? 100;
  const kiboFull = cursorMember?.kiboMaxEnergy ?? 100;
  const kiboEnergy = cursorMember?.kiboEnergy ?? kiboFull;
  // Once the battle is on, a switch puts the whole team on one cooldown; each member on the bench shows it.
  const switchCooldown = model?.cursor?.switchCooldown;

  return (
    <div className={`${styles.pad} ${compact ? styles.compact : ''}`}>
      <div className={styles.switches} role="group" aria-label={t('composer.keys.switch')}>
        {[0, 1, 2].map((position) => {
          const m = team.slots[position];
          if (!m) return null;
          const c = catalog.character[m.id];
          const isActive = position === active;
          const option = options?.switch?.[position];
          const blocked = !isActive && ready && option && !option.ok;
          const cooling = isActive ? null : switchCooldown;
          const tip = (
            <div className={styles.tip}>
              <strong>{t('composer.switchTo', { name: c.name })}</strong>
              {blocked ? (
                <span>{option.reason}</span>
              ) : option?.casts?.length ? (
                option.casts.map((cast, i) => <span key={i}>{`${catalog.character[team.slots[cast.position]?.id]?.name ?? ''} · ${cast.name}`}</span>)
              ) : (
                <span>{t('composer.noTrigger')}</span>
              )}
            </div>
          );
          return (
            <Tooltip key={position} content={isActive ? c.name : tip} disabled={compact && !blocked}>
              <button
                type="button"
                className={`${styles.switch} ${isActive ? styles.switchActive : ''} ${blocked ? styles.switchBlocked : ''} ${shake === `switch-${position}` ? styles.shake : ''}`}
                style={{ '--slot': `var(--slot-${position + 1})`, '--slot-soft': `var(--slot-${position + 1}-soft)`, '--slot-ink': `var(--slot-${position + 1}-ink)` }}
                onClick={() => onInsert('switch', position)}
                aria-label={t('composer.switchTo', { name: c.name })}
                aria-pressed={isActive}
                aria-disabled={blocked || undefined}
              >
                <span className={styles.switchFace}>
                  <Portrait src={c.portrait} name={c.name} element={c.element} size={compact ? 38 : 40} shape="round" ring={isActive ? `var(--slot-${position + 1})` : undefined} />
                  {cooling && <span className={styles.sweep} style={{ '--sweep': `${(cooling.remaining / cooling.total) * 360}deg` }} />}
                </span>
                <span className={styles.switchKey}>{position + 1}</span>
                {isActive ? <span className={styles.onField}>{t('team.active')}</span> : <span className={styles.offField}>{cooling ? t('composer.cooldown', { s: secs(cooling.remaining) }) : null}</span>}
              </button>
            </Tooltip>
          );
        })}
      </div>

      <div className={styles.actions} onPointerDownCapture={() => (pressedAt.current = performance.now())}>
        <LightButton state={actionState('light')} heavy={actionState('heavy')} onInsert={press} shake={shake} compact={compact} />
        <PadButton action="heavy" state={actionState('heavy')} onInsert={press} shake={shake} compact={compact} />
        <PadButton action="e" state={actionState('e')} onInsert={press} shake={shake} compact={compact} {...cooldown('e')} />
        <PadButton action="q" state={actionState('q')} onInsert={press} shake={shake} compact={compact} {...gauge(energy, 100)} />
        {/* The cooldown is checked first, so its countdown reads before the energy still to come. */}
        <PadButton action="kibo" state={actionState('kibo')} onInsert={press} shake={shake} compact={compact} note={kibo ? null : t('composer.noKibo')} {...(kibo ? { ...gauge(kiboEnergy, kiboFull), ...cooldown('kibo') } : null)} />
        <AnimatePresence initial={false}>
          {jointStrike && <JointStrikeButton key="jointStrike" state={actionState('jointStrike')} onInsert={press} shake={shake} compact={compact} {...cooldown('jointStrike')} />}
        </AnimatePresence>
      </div>
    </div>
  );
}

/**
 * The joint strike (星结合击). It comes in beside the kibo skill while the dummy's toughness
 * gives the chance for one at the caret, F on the keyboard as in the game, and folds away
 * once the chance is gone. Wide screens open a place for it in the row; phones give it a row
 * of its own under the others, so nothing under the thumb moves.
 */
function JointStrikeButton({ state, onInsert, shake, compact, sweep = 0, sweepText }) {
  const reduced = useReducedMotion();
  const { blocked, name, option } = state;
  const label = t('action.jointStrike');
  const tip = blocked ? option?.reason : name ? `${label} · ${name}` : label;
  // --fold runs from 1, folded away with no room taken, to 0, open; the stylesheet turns it into size and spacing.
  const fold = (to, duration) => ({ '--fold': to, transition: reduced ? { duration: 0 } : { duration, ease: [0.22, 1, 0.36, 1] } });
  return (
    <Tooltip content={tip} disabled={compact && !blocked}>
      <motion.button
        type="button"
        className={`${styles.action} ${styles['a-jointStrike']} ${blocked ? styles.blocked : styles.jointReady} ${shake === 'jointStrike' ? styles.shake : ''}`}
        onClick={() => onInsert('jointStrike')}
        aria-disabled={blocked || undefined}
        aria-label={`${label}${name ? ` ${name}` : ''}`}
        initial={{ '--fold': 1 }}
        animate={fold(0, 0.28)}
        exit={fold(1, 0.2)}
      >
        <span className={styles.face}>
          {sweep > 0 && <span className={styles.sweep} style={{ '--sweep': `${sweep * 360}deg` }} />}
          <Icon name="jointStrike" size={compact ? 20 : 22} />
        </span>
        <span className={styles.label}>{label}</span>
        <span className={styles.sub}>{sweepText ?? name ?? ''}</span>
        {!compact && <Keycap className={styles.key}>{ACTION_KEYS.jointStrike}</Keycap>}
      </motion.button>
    </Tooltip>
  );
}

function PadButton({ action, state, onInsert, shake, compact, sweep = 0, sweepText, ring, ringText, note, children, ...rest }) {
  const { blocked, name, option } = state;
  const sub = sweepText ?? ringText ?? note ?? name ?? '';
  const tip = blocked ? option?.reason : name ? `${t(`action.${action}`)} · ${name}` : t(`action.${action}`);
  return (
    <Tooltip content={tip} disabled={compact && !blocked}>
      <button
        type="button"
        className={`${styles.action} ${styles[`a-${action}`]} ${blocked ? styles.blocked : ''} ${shake === action ? styles.shake : ''}`}
        onClick={() => onInsert(action)}
        aria-disabled={blocked || undefined}
        aria-label={`${t(`action.${action}`)}${name ? ` ${name}` : ''}`}
        {...rest}
      >
        <span className={styles.face}>
          {ring != null && (
            <svg className={styles.ring} viewBox="0 0 40 40" aria-hidden="true">
              <circle cx="20" cy="20" r="17" className={styles.ringTrack} />
              <circle cx="20" cy="20" r="17" className={styles.ringFill} style={{ strokeDasharray: `${Math.max(0.001, Math.min(1, ring)) * 106.8} 106.8` }} />
            </svg>
          )}
          {sweep > 0 && <span className={styles.sweep} style={{ '--sweep': `${sweep * 360}deg` }} />}
          <Icon name={action} size={compact ? 20 : 22} />
          {children}
        </span>
        <span className={styles.label}>{t(`action.${action}`)}</span>
        {!compact && <span className={styles.sub}>{sub}</span>}
        {!compact && <Keycap className={styles.key}>{ACTION_KEYS[action]}</Keycap>}
      </button>
    </Tooltip>
  );
}

/** Light attack; holding it charges a heavy attack like the game's own controls. */
function LightButton({ state, heavy, onInsert, shake, compact }) {
  const [charge, setCharge] = useState(0);
  const timer = useRef(0);
  const fired = useRef(false);
  useEffect(() => () => clearTimeout(timer.current), []);

  const down = (e) => {
    if (e.button !== 0) return;
    fired.current = false;
    setCharge(1);
    timer.current = setTimeout(() => {
      fired.current = true;
      setCharge(2);
      navigator.vibrate?.(12);
      onInsert('heavy');
      setTimeout(() => setCharge(0), 260);
    }, HOLD_MS);
  };
  const up = () => {
    clearTimeout(timer.current);
    if (charge === 1 && !fired.current) {
      setCharge(0);
      onInsert('light');
    }
  };
  const cancel = () => {
    clearTimeout(timer.current);
    if (!fired.current) setCharge(0);
  };
  const { blocked, name, option } = state;
  return (
    <Tooltip content={blocked ? option?.reason : `${t(`action.light`)}${name ? ` · ${name}` : ''} · ${t('composer.hold')}`} disabled={compact && !blocked}>
      <button
        type="button"
        className={`${styles.action} ${styles['a-light']} ${blocked ? styles.blocked : ''} ${shake === 'light' ? styles.shake : ''} ${charge ? styles.charging : ''} ${charge === 2 ? styles.charged : ''}`}
        onPointerDown={down}
        onPointerUp={up}
        onPointerLeave={cancel}
        onPointerCancel={cancel}
        onContextMenu={(e) => e.preventDefault()}
        onKeyDown={(e) => (e.key === 'Enter' || e.key === ' ') && (e.preventDefault(), onInsert('light'))}
        aria-label={`${t('action.light')}${name ? ` ${name}` : ''}`}
      >
        <span className={styles.face}>
          <svg className={styles.chargeRing} viewBox="0 0 40 40" aria-hidden="true">
            <circle cx="20" cy="20" r="17" />
          </svg>
          <Icon name={charge === 2 ? 'heavy' : 'light'} size={compact ? 20 : 22} />
        </span>
        <span className={styles.label}>{t('action.light')}</span>
        {!compact && <span className={styles.sub}>{name ?? ''}</span>}
        {!compact && <Keycap className={styles.key}>{ACTION_KEYS.light}</Keycap>}
      </button>
    </Tooltip>
  );
}
