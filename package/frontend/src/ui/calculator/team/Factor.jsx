// Kibo factors (因子): a name plate in the factor's colours and the cards to pick them from.
import { factorDescription, factorTierLabel } from '../../../data/labels.js';
import { Icon } from '../../icons/Icon.jsx';
import styles from './Factor.module.css';

// Innate tiers by colour, highest first: gold, purple, blue. Flash factors take many colours.
const TONE = { 卓越: 'gold', 优良: 'purple', 普通: 'blue' };
const toneOf = (factor) => (factor.kind === 'flash' ? 'flash' : (TONE[factor.rarity] ?? 'plain'));

/** A factor's name on the colours of its tier; the tier itself is named for screen readers and on hover. */
export function FactorPlate({ factor, className = '' }) {
  const tier = factorTierLabel(factor);
  return (
    <span className={`${styles.plate} ${styles[toneOf(factor)]} ${className}`} title={tier}>
      <Icon name="factor" size={14} />
      {factor.name}
      {tier && <span className="visually-hidden"> · {tier}</span>}
    </span>
  );
}

/**
 * The factors a kibo can have in one slot, as cards to pick from. The chosen card takes
 * on its factor's colours. With `optional` the slot may stay empty: clicking the chosen
 * card again clears it.
 */
export function FactorPicker({ factors, value, onChange, optional = false }) {
  return (
    <div className={styles.options}>
      {factors.map((factor) => {
        const selected = factor.id === value;
        return (
          <button
            key={factor.id}
            type="button"
            className={`${styles.option} ${styles[toneOf(factor)]} ${selected ? styles.selected : ''}`}
            aria-pressed={selected}
            onClick={() => {
              if (!selected) onChange(factor.id);
              else if (optional) onChange(null);
            }}
          >
            <span className={styles.head}>
              <FactorPlate factor={factor} />
              <Icon name="check" size={16} strokeWidth={2.2} className={styles.check} />
            </span>
            <span className={styles.text}>{factorDescription(factor)}</span>
          </button>
        );
      })}
    </div>
  );
}

/** The factors a kibo can have in one slot, to read (the codex). */
export function FactorList({ factors }) {
  return (
    <ul className={styles.options}>
      {factors.map((factor) => (
        <li key={factor.id} className={styles.option}>
          <span className={styles.head}>
            <FactorPlate factor={factor} />
          </span>
          <span className={styles.text}>{factorDescription(factor)}</span>
        </li>
      ))}
    </ul>
  );
}
