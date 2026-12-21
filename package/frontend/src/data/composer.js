// Shapes a probe result for the rotation editor.
import { t } from '../i18n/index.js';
import { ACTIONS } from './sequence.js';
import { jointStrikeMove } from './catalog.js';
import { countdown, floorTenth, trim } from './format.js';
import { readTiming, timeAxes } from './timeAxis.js';

/** A number as the backend prints it (Go's %g), exponent included: 49.25553894042969, 1.52587890625e-05. */
const NUMBER = String.raw`-?\d+(?:\.\d+)?(?:e[-+]?\d+)?`;
const ENERGY_SHORT = new RegExp(`能量不足（(${NUMBER})/(${NUMBER})）`, 'g');

/**
 * A backend reason with its countdown in seconds: "闪亮旋风冷却还剩 22000 ms" and
 * "震地回响冷却中，还需 500 毫秒" read "… 22 秒" and "… 0.5 秒". Countdowns round up
 * to a tenth, so "切换角色冷却中，还需 83 毫秒" reads "… 0.1 秒", never 0. Energy reads
 * to a tenth, rounded down like the gauges: "星决能量不足（1.4178000000000004/100）" and
 * "震地回响奇波能量不足（99.96/100）" read "（1.4/100）" and "（99.9/100）".
 */
export function readableReason(reason) {
  if (!reason) return reason ?? null;
  return reason
    .replace(/(\d+)\s*(?:毫秒|ms(?![A-Za-z]))/g, (_, ms) => t('common.seconds', { n: trim(countdown(Number(ms)), 1) }))
    .replace(ENERGY_SHORT, (_, have, full) => `能量不足（${trim(floorTenth(Number(have)), 1)}/${trim(Number(full), 1)}）`);
}

/**
 * Once the battle is on, every switch puts the whole team on one cooldown. The backend
 * keeps it with the member on the field; null when a switch may go at the cursor.
 */
function switchCooldown(cursor) {
  for (const member of cursor.team ?? []) {
    const cd = member.cooldowns?.switch;
    if (cd && cd.untilMs > cursor.timeMs) return { remaining: cd.untilMs - cursor.timeMs, total: Math.max(1, cd.untilMs - cd.fromMs) };
  }
  return null;
}

/**
 * Why no joint strike is offered at the cursor: the member on the field carries no kibo to
 * strike with, or the dummy's toughness gives no chance for one (it has to be finite, not yet
 * broken and down to its last 27.5%).
 */
function jointStrikeClosed(cursor, request) {
  const lead = cursor ? request.body?.team?.[cursor.active - 1] : null;
  return t(lead && !lead.kibo ? 'composer.jointStrikeNoKibo' : 'composer.jointStrikeClosed');
}

/**
 * @param probe     POST /api/probe response
 * @param request   result of buildRequest (positions, invalid, indexMap, body)
 * @param sequence  the edited sequence
 */
export function composerModel(probe, request, sequence) {
  const { positions, invalid, indexMap } = request;
  const toPosition = (slot) => positions[slot - 1] ?? null;
  const invalidAt = new Map(invalid.map((x) => [x.index, x.position]));
  const failedRequestIndex = probe?.error?.step ?? null;
  const failedIndex = failedRequestIndex == null ? null : indexMap[failedRequestIndex];

  // Per sequence item: time span, resulting lead and what it performed.
  const steps = sequence.items.map((input, index) => ({
    uid: input.uid,
    index,
    start: null,
    end: null,
    active: null,
    casts: [],
    state: invalidAt.has(index) ? 'invalid' : 'pending',
    reason: null,
  }));
  probe?.steps?.forEach((step, requestIndex) => {
    const index = indexMap[requestIndex];
    if (index == null) return;
    Object.assign(steps[index], { start: step.startMs, end: step.endMs, active: toPosition(step.active), state: 'ok' });
  });
  probe?.casts?.forEach((cast) => {
    const index = indexMap[cast.step];
    if (index == null) return;
    steps[index].casts.push({ ...cast, position: toPosition(cast.slot) });
  });
  if (failedIndex != null) {
    steps[failedIndex].state = 'failed';
    steps[failedIndex].reason = readableReason(probe.error.reason);
    for (const step of steps) if (step.index > failedIndex && step.state === 'pending') step.state = 'skipped';
  }

  const cursor = probe?.cursor
    ? {
        time: probe.cursor.timeMs,
        active: toPosition(probe.cursor.active),
        started: probe.cursor.started,
        marks: probe.cursor.marks ?? {},
        members: Object.fromEntries(
          (probe.cursor.team ?? []).map((m, i) => [
            positions[i],
            {
              energy: m.energy,
              // A kibo's signature move needs its own gauge full, apart from the 星决 energy;
              // both null for a member without a kibo.
              kiboEnergy: m.kiboMaxEnergy ? (m.kiboEnergy ?? 0) : null,
              kiboMaxEnergy: m.kiboMaxEnergy || null,
              cooldowns: Object.fromEntries(
                Object.entries(m.cooldowns ?? {}).map(([key, cd]) => [
                  key,
                  { remaining: cd.untilMs - probe.cursor.timeMs, total: Math.max(1, cd.untilMs - cd.fromMs) },
                ]),
              ),
            },
          ]),
        ),
        switchCooldown: switchCooldown(probe.cursor),
      }
    : null;

  // The backend checks nothing at a cursor that sits after a failed input.
  const afterFailure = probe && !probe.cursor && failedIndex != null ? t('composer.afterFailure', { n: failedIndex + 1 }) : null;
  const options = { switch: {} };
  for (const action of ACTIONS) options[action] = { ok: false, reason: afterFailure, casts: [] };
  // The backend offers a joint strike only while the dummy's toughness leaves the chance for
  // one: until then it stays closed, with the reason pressing F is refused.
  options.jointStrike = { open: false, ok: false, reason: afterFailure ?? jointStrikeClosed(probe?.cursor, request), casts: [] };
  probe?.options?.forEach((option) => {
    const entry = {
      ok: option.ok,
      reason: readableReason(option.reason),
      duration: option.ok ? option.endMs - option.startMs : null,
      casts: (option.casts ?? []).map((c) => ({ ...c, position: toPosition(c.slot) })),
    };
    if (option.action === 'switch') options.switch[toPosition(option.slot)] = entry;
    else if (option.action === 'jointStrike') options.jointStrike = { ...entry, open: true };
    else options[option.action] = entry;
  });

  // Step times are global; `axes` places them on either timeline (see timeAxis.js).
  const timing = readTiming(probe);
  return {
    steps,
    axes: timeAxes(timing),
    failed: failedIndex != null ? { index: failedIndex, reason: steps[failedIndex].reason } : null,
    invalid: invalid.map((x) => x.index),
    cursor,
    options,
  };
}

/**
 * Name to show for what the next press of an action would do. A joint strike goes by its
 * kibo's move: "星结合击·灵蝶舞" reads "灵蝶舞".
 */
export function optionName(option) {
  const cast = option?.casts?.[0];
  if (!cast) return null;
  return cast.input === 'jointStrike' ? jointStrikeMove(cast.name) : cast.name;
}
