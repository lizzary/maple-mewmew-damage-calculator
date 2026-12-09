import { useCallback, useEffect, useRef, useState } from 'react';
import { t } from '../../../i18n/index.js';
import { filledPositions } from '../../../data/team.js';
import { MAX_ACTIONS, isFull } from '../../../data/sequence.js';
import { seconds as formatSeconds } from '../../../data/format.js';
import {
  useCatalogModel,
  useTeam,
  useSequence,
  useComposer,
  useRun,
  useStale,
  usePrefs,
  useCanUndo,
  useCanRedo,
  sequenceActions,
  prefActions,
  compute,
} from '../../../bridge/session.js';
import { useHotkeys, useIsMobile } from '../../../bridge/ui.js';
import { Button, IconButton } from '../../kit/Button.jsx';
import { Popover } from '../../kit/Popover.jsx';
import { Switch } from '../../kit/Segmented.jsx';
import { Keycap, SectionTitle, Spinner } from '../../kit/Bits.jsx';
import { useConfirm } from '../../kit/Confirm.jsx';
import { toast } from '../../kit/Toast.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { Tape } from './Tape.jsx';
import { ActionPad } from './ActionPad.jsx';
import styles from './Composer.module.css';

export function Composer({ onComputed }) {
  const catalog = useCatalogModel();
  const team = useTeam();
  const sequence = useSequence();
  const composer = useComposer();
  const run = useRun();
  const stale = useStale();
  const prefs = usePrefs();
  const canUndo = useCanUndo();
  const canRedo = useCanRedo();
  const mobile = useIsMobile();
  const [shake, setShake] = useState(null);
  const [ask, confirmDialog] = useConfirm();
  const shakeTimer = useRef(0);

  const filled = filledPositions(team);
  const model = composer.model;
  const ready = composer.status === 'ready';
  const active = model?.cursor?.active ?? filled[0] ?? null;
  const empty = filled.length === 0;
  const full = isFull(sequence);

  const refuse = useCallback((key, reason) => {
    clearTimeout(shakeTimer.current);
    setShake(key);
    shakeTimer.current = setTimeout(() => setShake(null), 360);
    if (reason) toast(reason, { tone: 'warn', duration: 2200 });
  }, []);

  const insert = useCallback(
    (action, position) => {
      if (empty) return;
      const key = action === 'switch' ? `switch-${position}` : action;
      const tooMany = () => refuse(key, t('composer.full', { n: MAX_ACTIONS }));
      if (full) return tooMany();
      if (action === 'switch') {
        if (!team.slots[position]) return;
        if (position === active && ready) return refuse(key);
        if (!sequenceActions.insert('switch', position)) tooMany();
        return;
      }
      const option = model?.options?.[action];
      if (ready && option && !option.ok) return refuse(action, option.reason);
      if (!sequenceActions.insert(action)) tooMany();
    },
    [active, empty, full, model, ready, refuse, team.slots],
  );

  const runCompute = useCallback(() => {
    if (empty || !sequence.items.length) return;
    compute();
    onComputed?.();
  }, [empty, onComputed, sequence.items.length]);

  useHotkeys(
    {
      j: () => insert('light'),
      k: () => insert('heavy'),
      e: () => insert('e'),
      q: () => insert('q'),
      r: () => insert('kibo'),
      1: () => insert('switch', 0),
      2: () => insert('switch', 1),
      3: () => insert('switch', 2),
      Backspace: sequenceActions.removeBefore,
      Delete: sequenceActions.removeAfter,
      ArrowLeft: () => sequenceActions.setCaret(sequence.caret - 1),
      ArrowRight: () => sequenceActions.setCaret(sequence.caret + 1),
      Home: () => sequenceActions.setCaret(0),
      End: () => sequenceActions.setCaret(sequence.items.length),
      'mod+z': sequenceActions.undo,
      'mod+shift+z': sequenceActions.redo,
      'mod+y': sequenceActions.redo,
      'mod+Enter': runCompute,
    },
    !mobile,
  );

  useEffect(() => () => clearTimeout(shakeTimer.current), []);

  const failed = model?.failed;
  const running = run.status === 'running';
  // A result restored from the history or favorites matches the editor but was not computed now.
  const upToDate = Boolean(run.replay) && !stale && run.status === 'ready' && !run.origin;
  const computeLabel = running ? t('composer.computing') : upToDate ? t('composer.upToDate') : run.replay && (stale || run.origin) ? t('composer.recompute') : t('composer.compute');

  return (
    <section className={styles.composer} aria-label={t('composer.title')}>
      <SectionTitle
        aside={
          <>
            {model && sequence.items.length > 0 && (
              <span className={styles.summary}>
                <span className={styles.total}>{formatSeconds(model.duration)}</span>
                <span className={`${styles.count} ${full ? styles.countFull : ''}`} title={full ? t('composer.full', { n: MAX_ACTIONS }) : undefined}>
                  {t('composer.count', { n: sequence.items.length, max: MAX_ACTIONS })}
                </span>
              </span>
            )}
            <IconButton icon="undo" size="sm" label={`${t('composer.undo')} (Ctrl+Z)`} disabled={!canUndo} onClick={sequenceActions.undo} />
            <IconButton icon="redo" size="sm" label={`${t('composer.redo')} (Ctrl+Shift+Z)`} disabled={!canRedo} onClick={sequenceActions.redo} />
            <IconButton icon="trash" size="sm" label={t('composer.clear')} disabled={!sequence.items.length} onClick={() => ask(t('composer.clearConfirm'), sequenceActions.clear, { tone: 'danger' })} />
            {!mobile && <ShortcutSheet />}
          </>
        }
      >
        {t('composer.title')}
      </SectionTitle>

      <Tape team={team} catalog={catalog} sequence={sequence} model={model} start={filled[0] ?? 0} emptyHint={empty ? t(mobile ? 'composer.emptyTeamMobile' : 'composer.emptyTeam') : t('composer.empty')} />

      {failed && (
        <div className={styles.failure} role="alert">
          <Icon name="warning" size={16} />
          <span className={styles.failureStep}>{t('composer.stepFailed', { n: failed.index + 1 })}</span>
          <span>{failed.reason}</span>
          <Button size="sm" variant="ghost" onClick={() => sequenceActions.setCaret(failed.index)}>
            {t('composer.insertHere')}
          </Button>
        </div>
      )}

      <div className={styles.dock}>
        {!empty && <ActionPad team={team} catalog={catalog} model={model} ready={ready} active={active} onInsert={insert} shake={shake} compact={mobile} full={full} />}
        <div className={styles.computeBox}>
          <Button
            variant="primary"
            size="lg"
            icon={running ? undefined : upToDate ? 'check' : 'sparkle'}
            busy={running}
            disabled={empty || !sequence.items.length}
            onClick={runCompute}
            title={mobile ? undefined : 'Ctrl + Enter'}
            className={`${styles.compute} ${stale && run.replay ? styles.attention : ''}`}
          >
            {running && <Spinner size={16} />}
            {computeLabel}
          </Button>
          <Switch checked={prefs.autoRun} onChange={prefActions.setAutoRun} label={t('composer.autoRun')} />
        </div>
      </div>
      {confirmDialog}
    </section>
  );
}

function ShortcutSheet() {
  const rows = [
    [['J'], 'light'],
    [['K'], 'heavy'],
    [['E'], 'e'],
    [['Q'], 'q'],
    [['R'], 'kibo'],
    [['1', '2', '3'], 'switch'],
    [['←', '→'], 'move'],
    [['Backspace'], 'remove'],
    [['Delete'], 'removeNext'],
    [['Ctrl', 'Z'], 'undo'],
    [['Ctrl', 'Shift', 'Z'], 'redo'],
    [['Ctrl', 'Enter'], 'compute'],
  ];
  return (
    <Popover width={280} trigger={({ toggle, ref, open }) => <IconButton ref={ref} icon="keyboard" size="sm" label={t('composer.shortcuts')} onClick={toggle} active={open} />}>
      <div className={styles.shortcuts}>
        <div className={styles.shortcutTitle}>{t('composer.shortcuts')}</div>
        {rows.map(([keys, name]) => (
          <div key={name} className={styles.shortcut}>
            <span>{t(`composer.keys.${name}`)}</span>
            <span className={styles.keys}>
              {keys.map((k) => (
                <Keycap key={k}>{k}</Keycap>
              ))}
            </span>
          </div>
        ))}
        <div className={styles.shortcut}>
          <span>{t('composer.hold')}</span>
          <span className={styles.keys}>
            <Icon name="light" size={14} />
          </span>
        </div>
      </div>
    </Popover>
  );
}
