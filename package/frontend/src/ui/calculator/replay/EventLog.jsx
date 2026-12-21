import { useEffect, useMemo, useRef, useState } from 'react';
import { t } from '../../../i18n/index.js';
import { elementLabel } from '../../../data/labels.js';
import { clock, number } from '../../../data/format.js';
import { playback, usePlayback } from '../../../bridge/playback.js';
import { useTimeAxis } from '../../../bridge/session.js';
import { Segmented, Switch } from '../../kit/Segmented.jsx';
import { Portrait } from '../../kit/Portrait.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { ElementIcon } from '../../icons/ElementIcon.jsx';
import styles from './EventLog.module.css';

const ROW_H = 32;
const KIND_ICON = { damage: 'light', buff: 'sparkle', mark: 'reaction', heal: 'heart', action: 'play', state: 'info' };
const FILTERS = ['all', 'damage', 'buff', 'mark', 'heal', 'action'];
/** What happens to the dummy: its health or toughness refills, it breaks and stands up. */
const DUMMY_EVENTS = new Set(['hpReset', 'toughnessBreak', 'toughnessBreakEnd', 'toughnessReset']);
/** What happens to a member's kibo: its energy gauge fills, ready for its signature move once off cooldown. */
const KIBO_EVENTS = new Set(['kiboEnergyFull']);

export function EventLog({ replay }) {
  const [kind, setKind] = useState('all');
  const [member, setMember] = useState(null);
  const [follow, setFollow] = useState(true);

  const rows = useMemo(
    () => replay.log.filter((row) => (kind === 'all' || row.kind === kind || (kind === 'action' && row.kind === 'state')) && (member == null || row.position === member)),
    [replay, kind, member],
  );

  // The header stays out of the playback subscription: only the list below
  // re-renders as the playhead moves.
  return (
    <section className={styles.log}>
      <header className={styles.head}>
        <span className={styles.title}>{t('replay.log')}</span>
        <Switch checked={follow} onChange={setFollow} label={t('replay.follow')} />
      </header>
      <div className={styles.filters}>
        <Segmented size="sm" value={kind} onChange={setKind} ariaLabel={t('replay.log')} options={FILTERS.map((f) => ({ value: f, label: t(`replay.filter.${f}`) }))} />
        <div className={styles.members}>
          {replay.members.map((m) => (
            <button
              key={m.position}
              type="button"
              className={`${styles.memberFilter} ${member === m.position ? styles.memberOn : ''}`}
              onClick={() => setMember(member === m.position ? null : m.position)}
              aria-pressed={member === m.position}
              title={m.name}
            >
              <Portrait src={m.portrait} name={m.name} element={m.element} size={22} shape="round" ring={member === m.position ? `var(--slot-${m.position + 1})` : undefined} />
            </button>
          ))}
        </div>
      </div>
      <LogList rows={rows} replay={replay} follow={follow} />
    </section>
  );
}

function LogList({ rows, replay, follow }) {
  const axis = useTimeAxis(replay);
  const [scroll, setScroll] = useState(0);
  const [viewport, setViewport] = useState(360);
  const box = useRef(null);

  // Index of the last row at or before the playhead.
  const current = usePlayback((s) => {
    let lo = 0;
    let hi = rows.length - 1;
    let found = -1;
    while (lo <= hi) {
      const mid = (lo + hi) >> 1;
      if (rows[mid].time <= s.time) {
        found = mid;
        lo = mid + 1;
      } else hi = mid - 1;
    }
    return found;
  });
  // Follow while the clock runs and while the progress bar is dragged.
  const moving = usePlayback((s) => s.playing || s.scrubbing);

  useEffect(() => {
    const el = box.current;
    if (!el) return undefined;
    const resize = new ResizeObserver(() => setViewport(el.clientHeight));
    resize.observe(el);
    return () => resize.disconnect();
  }, []);

  useEffect(() => {
    const el = box.current;
    // A row click pauses playback, so picking a row never scrolls the list away from it.
    if (!follow || !moving || !el || current < 0) return;
    const top = current * ROW_H;
    if (top < el.scrollTop || top > el.scrollTop + el.clientHeight - ROW_H * 2) el.scrollTop = Math.max(0, top - el.clientHeight / 2);
  }, [current, follow, moving]);

  const pick = (row) => {
    playback.pause();
    playback.seek(row.time);
  };

  const first = Math.max(0, Math.floor(scroll / ROW_H) - 6);
  const last = Math.min(rows.length, Math.ceil((scroll + viewport) / ROW_H) + 6);

  return (
    <div className={styles.list} ref={box} onScroll={(e) => setScroll(e.currentTarget.scrollTop)} role="table" aria-label={t('replay.log')}>
      <div style={{ height: rows.length * ROW_H, position: 'relative' }}>
        {rows.slice(first, last).map((row, i) => {
          const index = first + i;
          return <LogRow key={row.id} row={row} replay={replay} axis={axis} top={index * ROW_H} current={index === current} past={index <= current} onPick={pick} />;
        })}
      </div>
    </div>
  );
}

function LogRow({ row, replay, axis, top, current, past, onPick }) {
  const member = row.position != null ? replay.memberAt[row.position] : null;
  return (
    <button
      type="button"
      role="row"
      className={`${styles.row} ${current ? styles.current : ''} ${past ? '' : styles.future} ${styles[row.kind]}`}
      style={{ top, '--slot': member ? `var(--slot-${member.position + 1})` : 'var(--ink-4)' }}
      onClick={() => onPick(row)}
    >
      <span className={styles.time}>{clock(axis.at(row.time))}</span>
      <span className={styles.who}>
        <span className={styles.dot} />
        <span className={styles.whoName}>{member?.name ?? ''}</span>
      </span>
      <span className={styles.kind}>{row.kind === 'mark' ? <ElementIcon element={row.element} size={13} title={false} /> : <Icon name={DUMMY_EVENTS.has(row.subtype) ? 'dummy' : KIBO_EVENTS.has(row.subtype) ? 'paw' : KIND_ICON[row.kind]} size={13} />}</span>
      <span className={styles.text}>{describe(row, replay)}</span>
      <span className={styles.value}>{value(row)}</span>
    </button>
  );
}

function describe(row, replay) {
  switch (row.kind) {
    case 'damage': {
      const tags = [row.overlimit && t('replay.overlimit'), row.trueDamage && t('replay.trueDamage'), row.kibo && t('replay.kiboHit')].filter(Boolean);
      return (
        <>
          {row.name}
          {row.count > 1 && <span className={styles.count}>{t('replay.hitCount', { n: row.count })}</span>}
          {tags.map((tag) => (
            <span key={tag} className={styles.tag}>
              {tag}
            </span>
          ))}
        </>
      );
    }
    case 'buff':
      return row.subtype === 'buffStart' ? t('replay.event.buffStart', { name: row.name }) : t('replay.event.buffEnd', { name: row.name });
    case 'mark':
      return t(row.delta >= 0 ? 'replay.event.markGain' : 'replay.event.markSpend', { element: elementLabel(row.element), from: row.from, to: row.to });
    case 'heal': {
      const everyone = row.targets.length >= replay.members.length && replay.members.length > 1;
      const target = everyone ? t('glossary.target.team') : row.targets.map((p) => replay.memberAt[p]?.name).join('、');
      return t(row.unknown ? 'replay.event.healUnknown' : 'replay.event.heal', { name: row.name, target });
    }
    case 'action':
      if (row.subtype === 'switch') return t('replay.event.switch', { name: replay.memberAt[row.position]?.name ?? '' });
      return t(row.subtype === 'kibo' ? 'replay.event.kibo' : 'replay.event.action', { name: row.name });
    default:
      if (KIBO_EVENTS.has(row.subtype)) return t(`replay.event.${row.subtype}`, { name: replay.memberAt[row.position]?.kibo?.name ?? t('replay.kiboHit') });
      return DUMMY_EVENTS.has(row.subtype) ? t(`replay.event.${row.subtype}`) : row.name;
  }
}

function value(row) {
  if (row.kind === 'damage') return number(row.damage);
  if (row.kind === 'heal' && !row.unknown && row.healing > 0) return `+${number(row.healing)}`;
  if (row.kind === 'buff' && row.shield > 0) return `+${number(row.shield)}`;
  return '';
}
