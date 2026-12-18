// The two timelines of a run. The global timeline is the time that really passes; the
// dungeon timeline is the in-game timer, which stands still during a time stop (the
// cut-in of an ultimate, or of some entry skills). The backend records every moment in
// global time and lists the stops. A global moment maps onto the dungeon timeline by
// taking away the time stopped before it, so a stop takes no room there.
//
// Effects, marks and the dummy's break count down on a clock that pauses with the
// dungeon timer; skill and kibo cooldowns and energy keep global time.

export const AXES = ['dungeon', 'global'];
export const DEFAULT_AXIS = 'dungeon';

/**
 * A response's `timeStops` ([{startMs, endMs, elapsedMs}] in global order) as
 * [{start, end, at}]: the global moments a stop begins and ends, and the dungeon time
 * it holds throughout. Results saved before time stops existed have none.
 */
export function readStops(raw) {
  return Array.isArray(raw) ? raw.map((s) => ({ start: s.startMs, end: s.endMs, at: s.elapsedMs })) : [];
}

/** Index of the last stop that begins at or before global time t, or -1. */
function stopIndexAt(stops, t) {
  let lo = 0;
  let hi = stops.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (stops[mid].start <= t) lo = mid + 1;
    else hi = mid;
  }
  return lo - 1;
}

/** The dungeon time at global time t. Every moment of a stop reads the same. */
export function dungeonTime(stops, t) {
  const stop = stops[stopIndexAt(stops, t)];
  return stop ? stop.at + Math.max(0, t - stop.end) : t;
}

/** The first global moment the dungeon timer reads d; for the reading of a stop, the moment it begins. */
export function globalTime(stops, d) {
  let lo = 0;
  let hi = stops.length;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (stops[mid].at < d) lo = mid + 1;
    else hi = mid;
  }
  const stop = stops[lo - 1];
  return stop ? stop.end + (d - stop.at) : d;
}

/** The parts of the stops that fall inside [from, to] (global), each as {start, end, at, index}. */
export function stopsWithin(stops, from, to) {
  const out = [];
  for (let i = Math.max(0, stopIndexAt(stops, from)); i < stops.length && stops[i].start < to; i++) {
    const start = Math.max(from, stops[i].start);
    const end = Math.min(to, stops[i].end);
    if (end > start) out.push({ start, end, at: stops[i].at, index: i });
  }
  return out;
}

/** How long the dungeon timer stood still between two global moments. */
export const stoppedWithin = (stops, from, to) => to - from - (dungeonTime(stops, to) - dungeonTime(stops, from));

/**
 * The timing of a simulate or probe response: its stops, and its length on each
 * timeline. A result saved before time stops existed lasts as long on both.
 */
export function readTiming(response) {
  const stops = readStops(response?.timeStops);
  const duration = response?.durationMs ?? 0;
  return { stops, duration, dungeonDuration: response?.dungeonDurationMs ?? dungeonTime(stops, duration) };
}

/**
 * One timeline to place and read times on: `at(t)` maps a global moment onto it,
 * `from(a)` maps a time on it back to the first global moment shown there (the end of
 * the timeline is the end of the run, even when the run ends in a stop), and
 * `duration` is the length of the run on it.
 */
export function timeAxis(kind, { stops, duration, dungeonDuration }) {
  if (kind === 'global') return { kind, stops, duration, at: (t) => t, from: (a) => a };
  return {
    kind: 'dungeon',
    stops,
    duration: dungeonDuration,
    at: (t) => dungeonTime(stops, t),
    from: (d) => (d >= dungeonDuration ? Math.max(duration, globalTime(stops, d)) : globalTime(stops, d)),
  };
}

/** Both timelines of a response, {dungeon, global}. */
export function timeAxes(timing) {
  return Object.fromEntries(AXES.map((kind) => [kind, timeAxis(kind, timing)]));
}
