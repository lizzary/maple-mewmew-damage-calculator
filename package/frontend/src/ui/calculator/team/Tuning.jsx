import { useEffect, useState } from 'react';
import { Tooltip } from '../../kit/Tooltip.jsx';
import styles from './Tuning.module.css';

/** Long enough for the last node of a full step to finish lighting up. */
const SETTLE_MS = 900;

/**
 * Where `value` last moved from, while that step is still playing; once it has settled,
 * and before the first change, the value itself.
 */
function useStepFrom(value) {
  const [step, setStep] = useState({ from: value, to: value });
  if (value !== step.to) setStep({ from: step.to, to: value });
  useEffect(() => {
    if (step.from === step.to) return undefined;
    const timer = setTimeout(() => setStep((s) => (s === step ? { from: s.to, to: s.to } : s)), SETTLE_MS);
    return () => clearTimeout(timer);
  }, [step]);
  return value === step.to ? step.from : value;
}

/**
 * A character's tuning nodes (定弦), each with what it does. Given `onChange` they are
 * the control: picking a node tunes up to it, picking the highest tuned node steps back
 * one, and pointing at a node shows the nodes a click would add or take away. A step
 * lights its nodes one after another, in the order it adds them. `details` false folds
 * what each node does away to its name; a mouse resting on a node still reads it. Without
 * `onChange` they are a plain list, as in the codex.
 */
export function TuningNodes({ nodes, value, onChange, details = true }) {
  const from = useStepFrom(value);
  const [hover, setHover] = useState(null);
  if (!onChange) {
    return (
      <ol className={`${styles.nodes} ${styles.plain}`}>
        {nodes.map((node) => (
          <li key={node.level}>
            <div className={styles.node}>
              <NodeText node={node} />
            </div>
          </li>
        ))}
      </ol>
    );
  }
  // Where a click on the pointed node would leave the tuning.
  const target = hover == null ? null : hover === value ? hover - 1 : hover;
  const low = Math.min(from, value);
  const high = Math.max(from, value);
  return (
    <ol className={`${styles.nodes} ${details ? '' : styles.folded}`} onPointerLeave={() => setHover(null)}>
      {nodes.map((node) => {
        const on = node.level <= value;
        const moved = from !== value && node.level > low && node.level <= high;
        // Nodes are added from the lowest and taken away from the highest.
        const order = moved ? (value > from ? node.level - from - 1 : from - node.level) : 0;
        const adds = target != null && !on && node.level <= target;
        const drops = target != null && on && node.level > target;
        return (
          <li key={node.level}>
            <Tooltip tone="paper" touch="none" side="top" disabled={details || !node.description} delay={420} content={<NodePeek node={node} />}>
              <button
                type="button"
                className={`${styles.node} ${on ? styles.on : ''} ${moved && on ? styles.lit : ''} ${adds ? styles.adds : ''} ${drops ? styles.drops : ''}`}
                style={{ '--order': order }}
                aria-pressed={on}
                onPointerEnter={(e) => e.pointerType === 'mouse' && setHover(node.level)}
                onClick={() => {
                  // The preview waits until the pointer comes back: the node it shows has just changed.
                  setHover(null);
                  onChange(node.level === value ? node.level - 1 : node.level);
                }}
              >
                <NodeText node={node} />
              </button>
            </Tooltip>
          </li>
        );
      })}
    </ol>
  );
}

function NodeText({ node }) {
  return (
    <>
      <span className={styles.badge}>{node.level}</span>
      <span className={styles.name}>{node.name}</span>
      {/* Folds to nothing while the descriptions are hidden. */}
      <span className={styles.fold}>
        <span className={styles.text}>{node.description}</span>
      </span>
    </>
  );
}

/** A folded node's description, read with the mouse resting on it. */
function NodePeek({ node }) {
  return (
    <span className={styles.peek}>
      <strong>{node.name}</strong>
      {node.description}
    </span>
  );
}
