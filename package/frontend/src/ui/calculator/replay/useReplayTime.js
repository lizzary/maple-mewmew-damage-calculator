// Time-derived selectors for the replay; each re-renders only when its value changes.
import { frameIndexAt, logIndexAt } from '../../../data/replay.js';
import { countdown } from '../../../data/format.js';
import { usePlayback } from '../../../bridge/playback.js';

export const useFrameIndex = (replay) => usePlayback((s) => frameIndexAt(replay, s.time));
export const useLogIndex = (replay) => usePlayback((s) => logIndexAt(replay, s.time));
export const usePlayTime = () => usePlayback((s) => s.time);
/** Time rounded to `step` ms, for readouts that need not repaint every frame. */
export const useCoarseTime = (step = 100) => usePlayback((s) => Math.floor(s.time / step) * step);
/**
 * Seconds from the playhead to `until`, rounded up to a tenth (see `countdown`) and 0
 * once it has passed. Exact where a coarse time would be off by up to a tenth: a switch
 * cooldown lasts only 0.4 s.
 */
export const useTimeLeft = (until) => usePlayback((s) => countdown(until - s.time));
