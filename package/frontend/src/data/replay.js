// Shapes a POST /api/simulate result for playback: lanes, effect tracks, an event
// log, damage series and the state of every member at any moment.
import { MARK_ELEMENTS } from './catalog.js';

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

/** `builds` is the request's team, by backend slot: it tells whose kibo a shared kibo trait is. */
export function buildReplay(result, { positions, catalog, indexMap, builds = [] }) {
  const toPosition = (slot) => (slot ? (positions[slot - 1] ?? null) : null);
  const duration = result.durationMs;
  const total = result.totalDamage;

  const members = result.team.map((m, i) => {
    const character = catalog.character[m.id];
    return {
      slot: i + 1,
      position: positions[i],
      id: m.id,
      name: character?.name ?? m.id,
      element: character?.element ?? 'none',
      portrait: character?.portrait ?? null,
      family: character?.normalAttack ?? '',
      damage: m.damage,
      share: total > 0 ? m.damage / total : 0,
    };
  });

  const steps = result.steps.map((s, i) => ({
    index: indexMap?.[i] ?? i,
    action: s.action,
    start: s.startMs,
    end: s.endMs,
    active: toPosition(s.active),
  }));

  const casts = result.casts.map((c, i) => ({
    id: i,
    step: indexMap?.[c.step] ?? c.step,
    position: toPosition(c.slot),
    input: c.input,
    action: c.action,
    name: c.name,
    start: c.startMs,
    end: c.endMs,
  }));

  // Effects and their tracks. Refreshes of the same buff from the same source
  // share one track so a reader sees one continuous row.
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
      expectedEnd: e.durationMs > 0 ? e.startMs + e.durationMs : null,
      element: e.element ?? null,
      ownerElement: e.ownerElement ?? null,
      actionFilter: e.actionFilter ?? null,
      kiboOnly: Boolean(e.kiboOnly),
      shield: e.shield ?? 0,
      modifiers: describeModifiers(e.modifiers),
      source: classifySource(e.key, catalog, builds[e.slot - 1]?.kibo?.id ?? null),
    };
    effect.group = effectGroup(effect);
    effects.set(e.id, effect);
  }

  const tracks = new Map();
  for (const effect of [...effects.values()].sort((a, b) => a.start - b.start || a.id - b.id)) {
    const identity = `${effect.group}|${effect.position}|${effect.key}|${effect.linger ? 'linger' : ''}`;
    let track = tracks.get(identity);
    if (!track) {
      track = {
        id: identity,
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
  const effectTracks = [...tracks.values()].sort(
    (a, b) => groupOrder(a.group) - groupOrder(b.group) || a.segments[0].start - b.segments[0].start || a.key.localeCompare(b.key),
  );

  // Hits, cumulative damage and per-skill breakdown.
  const hits = [];
  const series = [];
  const running = Object.fromEntries(members.map((m) => [m.position, 0]));
  const breakdown = Object.fromEntries(members.map((m) => [m.position, new Map()]));
  for (const e of result.events) {
    if (e.kind !== 'hit') continue;
    const position = toPosition(e.slot);
    const damage = e.damage ?? 0;
    const hit = { time: e.timeMs, position, name: e.name, damage, element: e.element ?? null, overlimit: Boolean(e.overlimit), trueDamage: Boolean(e.true), kibo: Boolean(e.kibo) };
    hits.push(hit);
    running[position] += damage;
    const last = series.at(-1);
    const point = { time: e.timeMs, values: { ...running } };
    if (last?.time === e.timeMs) series[series.length - 1] = point;
    else series.push(point);
    const skills = breakdown[position];
    const entry = skills.get(e.name) ?? { name: e.name, damage: 0, count: 0, element: hit.element, overlimit: false, trueDamage: false };
    entry.damage += damage;
    entry.count += 1;
    entry.overlimit ||= hit.overlimit;
    entry.trueDamage ||= hit.trueDamage;
    skills.set(e.name, entry);
  }
  const breakdownRows = members.map((m) => ({
    position: m.position,
    total: m.damage,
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
    total,
    dps: result.dps,
    members,
    memberAt: Object.fromEntries(members.map((m) => [m.position, m])),
    steps,
    casts,
    effects,
    effectTracks,
    hits,
    series,
    breakdown: breakdownRows,
    frames,
    frameTimes,
    marks,
    targetSeries,
    breaks: breakWindows(result.events, toPosition),
    brokenAt,
    target: result.target,
    warnings: result.warnings ?? [],
    log: buildLog(result.events, toPosition, effects),
    toPosition,
  };
}

/**
 * The times the dummy's finite toughness ran out: broken from `start` (toughnessBreak),
 * standing up from `end` (toughnessBreakEnd) and back at full toughness at `recovered`
 * (toughnessReset). A stage the rotation does not reach keeps the time the backend
 * planned for it, past the end of the replay. `position` emptied the toughness.
 */
function breakWindows(events, toPosition) {
  const windows = [];
  let open = null;
  for (const e of events) {
    if (e.kind === 'toughnessBreak') {
      open = { position: toPosition(e.slot), start: e.timeMs, end: e.timeMs + (e.durationMs ?? 0), recovered: null };
      windows.push(open);
    } else if (open && e.kind === 'toughnessBreakEnd') {
      open.end = e.timeMs;
      open.recovered = e.timeMs + (e.durationMs ?? 0);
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
      } else if (e.kind === 'action' || e.kind === 'kibo' || e.kind === 'switch') {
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
      panel: m.panel,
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
