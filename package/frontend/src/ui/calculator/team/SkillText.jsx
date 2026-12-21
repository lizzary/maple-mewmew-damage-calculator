// A skill as the game describes it: a card with its name that can fold its text away, and
// the text itself, whose numbers read at the level the build has. A number that changes
// with the level is marked and lists every level on hover or tap; a kibo's numbers that
// follow its panel show what they come to.
import { useId } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import { t } from '../../../i18n/index.js';
import { statLabel } from '../../../data/labels.js';
import { number, trim } from '../../../data/format.js';
import { useReducedMotion } from '../../../bridge/ui.js';
import { Tooltip } from '../../kit/Tooltip.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { ElementIcon } from '../../icons/ElementIcon.jsx';
import { Moving } from './editorParts.jsx';
import styles from './SkillText.module.css';

const EASE = [0.22, 1, 0.36, 1];

/**
 * A skill's card. `icon`, `kind` (星鸣技…) and `name` head it, `meta` sits at the end of
 * the head (a level, a cooldown). Given `onToggle` the head opens and folds the text;
 * otherwise the text always shows. `accent` names an element whose colours the card takes.
 */
export function SkillCard({ icon, kind, name, meta, open = true, onToggle, accent = 'none', muted = false, className = '', children }) {
  const id = useId();
  const reduced = useReducedMotion();
  const toggles = typeof onToggle === 'function';
  const head = (
    <>
      <span className={styles.badge} aria-hidden="true">
        <Icon name={icon} size={17} />
      </span>
      <span className={styles.titles}>
        <span className={styles.kind}>{kind}</span>
        {name && <span className={styles.name}>{name}</span>}
      </span>
      {meta && <span className={styles.meta}>{meta}</span>}
      {toggles && <Icon name="chevronDown" size={16} className={styles.chevron} />}
    </>
  );
  return (
    <section
      className={`${styles.card} ${open ? styles.open : ''} ${muted ? styles.muted : ''} ${className}`}
      style={{ '--accent': `var(--el-${accent})`, '--accent-ink': `var(--el-${accent}-ink)`, '--accent-soft': `var(--el-${accent}-soft)` }}
    >
      {toggles ? (
        <button type="button" className={`${styles.head} ${styles.toggle}`} aria-expanded={open} aria-controls={id} onClick={onToggle}>
          {head}
        </button>
      ) : (
        <div className={styles.head}>{head}</div>
      )}
      <AnimatePresence initial={false}>
        {open && children && (
          <motion.div
            key="body"
            id={id}
            className={styles.fold}
            initial={{ height: 0, opacity: 0 }}
            animate={{ height: 'auto', opacity: 1 }}
            exit={{ height: 0, opacity: 0 }}
            transition={{ duration: reduced ? 0 : 0.3, ease: EASE }}
          >
            <div className={styles.body}>{children}</div>
          </motion.div>
        )}
      </AnimatePresence>
    </section>
  );
}

/**
 * A description from data/descriptions.js. `unit` says what its levels are: 'level' for
 * skill levels, 'star' for a spirit's stars. `muted` reads it as not in effect.
 */
export function SkillText({ description, unit = 'level', muted = false, className = '' }) {
  if (!description) return null;
  return (
    <div className={`${styles.text} ${muted ? styles.textMuted : ''} ${className}`}>
      {description.paragraphs.map((paragraph, i) => (
        <p key={i} className={paragraph.gap ? styles.gap : undefined}>
          {paragraph.heading && <span className={styles.heading}>{paragraph.heading}</span>}
          {paragraph.parts.map((part, j) => (
            <Part key={j} part={part} unit={unit} muted={muted} />
          ))}
        </p>
      ))}
    </div>
  );
}

function Part({ part, unit, muted }) {
  switch (part.kind) {
    case 'element':
      return (
        <span className={styles.element} style={{ '--el-ink': part.element === 'true' ? 'var(--bell)' : `var(--el-${part.element}-ink)` }}>
          {part.text}
        </span>
      );
    case 'mark':
      return (
        <span className={styles.mark} style={{ '--el-ink': `var(--el-${part.element}-ink)` }}>
          <ElementIcon element={part.element} size={13} title={false} />
          {part.text}
        </span>
      );
    case 'value':
      return <Value part={part} unit={unit} />;
    case 'result':
      return <Result part={part} muted={muted} />;
    default:
      return part.text;
  }
}

const numeric = (text) => Number.parseFloat(text) || 0;

/**
 * A number: marked when it changes with the level, underlined when it is a share of a kibo
 * stat. A description not in effect keeps the marks, in grey.
 */
function Value({ part, unit }) {
  const steps = part.steps;
  const share = part.share;
  const number_ = (
    <span className={`${styles.value} ${steps ? styles.varies : ''} ${share ? styles.share : ''}`} tabIndex={steps || share ? 0 : undefined}>
      <Moving value={numeric(part.text)}>{part.text}</Moving>
      {steps && <Icon name="levels" size={9} className={styles.steps} />}
    </span>
  );
  if (!steps && !share) return number_;
  return (
    <Tooltip tone="paper" touch="tap" delay={180} content={<ValuePeek part={part} unit={unit} />}>
      {number_}
    </Tooltip>
  );
}

function ValuePeek({ part, unit }) {
  const step = (n) => (unit === 'star' ? t('editor.starCount', { n }) : t('common.lv', { n }));
  return (
    <div className={styles.peek}>
      {(part.label || part.steps) && (
        <div className={styles.peekHead}>
          {part.label && <strong>{part.label}</strong>}
          {part.steps && (
            <span className={styles.peekCaption}>
              <Icon name="levels" size={10} />
              {unit === 'star' ? t('skill.byStar') : t('skill.byLevel')}
            </span>
          )}
        </div>
      )}
      {part.steps && (
        <ol className={`${styles.ladder} ${part.steps.length > 6 ? styles.ladderWide : ''}`}>
          {part.steps.map((text, i) => (
            <li key={i} className={i + 1 === part.at ? styles.here : undefined}>
              <span>{step(i + 1)}</span>
              <strong>{text}</strong>
            </li>
          ))}
        </ol>
      )}
      {part.share && (
        <div className={styles.formula}>
          <span className={styles.formulaResult}>≈ {number(part.share.amount)}</span>
          <span>
            {statLabel(part.share.stat)} {number(part.share.statValue)} × {trim(part.share.percent, 4)}%
          </span>
        </div>
      )}
    </div>
  );
}

/** What a kibo clause that follows its panel comes to with the panel set now. */
function Result({ part, muted }) {
  const chip = (
    <span className={styles.result} tabIndex={muted ? undefined : 0}>
      <span className={styles.resultLabel}>{t('skill.current')}</span>
      <Moving value={part.value}>{part.text}</Moving>
      {part.capped && <span className={styles.capTag}>{t('skill.atCap')}</span>}
    </span>
  );
  if (muted) return chip;
  return (
    <Tooltip tone="paper" touch="tap" delay={180} content={<ResultPeek part={part} />}>
      {chip}
    </Tooltip>
  );
}

function ResultPeek({ part }) {
  const pct = (n) => `${trim(n, 4)}%`;
  return (
    <div className={styles.peek}>
      <div className={styles.peekHead}>
        <strong>{t('skill.current')} {part.text}</strong>
        <span className={styles.peekCaption}>{t('skill.fromPanel')}</span>
      </div>
      <div className={styles.formula}>
        <span>
          {pct(part.base)} + {pct(part.per)} × {statLabel(part.stat)} {number(part.statValue)} ÷ {part.step}
        </span>
        <span className={styles.formulaNote}>{part.uncapped ? t('skill.uncapped') : part.capped ? t('skill.capped', { cap: pct(part.cap) }) : t('skill.cap', { cap: pct(part.cap) })}</span>
      </div>
    </div>
  );
}
