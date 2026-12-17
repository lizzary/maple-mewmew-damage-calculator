import { memo, useMemo, useRef } from 'react';
import { t } from '../../../i18n/index.js';
import { actionTimes } from '../../../data/replay.js';
import { clock } from '../../../data/format.js';
import { playback, usePlayback } from '../../../bridge/playback.js';
import { hotkeyZone, useHotkeys, useIsMobile } from '../../../bridge/ui.js';
import { IconButton } from '../../kit/Button.jsx';
import { Segmented } from '../../kit/Segmented.jsx';
import { Icon } from '../../icons/Icon.jsx';
import styles from './Transport.module.css';

const SPEEDS = [0.25, 0.5, 1, 2, 4];

export function Transport({ replay }) {
  const playing = usePlayback((s) => s.playing);
  const speed = usePlayback((s) => s.speed);
  const mobile = useIsMobile();
  const marks = useMemo(() => actionTimes(replay), [replay]);

  const step = (direction) => {
    const now = playback.get().time;
    const next = direction > 0 ? marks.find((m) => m > now + 1) : [...marks].reverse().find((m) => m < now - 1);
    playback.pause();
    playback.seek(next ?? (direction > 0 ? replay.duration : 0));
  };

  // The rotation editor extends its selection with the same keys while it has the keyboard.
  const stepKey = (direction) => () => (hotkeyZone() === 'composer' ? false : step(direction));
  useHotkeys({ 'shift+ArrowLeft': stepKey(-1), 'shift+ArrowRight': stepKey(1) }, !mobile, { zone: 'replay' });

  return (
    <div className={styles.transport}>
      <div className={styles.controls}>
        <IconButton icon="restart" label={t('replay.restart')} onClick={() => (playback.pause(), playback.seek(0))} />
        <IconButton icon="prev" label={t('replay.prev')} onClick={() => step(-1)} />
        <button type="button" className={styles.play} onClick={playback.toggle} aria-label={playing ? t('replay.pause') : t('replay.play')} title={`${playing ? t('replay.pause') : t('replay.play')} (Space)`}>
          <Icon name={playing ? 'pause' : 'play'} size={20} />
        </button>
        <IconButton icon="next" label={t('replay.next')} onClick={() => step(1)} />
      </div>
      <Clock duration={replay.duration} />
      <Scrubber replay={replay} />
      <Segmented
        size="sm"
        value={speed}
        onChange={playback.setSpeed}
        ariaLabel={t('replay.speed')}
        options={(mobile ? SPEEDS.slice(1, 4) : SPEEDS).map((s) => ({ value: s, label: `${s}×` }))}
      />
    </div>
  );
}

function Clock({ duration }) {
  const time = usePlayback((s) => Math.floor(s.time / 10) * 10);
  return (
    <span className={styles.clock}>
      <span className={styles.now}>{clock(time)}</span>
      <span className={styles.of}>/ {clock(duration)}</span>
    </span>
  );
}

// Cast ticks do not move with the playhead, so they render once per run.
const Ticks = memo(function Ticks({ replay }) {
  return replay.casts
    .filter((c) => c.input !== 'kibo')
    .map((c) => <span key={c.id} className={styles.tick} style={{ left: `${(c.start / Math.max(1, replay.duration)) * 100}%`, background: `var(--slot-${c.position + 1})` }} />);
});

function Scrubber({ replay }) {
  const track = useRef(null);
  const fraction = usePlayback((s) => (s.duration > 0 ? s.time / s.duration : 0));
  const resume = useRef(false);
  const seekTo = (clientX) => {
    const rect = track.current.getBoundingClientRect();
    playback.seek(((clientX - rect.left) / rect.width) * replay.duration);
  };
  const release = (e) => {
    if (!e.currentTarget.hasPointerCapture(e.pointerId)) return;
    playback.setScrubbing(false);
    if (resume.current) playback.play();
  };
  return (
    <div
      ref={track}
      className={styles.scrubber}
      role="slider"
      tabIndex={0}
      aria-label={t('replay.timeline')}
      aria-valuemin={0}
      aria-valuemax={replay.duration}
      aria-valuenow={Math.round(fraction * replay.duration)}
      onPointerDown={(e) => {
        e.currentTarget.setPointerCapture(e.pointerId);
        resume.current = playback.get().playing;
        playback.pause();
        playback.setScrubbing(true);
        seekTo(e.clientX);
      }}
      onPointerMove={(e) => e.currentTarget.hasPointerCapture(e.pointerId) && seekTo(e.clientX)}
      onPointerUp={release}
      onPointerCancel={release}
      onKeyDown={(e) => {
        const delta = { ArrowLeft: -100, ArrowRight: 100 }[e.key];
        if (delta) {
          e.preventDefault();
          e.stopPropagation();
          playback.seek(playback.get().time + delta);
        }
      }}
    >
      <div className={styles.rail}>
        <div className={styles.progress} style={{ width: `${fraction * 100}%` }} />
        <Ticks replay={replay} />
      </div>
      <span className={styles.thumb} style={{ left: `${fraction * 100}%` }}>
        <Icon name="paw" size={14} />
      </span>
    </div>
  );
}
