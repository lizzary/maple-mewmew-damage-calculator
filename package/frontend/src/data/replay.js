// Shapes a POST /api/simulate result for playback: lanes, effect tracks, an event
// log, damage series and the state of every member at any moment. Times stay global
// (see timeAxis.js); `axes` places them on the dungeon or the global timeline.
import { MARK_ELEMENTS } from './catalog.js';
import { dungeonTime, globalTime, readTiming, stoppedWithin, timeAxes } from './timeAxis.js';

/**
 * Where an effect comes from, read from its key ("<cardId>.<mechanism>"). Traits several
 * kibo share are keyed "kibo.<trait>…" and belong to `kiboId`, the holder's kibo.
 */
export function classifySource(key, catalog, kiboId = null) {
  const [prefix, second] = key.split('.');
  if (prefix === 'burst') return { kind: 'reaction', element: second };
  if (prefix === 'item') {
    if (second === 'affix') return { kind: 'affix', name: key.split('.')[2] };
    const item = catalog.item[second];
    return { kind: item?.weapon ? 'weapon' : 'item', id: second, name: item?.name ?? second };
  }
  // A kibo's factors: "initial.<factorId>…" and "flash.<factorId>…".
  if (prefix === 'initial') return { kind: 'initial', id: second, name: catalog.initialFactor[second]?.name ?? second };
  if (prefix === 'flash') return { kind: 'flash', id: second, name: catalog.flashFactor[second]?.name ?? second };
  if (prefix === 'kibo') return { kind: 'kibo', id: kiboId, name: catalog.kiboById[kiboId]?.name ?? '' };
  if (catalog.character[prefix]) return { kind: 'character', id: prefix, name: catalog.character[prefix].name };
  if (catalog.spirit[prefix]) return { kind: 'spirit', id: prefix, name: catalog.spirit[prefix].name };
  if (catalog.kiboById[prefix]) return { kind: 'kibo', id: prefix, name: catalog.kiboById[prefix].name };
  if (catalog.set[prefix]) return { kind: 'set', name: prefix, pieces: Number(second) || null };
  return { kind: 'unknown', name: prefix };
}

/** Buff modifier fields worth showing, largest first. Fractions stay fractions. */
export function describeModifiers(modifiers) {
  const flat = new Set(['attackFlat', 'overlimitFlat', 'defenseFlat', 'summonMaxHp', 'poise']);
  return Object.entries(modifiers ?? {})
    .map(([field, value]) => ({ field, value, flat: flat.has(field) }))
    .sort((a, b) => Math.abs(b.value) - Math.abs(a.value));
}

function effectGroup(effect) {
  if (effect.target === 'enemy') return 'enemy';
  if (effect.targetPosition != null) return `member:${effect.targetPosition}`;
  if (effect.target === 'self') return `member:${effect.position}`;
  return 'team';
}

/**
 * Damage per second over the run's dungeon time, whichever timeline is on screen: the
 * in-game timer stands still through time stops, so they never thin it out.
 */
export const dpsOf = (total, dungeonDuration) => (dungeonDuration > 0 ? (total * 1000) / dungeonDuration : 0);

/** The kibo a member carries, as the replay names it; null without one. */
function kiboOf(id, catalog) {
  if (!id) return null;
  const kibo = catalog.kiboById[id];
  return { id, name: kibo?.name ?? id, portrait: kibo?.portrait ?? null, element: kibo?.element ?? 'none', skill: kibo?.activeSkill ?? null };
}

/**
 * `builds` is the request's team, by backend slot: it tells whose kibo a shared kibo trait
 * is. A member's damage is what they and their kibo dealt together; results saved before
 * kibo dealt damage of their own count all of it as the character's.
 */
export function buildReplay(result, { positions, catalog, indexMap, builds = [] }) {
  const toPosition = (slot) => (slot ? (positions[slot - 1] ?? null) : null);
  const timing = readTiming(result);
  const { stops, duration } = timing;
  const total = result.totalDamage;

  const members = result.team.map((m, i) => {
    const character = catalog.character[m.id];
    const kiboDamage = m.kiboDamage ?? 0;
    return {
      slot: i + 1,
      position: positions[i],
      id: m.id,
      name: character?.name ?? m.id,
      element: character?.element ?? 'none',
      portrait: character?.portrait ?? null,
      family: character?.normalAttack ?? '',
      kibo: kiboOf(m.kiboId ?? builds[i]?.kibo?.id, catalog),
      damage: m.damage,
      characterDamage: m.characterDamage ?? m.damage - kiboDamage,
      kiboDamage,
      share: total > 0 ? m.damage / total : 0,
    };
  });
  const kiboTotal = result.kiboDamage ?? members.reduce((sum, m) => sum + m.kiboDamage, 0);

  const steps = result.steps.map((s, i) => ({
    index: indexMap?.[i] ?? i,
    action: s.action,
    start: s.startMs,
    end: s.endMs,
    active: toPosition(s.active),
  }));

  // A kibo's signature move (input 'kibo') runs on a lane of its own beside its partner's
  // actions, which go on meanwhile; all its hits land when it ends.
  const casts = result.casts.map((c, i) => ({
    id: i,
    step: indexMap?.[c.step] ?? c.step,
    position: toPosition(c.slot),
    input: c.input,
    action: c.action,
    name: c.name,
    kibo: c.input === 'kibo',
    start: c.startMs,
    end: c.endMs,
    stopped: stoppedWithin(stops, c.startMs, c.endMs),
  }));
  // Each time stop, with the casts it happened in (an ultimate or an entry skill). A kibo's
  // move runs alongside and counts only where its own stop falls (柯瑞夏's 丰收领域).
  const kiboStops = (c) => (catalog.kiboById[members.find((m) => m.position === c.position)?.kibo?.id]?.timeStops ?? []).map((w) => [c.start + w.start, c.start + w.end]);
  stops.forEach((stop, index) => {
    stop.index = index;
    const within = (start, end) => start < stop.end && end > stop.start;
    stop.casts = casts.filter((c) => within(c.start, c.end) && (!c.kibo || kiboStops(c).some(([start, end]) => within(start, end)))).map((c) => c.id);
  });

  // Effects and their tracks. Refreshes of the same buff from the same source
  // share one track so a reader sees one continuous row. Copies that run at the same
  // time (an effect the backend lets coexist, each copy on its own timer) each take the
  // first row of that effect free when they start: `copy` 1, 2… below the first.
  const effects = new Map();
  for (const e of result.effects) {
    const effect = {
      id: e.id,
      key: e.key,
      name: e.name,
      position: toPosition(e.slot),
      target: e.target,
      targetPosition: e.targetSlot ? toPosition(e.targetSlot) : null,
      linger: Boolean(e.linger),
      start: e.startMs,
      end: e.endMs ?? null,
      endReason: e.end ?? null,
      duration: e.durationMs ?? 0,
      // The dungeon time it is due to run out: effects pause with the dungeon timer.
      due: e.durationMs > 0 ? dungeonTime(stops, e.startMs) + e.durationMs : null,
      stopped: stoppedWithin(stops, e.startMs, e.endMs ?? Math.max(duration, e.startMs)),
      element: e.element ?? null,
      ownerElement: e.ownerElement ?? null,
      actionFilter: e.actionFilter ?? null,
      kiboOnly: Boolean(e.kiboOnly),
      // Characters only: the partner of a self effect, every character of a team one.
      partnerOnly: Boolean(e.partnerOnly),
      shield: e.shield ?? 0,
      modifiers: describeModifiers(e.modifiers),
      source: classifySource(e.key, catalog, builds[e.slot - 1]?.kibo?.id ?? null),
    };
    effect.group = effectGroup(effect);
    effects.set(e.id, effect);
  }

  const tracks = new Map();
  for (const effect of [...effects.values()].sort((a, b) => a.start - b.start || a.id - b.id)) {
    const base = `${effect.group}|${effect.position}|${effect.key}|${effect.linger ? 'linger' : ''}`;
    let copy = 0;
    let track = tracks.get(base);
    while (track && track.segments.at(-1).end > effect.start) {
      copy += 1;
      track = tracks.get(`${base}|${copy}`);
    }
    if (!track) {
      const identity = copy ? `${base}|${copy}` : base;
      track = {
        id: identity,
        base,
        copy,
        group: effect.group,
        key: effect.key,
        name: effect.name,
        source: effect.source,
        position: effect.position,
        element: effect.element,
        linger: effect.linger,
        segments: [],
      };
      tracks.set(identity, track);
    }
    track.name = effect.name;
    track.segments.push({
      effectId: effect.id,
      start: effect.start,
      end: effect.end ?? Math.max(duration, effect.start),
      open: effect.end == null,
      endReason: effect.endReason,
      permanent: effect.duration === 0,
    });
  }
  const groupOrder = (group) => (group === 'enemy' ? 0 : group === 'team' ? 1 : 2 + Number(group.split(':')[1]));
  // A copy's row sits right under its effect's first row; every row of an effect knows
  // how many rows (`copies`) the effect took.
  const firstStart = (track) => tracks.get(track.base).segments[0].start;
  const copies = new Map();
  for (const track of tracks.values()) copies.set(track.base, Math.max(copies.get(track.base) ?? 0, track.copy + 1));
  for (const track of tracks.values()) track.copies = copies.get(track.base);
  const effectTracks = [...tracks.values()].sort(
    (a, b) =>
      groupOrder(a.group) - groupOrder(b.group) || firstStart(a) - firstStart(b) || a.key.localeCompare(b.key) || a.base.localeCompare(b.base) || a.copy - b.copy,
  );

  // Hits, cumulative damage and per-skill breakdown. Each point of the series holds every
  // member's running total (`values`) and the part of it their kibo dealt (`kibo`).
  const hits = [];
  const series = [];
  const running = Object.fromEntries(members.map((m) => [m.position, 0]));
  const runningKibo = Object.fromEntries(members.map((m) => [m.position, 0]));
  const breakdown = Object.fromEntries(members.map((m) => [m.position, new Map()]));
  for (const e of result.events) {
    if (e.kind !== 'hit') continue;
    const position = toPosition(e.slot);
    const damage = e.damage ?? 0;
    const hit = {
      time: e.timeMs,
      position,
      name: e.name,
      damage,
      element: e.element ?? null,
      overlimit: Boolean(e.overlimit),
      trueDamage: Boolean(e.true),
      kibo: Boolean(e.kibo),
      action: e.action ?? null,
      periodic: Boolean(e.periodic),
    };
    hits.push(hit);
    running[position] += damage;
    if (hit.kibo) runningKibo[position] += damage;
    const last = series.at(-1);
    const point = { time: e.timeMs, values: { ...running }, kibo: { ...runningKibo } };
    if (last?.time === e.timeMs) series[series.length - 1] = point;
    else series.push(point);
    // A kibo's hits are listed apart from its partner's, even under the same name.
    const skills = breakdown[position];
    const key = `${hit.kibo ? 'kibo' : 'own'}|${e.name}`;
    const entry = skills.get(key) ?? { key, name: e.name, kibo: hit.kibo, damage: 0, count: 0, element: hit.element, overlimit: false, trueDamage: false };
    entry.damage += damage;
    entry.count += 1;
    entry.overlimit ||= hit.overlimit;
    entry.trueDamage ||= hit.trueDamage;
    skills.set(key, entry);
  }
  const breakdownRows = members.map((m) => ({
    position: m.position,
    total: m.damage,
    character: m.characterDamage,
    kibo: m.kiboDamage,
    skills: [...breakdown[m.position].values()].sort((a, b) => b.damage - a.damage),
  }));

  // Frames: absolute state after each resolved millisecond.
  const frames = result.frames;
  const frameTimes = frames.map((f) => f.timeMs);
  const marks = {};
  for (const element of MARK_ELEMENTS) {
    const points = [];
    for (const f of frames) {
      const count = f.marks?.[element] ?? 0;
      if (points.at(-1)?.count !== count) points.push({ time: f.timeMs, count });
    }
    if (points.some((p) => p.count > 0)) marks[element] = points;
  }
  // A result saved before breaks were timed has no `broken` in its frames: the dummy was
  // broken throughout in the fixed mode and never otherwise.
  const alwaysBroken = result.target?.toughnessMode === 'broken';
  const brokenAt = (f) => f.broken ?? alwaysBroken;
  const targetSeries = frames.map((f) => ({ time: f.timeMs, hp: f.hp, toughness: f.toughness, broken: brokenAt(f) }));

  return {
    duration,
    stops,
    axes: timeAxes(timing),
    total,
    characterTotal: result.characterDamage ?? total - kiboTotal,
    kiboTotal,
    dps: dpsOf(total, timing.dungeonDuration),
    members,
    memberAt: Object.fromEntries(members.map((m) => [m.position, m])),
    steps,
    casts,
    // The members' own actions, in order: a kibo's moves run beside them.
    heroCasts: casts.filter((c) => !c.kibo),
    effects,
    effectTracks,
    hits,
    kiboImpacts: kiboImpactsOf(hits),
    series,
    breakdown: breakdownRows,
    frames,
    frameTimes,
    marks,
    targetSeries,
    breaks: breakWindows(result.events, toPosition, stops),
    brokenAt,
    target: result.target,
    warnings: result.warnings ?? [],
    log: buildLog(result.events, toPosition, effects),
    toPosition,
  };
}

/**
 * Where kibo damage lands: a kibo's hits grouped by member and moment, with what they dealt
 * together and by name (`parts`). A signature move lands all its hits when it ends, a joint
 * strike (`jointStrike`) when the strike connects; `periodic` impacts are only the ticks
 * of an effect it left, such as burning or poison.
 */
function kiboImpactsOf(hits) {
  const impacts = [];
  const at = new Map();
  for (const hit of hits) {
    if (!hit.kibo || !(hit.damage > 0)) continue;
    const id = `${hit.position}|${hit.time}`;
    let impact = at.get(id);
    if (!impact) {
      impact = { id: impacts.length, position: hit.position, time: hit.time, damage: 0, count: 0, jointStrike: false, periodic: true, parts: [] };
      at.set(id, impact);
      impacts.push(impact);
    }
    impact.damage += hit.damage;
    impact.count += 1;
    impact.jointStrike ||= hit.action === 'jointStrike';
    impact.periodic &&= hit.periodic;
    const part = impact.parts.find((p) => p.name === hit.name && p.overlimit === hit.overlimit);
    if (part) {
      part.count += 1;
      part.damage += hit.damage;
    } else {
      impact.parts.push({ name: hit.name, count: 1, damage: hit.damage, element: hit.element, overlimit: hit.overlimit });
    }
  }
  return impacts;
}

/** The kibo signature moves under way at global time t, earliest first. */
export const kiboCastsAt = (replay, t) => replay.casts.filter((c) => c.kibo && c.start <= t && t < c.end);

/**
 * The times the dummy's finite toughness ran out: broken from `start` (toughnessBreak),
 * standing up from `end` (toughnessBreakEnd) and back at full toughness at `recovered`
 * (toughnessReset). A stage the rotation does not reach keeps the time the backend
 * planned for it, past the end of the replay; stages count down on the dungeon timer,
 * so the stops before it push it back. `position` emptied the toughness.
 */
function breakWindows(events, toPosition, stops) {
  const planned = (e) => globalTime(stops, dungeonTime(stops, e.timeMs) + (e.durationMs ?? 0));
  const windows = [];
  let open = null;
  for (const e of events) {
    if (e.kind === 'toughnessBreak') {
      open = { position: toPosition(e.slot), start: e.timeMs, end: planned(e), recovered: null };
      windows.push(open);
    } else if (open && e.kind === 'toughnessBreakEnd') {
      open.end = e.timeMs;
      open.recovered = planned(e);
    } else if (open && e.kind === 'toughnessReset') {
      open.recovered = e.timeMs;
      open = null;
    }
  }
  for (const w of windows) w.recovered ??= w.end;
  return windows;
}

/** The break the dummy is in at time t, broken or standing up, or null. */
export function breakAt(replay, t) {
  for (const w of replay.breaks) {
    if (t < w.start) return null;
    if (t < w.recovered) return w;
  }
  return null;
}

/**
 * How far a break has gone at global time t: while 'broken', the time `left` and the
 * share of the break still to come; while 'rising', the share of the stand-up done.
 * Both count down on the dungeon timer, so they hold still during a time stop.
 */
export function breakProgress(replay, window, t) {
  const at = (time) => dungeonTime(replay.stops, time);
  const now = at(Math.max(window.start, t));
  if (t >= window.end) return { phase: 'rising', fill: (now - at(window.end)) / Math.max(1, at(window.recovered) - at(window.end)) };
  const left = Math.max(0, at(window.end) - now);
  return { phase: 'broken', left, fill: left / Math.max(1, at(window.end) - at(window.start)) };
}

/** What is left of an effect at global time t, paused during time stops; null for one without a set duration. */
export const effectLeft = (replay, effect, t) => (effect.due == null ? null : effect.due - dungeonTime(replay.stops, t));

/**
 * Event log rows. Identical hits and heals in the same millisecond fold into
 * one row placed where the first of them happened.
 */
function buildLog(events, toPosition, effects) {
  const rows = [];
  let i = 0;
  while (i < events.length) {
    let end = i;
    while (end < events.length && events[end].timeMs === events[i].timeMs) end++;
    const folded = new Map();
    for (let k = i; k < end; k++) {
      const e = events[k];
      const position = toPosition(e.slot);
      if (e.kind === 'hit') {
        const id = `hit|${e.slot}|${e.name}|${e.element}|${e.overlimit}|${e.true}`;
        const row = folded.get(id);
        if (row) {
          row.count += 1;
          row.damage += e.damage ?? 0;
          continue;
        }
        const next = { kind: 'damage', time: e.timeMs, position, name: e.name, damage: e.damage ?? 0, count: 1, element: e.element ?? null, overlimit: Boolean(e.overlimit), trueDamage: Boolean(e.true), kibo: Boolean(e.kibo) };
        folded.set(id, next);
        rows.push(next);
      } else if (e.kind === 'heal') {
        const id = `heal|${e.slot}|${e.name}`;
        const row = folded.get(id);
        if (row) {
          row.targets.push(toPosition(e.targetSlot));
          row.healing += Math.max(0, e.healing ?? 0);
          row.unknown ||= e.healing === -1;
          continue;
        }
        const next = { kind: 'heal', time: e.timeMs, position, name: e.name, targets: [toPosition(e.targetSlot)], healing: Math.max(0, e.healing ?? 0), unknown: e.healing === -1 };
        folded.set(id, next);
        rows.push(next);
      } else if (e.kind === 'buffStart' || e.kind === 'buffEnd') {
        const effect = effects.get(e.effectId);
        rows.push({ kind: 'buff', subtype: e.kind, time: e.timeMs, position, name: e.name, effectId: e.effectId, group: effect?.group, shield: e.shield ?? 0 });
      } else if (e.kind === 'mark') {
        rows.push({ kind: 'mark', time: e.timeMs, position, element: e.element, to: e.count ?? 0, from: (e.count ?? 0) - (e.delta ?? 0), delta: e.delta ?? 0 });
      } else if (e.kind === 'action' || e.kind === 'kibo' || e.kind === 'jointStrike' || e.kind === 'switch') {
        // A joint strike is logged when the lead and the kibo set off, its hit when it lands.
        rows.push({ kind: 'action', subtype: e.kind, time: e.timeMs, position, name: e.name });
      } else {
        rows.push({ kind: 'state', subtype: e.kind, time: e.timeMs, position, name: e.name });
      }
    }
    i = end;
  }
  rows.forEach((row, index) => (row.id = index));
  return rows;
}

/** Index of the last frame at or before time t. */
export function frameIndexAt(replay, t) {
  const times = replay.frameTimes;
  let lo = 0;
  let hi = times.length - 1;
  if (hi < 0) return -1;
  while (lo < hi) {
    const mid = (lo + hi + 1) >> 1;
    if (times[mid] <= t) lo = mid;
    else hi = mid - 1;
  }
  return lo;
}

/** Everything the replay shows about one moment. */
export function stateAt(replay, t, frameIndex = frameIndexAt(replay, t)) {
  const frame = replay.frames[frameIndex];
  if (!frame) return null;
  const effect = (id) => replay.effects.get(id);
  return {
    frameIndex,
    active: replay.toPosition(frame.active),
    hp: frame.hp,
    toughness: frame.toughness,
    broken: replay.brokenAt(frame),
    pursuit: frame.pursuit ?? 0,
    marks: frame.marks ?? {},
    enemyEffects: frame.enemy.map(effect).filter(Boolean),
    members: frame.team.map((m, i) => ({
      position: replay.members[i].position,
      energy: m.energy,
      damage: m.damage,
      kiboDamage: m.kiboDamage ?? 0,
      panel: m.panel,
      // The kibo's own sheet at this moment: its panel for a hit of its element, its break power
      // and its energy, out of a full gauge (`maxEnergy`). Results saved before a kibo's
      // signature move needed energy have no gauge: both are null there.
      kibo: m.kibo?.panel
        ? {
            panel: m.kibo.panel,
            breakPower: m.kibo.breakPower ?? 0,
            hpFraction: m.kibo.hpFraction ?? 1,
            energy: m.kibo.maxEnergy ? (m.kibo.energy ?? 0) : null,
            maxEnergy: m.kibo.maxEnergy || null,
          }
        : null,
      cooldowns: Object.entries(m.cooldowns ?? {}).map(([key, cd]) => ({ key, until: cd.untilMs, total: Math.max(1, cd.untilMs - cd.fromMs) })),
      effects: m.effects.map(effect).filter(Boolean),
    })),
  };
}

/** Index of the first log row at or after time t. */
export function logIndexAt(replay, t) {
  const log = replay.log;
  let lo = 0;
  let hi = log.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (log[mid].time < t) lo = mid + 1;
    else hi = mid;
  }
  return lo;
}

/** Start times of every input, for stepping through the rotation. */
export const actionTimes = (replay) => [...new Set([0, ...replay.casts.map((c) => c.start), ...replay.casts.map((c) => c.end), replay.duration])].sort((a, b) => a - b);
