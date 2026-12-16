import { useRef, useState } from 'react';
import styles from './NumberField.module.css';

const coarse = () => typeof window !== 'undefined' && window.matchMedia?.('(pointer: coarse)').matches;
const SHAKE = [{ transform: 'translateX(-3px)' }, { transform: 'translateX(3px)' }, { transform: 'none' }];

/**
 * A whole number too large to step through, such as a health pool. It reads with digit
 * grouping (`format`) and is typed as plain digits: Enter or leaving the field keeps the
 * number, Escape takes the edit back. A number outside min and max is pulled back to the
 * nearer one with a shake. An emptied field gives null, for "no value of its own".
 */
export function NumberField({ value, min = 0, max = Number.MAX_SAFE_INTEGER, onChange, label, format = String, disabled = false, disabledText = '', className = '' }) {
  const box = useRef(null);
  // The digits being typed; null when the field is not being edited.
  const [draft, setDraftState] = useState(null);
  const draftRef = useRef(null);
  const setDraft = (text) => {
    draftRef.current = text;
    setDraftState(text);
  };

  const finish = () => {
    const text = draftRef.current;
    if (text == null) return;
    if (text === '') {
      // Show what the field falls back to at once.
      setDraft(null);
      onChange(null);
      return;
    }
    const typed = Number(text);
    const kept = Math.max(min, Math.min(max, typed));
    if (kept !== typed) box.current?.animate(SHAKE, { duration: 220, easing: 'ease-out' });
    setDraft(String(kept));
    if (kept !== value) onChange(kept);
  };

  const shown = disabled ? disabledText : (draft ?? (value == null ? '' : format(value)));
  return (
    <span ref={box} className={`${styles.root} ${disabled ? styles.disabled : ''} ${className}`}>
      <input
        className={styles.field}
        type="text"
        inputMode="numeric"
        enterKeyHint="done"
        autoComplete="off"
        spellCheck={false}
        aria-label={label}
        disabled={disabled}
        maxLength={draft == null ? undefined : String(max).length}
        value={shown}
        onFocus={(e) => {
          setDraft(value == null ? '' : String(value));
          const input = e.currentTarget;
          requestAnimationFrame(() => input.select());
        }}
        onChange={(e) => setDraft(e.target.value.replace(/\D/g, ''))}
        onBlur={() => {
          finish();
          setDraft(null);
        }}
        onKeyDown={(e) => {
          if (e.key === 'Enter') {
            e.preventDefault();
            finish();
            if (coarse()) e.currentTarget.blur();
            else e.currentTarget.select();
          } else if (e.key === 'Escape' && draftRef.current != null) {
            e.preventDefault();
            e.stopPropagation();
            setDraft(null);
            e.currentTarget.blur();
          }
        }}
      />
    </span>
  );
}
