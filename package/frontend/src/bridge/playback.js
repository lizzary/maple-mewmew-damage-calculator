// Playback clock for the replay. Time advances with requestAnimationFrame;
// components subscribe to the parts they need so a frame only re-renders them.
import { useSyncExternalStore } from 'react';
import { createStore } from '../data/store.js';

const clock = createStore({ time: 0, playing: false, speed: 1, duration: 0, scrubbing: false });
let frame = 0;
let last = 0;
let armed = false;

function tick(now) {
  const s = clock.get();
  const elapsed = Math.min(64, now - last);
  last = now;
  const time = Math.min(s.duration, s.time + elapsed * s.speed);
  if (time >= s.duration) {
    clock.set({ ...s, time: s.duration, playing: false });
    frame = 0;
    return;
  }
  clock.set({ ...s, time });
  frame = requestAnimationFrame(tick);
}

export const playback = {
  get: clock.get,
  subscribe: clock.subscribe,
  play() {
    const s = clock.get();
    if (s.playing || s.duration <= 0) return;
    const time = s.time >= s.duration ? 0 : s.time;
    clock.set({ ...s, time, playing: true });
    last = performance.now();
    cancelAnimationFrame(frame);
    frame = requestAnimationFrame(tick);
  },
  pause() {
    cancelAnimationFrame(frame);
    frame = 0;
    const s = clock.get();
    if (s.playing) clock.set({ ...s, playing: false });
  },
  toggle() {
    if (clock.get().playing) playback.pause();
    else playback.play();
  },
  seek(time) {
    const s = clock.get();
    const next = Math.max(0, Math.min(s.duration, time));
    if (next !== s.time) clock.set({ ...s, time: next });
  },
  setSpeed(speed) {
    clock.set({ ...clock.get(), speed });
  },
  setScrubbing(scrubbing) {
    clock.set({ ...clock.get(), scrubbing });
  },
  /** Ask the next loaded run to play from the start. */
  arm() {
    armed = true;
  },
  /** Take back arm() when no run is coming after all. */
  disarm() {
    armed = false;
  },
  /** Load a new run: keep the position when it still fits, or play if armed. */
  load(duration) {
    playback.pause();
    const s = clock.get();
    const autoplay = armed;
    armed = false;
    clock.set({ ...s, duration, time: autoplay ? 0 : Math.min(s.time, duration) });
    if (autoplay) playback.play();
  },
};

export function usePlayback(selector) {
  return useSyncExternalStore(playback.subscribe, () => selector(playback.get()));
}
