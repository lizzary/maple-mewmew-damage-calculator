import { useEffect, useRef, useState } from 'react';
import { Icon } from '../icons/Icon.jsx';
import styles from './Stepper.module.css';

const clamp = (v, lo, hi) => Math.min(hi, Math.max(lo, v));
const coarse = () => typeof window !== 'undefined' && window.matchMedia?.('(pointer: coarse)').matches;
// A wheel step: about one notch of a mouse wheel, or a short swipe on a trackpad.
const WHEEL_STEP = 48;

/**
 * Minus / value / plus. Holding a button repeats, and the value is a field: type a
 * number and press Enter or leave the field, use the arrow keys, Home and End, or turn
 * the wheel while it has focus. Out-of-range numbers are pulled back to min or max.
 *
 * A null `value` stands for several values that differ; `spread` gives their lowest
 * and highest, and − or + first brings them all to that lowest or highest.
 */
export function Stepper({ value, min = 1, max = 12, onChange, label, prefix = '', size = 'md', spread }) {
  const timer = useRef(0);
  const field = useRef(null);
  const selectOnUp = useRef(false);
  const latest = useRef(value);
  latest.current = value;
  // The text being typed; null when the field is not being edited.
  const [draft, setDraftState] = useState(null);
  const draftRef = useRef(null);
  const setDraft = (text) => {
    draftRef.current = text;
    setDraftState(text);
  };
  useEffect(() => () => clearTimeout(timer.current), []);

  const commit = (next, typed = false) => {
    const clamped = clamp(next, min, max);
    if (typed && clamped !== next) {
      field.current?.parentElement?.animate([{ transform: 'translateX(-3px)' }, { transform: 'translateX(3px)' }, { transform: 'none' }], { duration: 220, easing: 'ease-out' });
    }
    if (draftRef.current != null) setDraft(String(clamped));
    if (clamped === latest.current) return false;
    latest.current = clamped;
    onChange(clamped);
    return true;
  };

  // A step starts from the number being typed, if any, else the current value.
  const nudge = (delta) => {
    const typed = parseInt(draftRef.current ?? '', 10);
    const from = Number.isFinite(typed) ? typed : latest.current;
    if (from == null) return commit(delta > 0 ? (spread?.[1] ?? max) : (spread?.[0] ?? min));
    return commit(from + delta);
  };
  const nudgeRef = useRef(nudge);
  nudgeRef.current = nudge;

  const finish = () => {
    const typed = parseInt(draftRef.current ?? '', 10);
    if (Number.isFinite(typed)) commit(typed, true);
  };

  // The wheel changes the value only while the field has focus, so scrolling the
  // page past a stepper never edits it. React's wheel handler is passive.
  useEffect(() => {
    const el = field.current;
    if (!el) return undefined;
    let pending = 0;
    const onWheel = (e) => {
      if (document.activeElement !== el) return;
      e.preventDefault();
      pending += e.deltaMode === 1 ? e.deltaY * 16 : e.deltaY;
      while (Math.abs(pending) >= WHEEL_STEP) {
        nudgeRef.current(pending < 0 ? 1 : -1);
        pending -= Math.sign(pending) * WHEEL_STEP;
      }
    };
    const reset = () => (pending = 0);
    el.addEventListener('wheel', onWheel, { passive: false });
    el.addEventListener('blur', reset);
    return () => {
      el.removeEventListener('wheel', onWheel);
      el.removeEventListener('blur', reset);
    };
  }, []);

  const start = (delta) => (e) => {
    if (e.button !== 0) return;
    if (!nudge(delta)) return;
    const repeat = (wait) => {
      timer.current = setTimeout(() => {
        if (nudgeRef.current(delta)) repeat(70);
      }, wait);
    };
    repeat(380);
  };
  const stop = () => clearTimeout(timer.current);
  // Pressing ± keeps the focus where it is, so a number being typed stays editable.
  const keepFocus = (e) => e.preventDefault();

  const onKeyDown = (e) => {
    switch (e.key) {
      case 'Enter':
        e.preventDefault();
        finish();
        if (coarse()) e.currentTarget.blur();
        else e.currentTarget.select();
        break;
      case 'Escape':
        if (draftRef.current == null) return;
        e.preventDefault();
        e.stopPropagation();
        setDraft(null);
        e.currentTarget.blur();
        break;
      case 'ArrowUp':
      case 'ArrowDown':
        e.preventDefault();
        nudge(e.key === 'ArrowUp' ? 1 : -1);
        requestAnimationFrame(() => field.current?.select());
        break;
      case 'Home':
      case 'End':
        e.preventDefault();
        commit(e.key === 'Home' ? min : max);
        requestAnimationFrame(() => field.current?.select());
        break;
      default:
    }
  };

  const mixed = value == null;
  const shown = draft ?? (mixed ? '' : String(value));
  return (
    <div className={`${styles.root} ${styles[size]}`} role="group" aria-label={label}>
      <button
        type="button"
        tabIndex={-1}
        className={styles.button}
        aria-label="−"
        disabled={!mixed && value <= min}
        onMouseDown={keepFocus}
        onPointerDown={start(-1)}
        onPointerUp={stop}
        onPointerLeave={stop}
        onPointerCancel={stop}
      >
        <Icon name="minus" size={14} strokeWidth={2} />
      </button>
      <label className={styles.value}>
        {prefix && <span className={styles.prefix}>{prefix}</span>}
        <input
          ref={field}
          className={styles.field}
          style={{ width: `${Math.max(1, shown.length)}ch` }}
          type="text"
          inputMode="numeric"
          enterKeyHint="done"
          autoComplete="off"
          spellCheck={false}
          role="spinbutton"
          aria-label={label}
          aria-valuemin={min}
          aria-valuemax={max}
          aria-valuenow={mixed ? undefined : value}
          aria-valuetext={mixed ? '–' : `${prefix}${value}`}
          maxLength={String(max).length}
          placeholder={mixed ? '–' : undefined}
          value={shown}
          onFocus={(e) => {
            setDraft(mixed ? '' : String(value));
            e.currentTarget.select();
          }}
          // The click that focuses the field would otherwise drop the selection on mouseup.
          onMouseDown={(e) => {
            if (document.activeElement !== e.currentTarget) selectOnUp.current = true;
          }}
          onMouseUp={(e) => {
            if (selectOnUp.current) e.preventDefault();
            selectOnUp.current = false;
          }}
          onChange={(e) => setDraft(e.target.value.replace(/\D/g, ''))}
          onBlur={() => {
            finish();
            setDraft(null);
          }}
          onKeyDown={onKeyDown}
        />
      </label>
      <button
        type="button"
        tabIndex={-1}
        className={styles.button}
        aria-label="+"
        disabled={!mixed && value >= max}
        onMouseDown={keepFocus}
        onPointerDown={start(1)}
        onPointerUp={stop}
        onPointerLeave={stop}
        onPointerCancel={stop}
      >
        <Icon name="plus" size={14} strokeWidth={2} />
      </button>
    </div>
  );
}
