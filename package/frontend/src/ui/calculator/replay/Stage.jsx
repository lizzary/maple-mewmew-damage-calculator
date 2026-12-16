import { useEffect, useMemo, useRef, useState } from 'react';
import { t } from '../../../i18n/index.js';
import { MARK_ELEMENTS } from '../../../data/catalog.js';
import { breakAt, stateAt } from '../../../data/replay.js';
import { compact, number } from '../../../data/format.js';
import { elementLabel } from '../../../data/labels.js';
import { playback, usePlayback } from '../../../bridge/playback.js';
import { useReducedMotion } from '../../../bridge/ui.js';
import { PixelDummy } from '../../mascot/PixelDummy.jsx';
import { Portrait } from '../../kit/Portrait.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { ElementIcon } from '../../icons/ElementIcon.jsx';
import { EffectChip } from './EffectChip.jsx';
import { useCoarseTime, useFrameIndex } from './useReplayTime.js';
import styles from './Stage.module.css';

const MAX_FLOATERS = 14;

export function Stage({ replay }) {
  const frameIndex = useFrameIndex(replay);
  const state = useMemo(() => stateAt(replay, 0, frameIndex), [replay, frameIndex]);
  const activeMember = replay.memberAt[state.active];
  const casting = useCurrentCast(replay);
  const target = replay.target;
  const finiteHp = target.hpMode === 'finite';

  return (
    <div className={styles.stage}>
      <div className={styles.arena}>
        <div className={styles.floor} aria-hidden="true" />
        {/* The card and the banner are siblings, so their keys must never meet: a position
            and a cast index can both be 0, and React would then leave old cards behind. */}
        <div className={styles.hero}>
          {activeMember && (
            <div key={`member-${activeMember.position}`} className={styles.heroCard} style={{ '--slot': `var(--slot-${activeMember.position + 1})` }}>
              <Portrait src={activeMember.portrait} name={activeMember.name} element={activeMember.element} size={76} ring={`var(--slot-${activeMember.position + 1})`} />
              <span className={styles.heroName}>{activeMember.name}</span>
            </div>
          )}
          {casting && (
            <div key={`cast-${casting.id}`} className={styles.castBanner} style={{ '--slot': `var(--slot-${casting.position + 1})` }}>
              <Icon name={casting.input === 'switch' ? 'swap' : casting.action} size={14} />
              {casting.name}
            </div>
          )}
        </div>

        <div className={styles.target}>
          <div className={styles.bars}>
            <div className={styles.barLabel}>
              <span>{t('target.title')}</span>
              <span className={styles.barValue}>{finiteHp ? `${compact(state.hp)} / ${compact(target.maxHp)}` : t('target.infinite')}</span>
            </div>
            <div className={styles.hpBar}>
              <span className={styles.hpFill} style={{ width: `${finiteHp ? (state.hp / target.maxHp) * 100 : 100}%` }} />
            </div>
            <Toughness replay={replay} state={state} />
          </div>
          <HitArea replay={replay} broken={state.broken} />
          {state.enemyEffects.length > 0 && (
            <div className={styles.debuffs}>
              {state.enemyEffects.map((effect) => (
                <EffectChip key={effect.id} effect={effect} replay={replay} compact />
              ))}
            </div>
          )}
        </div>
      </div>
      <Marks marks={state.marks} />
    </div>
  );
}

/**
 * The dummy's toughness. While a break lasts the bar runs down as its timer, and while
 * the dummy stands up it fills again; a dummy broken throughout shows a full bar.
 */
function Toughness({ replay, state }) {
  const target = replay.target;
  const stretch = usePlayback((s) => breakAt(replay, s.time));
  const title = `${t('target.toughness')} ${number(state.toughness)}`;
  const pursuit = state.pursuit > 0 ? ` · ${t('replay.pursuit', { n: state.pursuit })}` : '';
  if (stretch) return <BreakMeter stretch={stretch} pursuit={pursuit} title={title} />;
  if (state.broken) return <ToughRow tone="broken" fill={1} tag={`${t('replay.broken')}${pursuit}`} title={title} />;
  return <ToughRow fill={target.toughnessMode === 'finite' ? state.toughness / target.maxToughness : 1} title={title} />;
}

/** A timed break at the playhead, read every tenth of a second. */
function BreakMeter({ stretch, pursuit, title }) {
  const now = Math.max(stretch.start, useCoarseTime(100));
  if (now >= stretch.end) {
    return <ToughRow tone="rising" fill={(now - stretch.end) / Math.max(1, stretch.recovered - stretch.end)} tag={t('replay.rising')} title={title} />;
  }
  const left = Math.max(0, stretch.end - now);
  return <ToughRow tone="broken" fill={left / Math.max(1, stretch.end - stretch.start)} tag={`${t('replay.brokenLeft', { s: (left / 1000).toFixed(1) })}${pursuit}`} title={title} />;
}

function ToughRow({ fill, tone, tag, title }) {
  return (
    <div className={`${styles.toughRow} ${tone ? styles[tone] : ''}`} title={title}>
      <div className={styles.toughBar}>
        <span className={styles.toughFill} style={{ width: `${Math.max(0, Math.min(1, fill)) * 100}%` }} />
      </div>
      {tag && <span className={styles.toughTag}>{tag}</span>}
    </div>
  );
}

function Marks({ marks }) {
  return (
    <div className={styles.marks} aria-label={t('replay.marks')}>
      <span className={styles.marksLabel}>{t('replay.marks')}</span>
      {MARK_ELEMENTS.map((el) => {
        const count = marks[el] ?? 0;
        return (
          <span key={el} className={`${styles.mark} ${count ? styles.markOn : ''}`} title={`${elementLabel(el)} ${count}`} style={{ '--el': `var(--el-${el})`, '--el-soft': `var(--el-${el}-soft)`, '--el-ink': `var(--el-${el}-ink)` }}>
            <ElementIcon element={el} size={14} title={false} />
            <span className={styles.pips}>
              {[0, 1, 2, 3, 4].map((i) => (
                <span key={i} className={i < count ? styles.pipOn : styles.pip} />
              ))}
            </span>
          </span>
        );
      })}
    </div>
  );
}

/** The named action in progress or just finished at the playhead. */
function useCurrentCast(replay) {
  return usePlayback((s) => {
    const time = s.time;
    const casts = replay.casts;
    // Last cast starting at or before the playhead, then look back a few for overlaps.
    let lo = 0;
    let hi = casts.length - 1;
    let last = -1;
    while (lo <= hi) {
      const mid = (lo + hi) >> 1;
      if (casts[mid].start <= time) {
        last = mid;
        lo = mid + 1;
      } else hi = mid - 1;
    }
    for (let i = last; i >= 0 && i > last - 6; i--) {
      const cast = casts[i];
      if (time <= Math.max(cast.end, cast.start + 450)) return cast;
    }
    return null;
  });
}

const BATCH_MS = 120;

/**
 * The dummy and the damage numbers that rise from it as the playhead passes
 * hits. It keeps its own state so a burst never re-renders the rest of the stage.
 */
function HitArea({ replay, broken }) {
  const reduced = useReducedMotion();
  const dummy = useRef(null);
  const [floaters, setFloaters] = useState([]);
  const last = useRef(playback.get().time);
  const lastBatch = useRef(-Infinity);
  const seq = useRef(0);
  const bigThreshold = useMemo(() => {
    const sorted = replay.hits.map((h) => h.damage).sort((a, b) => a - b);
    return sorted[Math.floor(sorted.length * 0.9)] ?? Infinity;
  }, [replay]);

  useEffect(() => {
    last.current = playback.get().time;
    lastBatch.current = -Infinity;
    setFloaters([]);
    const hits = replay.hits;
    // First hit after a time, by binary search over the sorted hit list.
    const firstAfter = (time) => {
      let lo = 0;
      let hi = hits.length;
      while (lo < hi) {
        const mid = (lo + hi) >> 1;
        if (hits[mid].time <= time) lo = mid + 1;
        else hi = mid;
      }
      return lo;
    };
    return playback.subscribe(() => {
      const { time } = playback.get();
      const delta = time - last.current;
      if (delta < 0 || delta > 1200) {
        last.current = time;
        return;
      }
      const now = performance.now();
      if (now - lastBatch.current < BATCH_MS) return; // collect hits into the next batch
      const from = last.current;
      last.current = time;
      const groups = new Map();
      for (let i = firstAfter(from); i < hits.length && hits[i].time <= time; i++) {
        const h = hits[i];
        if (h.damage <= 0) continue;
        const key = `${h.position}|${h.name}`;
        const g = groups.get(key) ?? { ...h, count: 0, damage: 0 };
        g.count += 1;
        g.damage += h.damage;
        groups.set(key, g);
      }
      if (!groups.size) return;
      lastBatch.current = now;
      const batch = [...groups.values()].sort((a, b) => b.damage - a.damage).slice(0, 6);
      const heavy = batch.some((g) => g.damage >= bigThreshold);
      dummy.current?.hit(heavy);
      if (reduced) return;
      const fresh = batch.map((g, i) => ({
        id: ++seq.current,
        damage: g.damage,
        count: g.count,
        element: g.element,
        overlimit: g.overlimit,
        trueDamage: g.trueDamage,
        big: g.damage >= bigThreshold,
        // Alternate sides of the dummy and climb, so a burst reads as a cascade.
        x: i === 0 ? 50 : 50 + (i % 2 ? -1 : 1) * (14 + Math.ceil(i / 2) * 9),
        lift: i * 16,
        delay: i * 70,
      }));
      setFloaters((list) => [...list, ...fresh].slice(-14));
      const ids = new Set(fresh.map((f) => f.id));
      setTimeout(() => setFloaters((list) => list.filter((f) => !ids.has(f.id))), 1800);
    });
  }, [replay, bigThreshold, reduced]);

  return (
    <div className={styles.dummy}>
      <PixelDummy ref={dummy} width={124} broken={broken} />
      <div className={styles.floaters} aria-hidden="true">
        {floaters.map((f) => (
          <span
            key={f.id}
            className={`${styles.floater} ${f.overlimit ? styles.overlimit : ''} ${f.trueDamage ? styles.trueDamage : ''} ${f.big ? styles.big : ''}`}
            style={{ '--ink': `var(--el-${f.element ?? 'none'}-ink)`, left: `${f.x}%`, '--from': `${-f.lift * 0.4}px`, '--to': `${-30 - f.lift * 0.9}px`, '--peak': f.big ? 1.22 : 1.04, animationDelay: `${f.delay}ms` }}
          >
            {f.overlimit && <Icon name="starFilled" size={11} />}
            {number(f.damage)}
            {f.count > 1 && <span className={styles.times}>×{f.count}</span>}
          </span>
        ))}
      </div>
    </div>
  );
}
