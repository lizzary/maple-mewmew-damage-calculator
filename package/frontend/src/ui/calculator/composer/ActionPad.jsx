import { useEffect, useRef, useState } from 'react';
import { t } from '../../../i18n/index.js';
import { optionName } from '../../../data/composer.js';
import { MAX_ACTIONS } from '../../../data/sequence.js';
import { Portrait } from '../../kit/Portrait.jsx';
import { Tooltip } from '../../kit/Tooltip.jsx';
import { Keycap } from '../../kit/Bits.jsx';
import { Icon } from '../../icons/Icon.jsx';
import styles from './ActionPad.module.css';

const HOLD_MS = 380;
const KEYS = { light: 'J', heavy: 'K', e: 'E', q: 'Q', kibo: 'R' };

/** Remaining cooldown text such as 12.0s. */
const secs = (ms) => `${(Math.max(0, ms) / 1000).toFixed(1)}s`;

export function ActionPad({ team, catalog, model, ready, active, onInsert, shake, compact = false, full = false }) {
  const options = model?.options;
  const cursorMember = model?.cursor?.members?.[active];
  const member = active != null ? team.slots[active] : null;
  const kibo = member?.kibo && catalog.kiboById[member.kibo.id];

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
  const energy = cursorMember?.energy ?? 100;

  return (
    <div className={`${styles.pad} ${compact ? styles.compact : ''}`}>
      <div className={styles.switches} role="group" aria-label={t('composer.keys.switch')}>
        {[0, 1, 2].map((position) => {
          const m = team.slots[position];
          if (!m) return null;
          const c = catalog.character[m.id];
          const isActive = position === active;
          const option = options?.switch?.[position];
          const tip = (
            <div className={styles.tip}>
              <strong>{t('composer.switchTo', { name: c.name })}</strong>
              {option?.casts?.length ? option.casts.map((cast, i) => <span key={i}>{`${catalog.character[team.slots[cast.position]?.id]?.name ?? ''} · ${cast.name}`}</span>) : <span>{t('composer.noTrigger')}</span>}
            </div>
          );
          return (
            <Tooltip key={position} content={isActive ? c.name : tip} disabled={compact}>
              <button
                type="button"
                className={`${styles.switch} ${isActive ? styles.switchActive : ''} ${shake === `switch-${position}` ? styles.shake : ''}`}
                style={{ '--slot': `var(--slot-${position + 1})`, '--slot-soft': `var(--slot-${position + 1}-soft)`, '--slot-ink': `var(--slot-${position + 1}-ink)` }}
                onClick={() => onInsert('switch', position)}
                aria-label={t('composer.switchTo', { name: c.name })}
                aria-pressed={isActive}
              >
                <Portrait src={c.portrait} name={c.name} element={c.element} size={compact ? 38 : 40} shape="round" ring={isActive ? `var(--slot-${position + 1})` : undefined} />
                <span className={styles.switchKey}>{position + 1}</span>
                {isActive ? <span className={styles.onField}>{t('team.active')}</span> : <span className={styles.offField} />}
              </button>
            </Tooltip>
          );
        })}
      </div>

      <div className={styles.actions}>
        <LightButton state={actionState('light')} heavy={actionState('heavy')} onInsert={onInsert} shake={shake} compact={compact} />
        <PadButton action="heavy" state={actionState('heavy')} onInsert={onInsert} shake={shake} compact={compact} />
        <PadButton action="e" state={actionState('e')} onInsert={onInsert} shake={shake} compact={compact} {...cooldown('e')} />
        <PadButton action="q" state={actionState('q')} onInsert={onInsert} shake={shake} compact={compact} ring={energy / 100} ringText={energy < 100 ? t('composer.energy', { v: Math.floor(energy) }) : null} />
        <PadButton action="kibo" state={actionState('kibo')} onInsert={onInsert} shake={shake} compact={compact} note={kibo ? null : t('composer.noKibo')} {...(kibo ? cooldown('kibo') : null)} />
      </div>
    </div>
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
        {!compact && <Keycap className={styles.key}>{KEYS[action]}</Keycap>}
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
        {!compact && <Keycap className={styles.key}>J</Keycap>}
      </button>
    </Tooltip>
  );
}
