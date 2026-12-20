import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { motion } from 'motion/react';
import { t } from '../../../i18n/index.js';
import { filledPositions } from '../../../data/team.js';
import { ACTION_KEYS, MAX_ACTIONS, fits, fromKeys, isFull, selection } from '../../../data/sequence.js';
import { seconds as formatSeconds } from '../../../data/format.js';
import {
  useCatalogModel,
  useTeam,
  useSequence,
  useComposer,
  useRun,
  useStale,
  usePrefs,
  useCanPaste,
  useCanUndo,
  useCanRedo,
  useTimeAxis,
  sequenceActions,
  prefActions,
  compute,
} from '../../../bridge/session.js';
import { copyText, hotkeyZone, isModalOpen, isTyping, setHotkeyZone, useHotkeys, useIsMobile } from '../../../bridge/ui.js';
import { Button, IconButton } from '../../kit/Button.jsx';
import { Popover } from '../../kit/Popover.jsx';
import { Switch } from '../../kit/Segmented.jsx';
import { Keycap, SectionTitle, Spinner } from '../../kit/Bits.jsx';
import { useConfirm } from '../../kit/Confirm.jsx';
import { toast } from '../../kit/Toast.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { Tape } from './Tape.jsx';
import { ActionPad } from './ActionPad.jsx';
import { EditMenu } from './EditMenu.jsx';
import styles from './Composer.module.css';

const reportFull = () => toast(t('composer.full', { n: MAX_ACTIONS }), { tone: 'warn', duration: 2200 });

/** Commands on the selection and the clipboard, shared by the keyboard, the toolbar and the edit menu. */
const commands = {
  selectAll: () => sequenceActions.selectAll(),
  deselect: () => sequenceActions.collapse(),
  /** `system` puts the copy on the system clipboard too (a clipboard event does that itself). */
  copy: (system = true) => {
    const copied = sequenceActions.copy();
    if (!copied) return null;
    if (system) copyText(copied.text);
    toast(t('composer.copied', { n: copied.count }), { tone: 'good', duration: 1800 });
    return copied;
  },
  cut: (system = true) => {
    const cut = sequenceActions.cut();
    if (!cut) return null;
    if (system) copyText(cut.text);
    toast(t('composer.cutDone', { n: cut.count }), { tone: 'good', duration: 1800 });
    return cut;
  },
  /** Paste saved inputs (from the system clipboard), or what was copied here. */
  paste: (saved) => {
    if (sequenceActions.paste(saved).refused === 'full') reportFull();
  },
  repeat: () => {
    if (sequenceActions.repeat().refused === 'full') reportFull();
  },
  remove: () => reportRemoval(sequenceActions.removeSelection()),
};

/** Deleting several inputs at once offers an undo. */
function reportRemoval(removed) {
  if (removed && removed.count > 1) toast(t('composer.removed', { n: removed.count }), { action: { label: t('composer.undo'), onClick: removed.undo } });
}

export function Composer({ onComputed }) {
  const catalog = useCatalogModel();
  const team = useTeam();
  const sequence = useSequence();
  const composer = useComposer();
  const run = useRun();
  const stale = useStale();
  const prefs = usePrefs();
  const canPaste = useCanPaste();
  const canUndo = useCanUndo();
  const canRedo = useCanRedo();
  const mobile = useIsMobile();
  const [shake, setShake] = useState(null);
  const [menu, setMenu] = useState(null);
  const [ask, confirmDialog] = useConfirm();
  const shakeTimer = useRef(0);

  const filled = filledPositions(team);
  const model = composer.model;
  const axis = useTimeAxis(model);
  const ready = composer.status === 'ready';
  const active = model?.cursor?.active ?? filled[0] ?? null;
  const empty = filled.length === 0;
  const full = isFull(sequence);
  const range = selection(sequence);
  const allSelected = Boolean(range) && range.end - range.start === sequence.items.length;

  const refuse = useCallback((key, reason) => {
    clearTimeout(shakeTimer.current);
    setShake(key);
    shakeTimer.current = setTimeout(() => setShake(null), 360);
    if (reason) toast(reason, { tone: 'warn', duration: 2200 });
  }, []);

  // Typing goes in at the caret, or over the selection; the pad shows what is possible there.
  const insert = useCallback(
    (action, position) => {
      if (empty) return;
      const key = action === 'switch' ? `switch-${position}` : action;
      const tooMany = () => refuse(key, t('composer.full', { n: MAX_ACTIONS }));
      if (!fits(sequence, 1)) return tooMany();
      if (action === 'switch') {
        if (!team.slots[position]) return;
        if (position === active && ready) return refuse(key);
      }
      // A switch can be refused too: once the battle is on, switching has a cooldown.
      const option = action === 'switch' ? model?.options?.switch?.[position] : model?.options?.[action];
      if (ready && option && !option.ok) return refuse(key, option.reason);
      if (!sequenceActions.insert(action, position)) tooMany();
    },
    [active, empty, model, ready, refuse, sequence, team.slots],
  );

  const runCompute = useCallback(() => {
    if (empty || !sequence.items.length) return;
    compute();
    // The result is what the keyboard turns to next (Space, Shift + arrows).
    setHotkeyZone('replay');
    onComputed?.();
  }, [empty, onComputed, sequence.items.length]);

  // Keys that both the editor and the replay use go to the one last worked in.
  const inEditor = () => hotkeyZone() === 'composer';
  useHotkeys(
    {
      j: () => insert('light'),
      k: () => insert('heavy'),
      e: () => insert('e'),
      q: () => insert('q'),
      r: () => insert('kibo'),
      f: () => insert('jointStrike'),
      1: () => insert('switch', 0),
      2: () => insert('switch', 1),
      3: () => insert('switch', 2),
      Backspace: () => reportRemoval(sequenceActions.removeBefore()),
      Delete: () => reportRemoval(sequenceActions.removeAfter()),
      ArrowLeft: () => (range ? sequenceActions.collapse(false) : sequenceActions.setCaret(sequence.caret - 1)),
      ArrowRight: () => (range ? sequenceActions.collapse(true) : sequenceActions.setCaret(sequence.caret + 1)),
      Home: () => sequenceActions.setCaret(0),
      End: () => sequenceActions.setCaret(sequence.items.length),
      'shift+ArrowLeft': () => (inEditor() ? sequenceActions.setCaret(sequence.caret - 1, { extend: true }) : false),
      'shift+ArrowRight': () => (inEditor() ? sequenceActions.setCaret(sequence.caret + 1, { extend: true }) : false),
      'shift+Home': () => sequenceActions.setCaret(0, { extend: true }),
      'shift+End': () => sequenceActions.setCaret(sequence.items.length, { extend: true }),
      'mod+a': () => (inEditor() && sequence.items.length ? commands.selectAll() : false),
      'mod+d': () => (inEditor() && range ? commands.repeat() : false),
      Escape: () => (range ? commands.deselect() : false),
      'mod+z': sequenceActions.undo,
      'mod+shift+z': sequenceActions.redo,
      'mod+y': sequenceActions.redo,
      'mod+Enter': runCompute,
    },
    !mobile,
    { zone: 'composer' },
  );

  // Ctrl + C / X / V arrive as clipboard events, which read and write the system clipboard
  // without asking for permission. Text selected on the page is left to the browser.
  const blocked = useRef(empty);
  blocked.current = empty;
  useEffect(() => {
    let expected = null;
    const textSelected = () => {
      const s = window.getSelection();
      return Boolean(s && !s.isCollapsed && String(s).trim());
    };
    const mine = (e) => !isTyping(e) && !isModalOpen();
    const onCopy = (e) => {
      if (expected === e.type) expected = null;
      const cut = e.type === 'cut';
      if (!mine(e) || textSelected() || (cut && !inEditor())) return;
      const done = cut ? commands.cut(false) : commands.copy(false);
      if (!done) return;
      e.preventDefault();
      e.clipboardData?.setData('text/plain', done.text);
    };
    const onPaste = (e) => {
      if (expected === 'paste') expected = null;
      if (!mine(e) || !inEditor() || blocked.current) return;
      e.preventDefault();
      // Inputs written as keys ("2 E Q") paste as they read; anything else pastes the last copy made here.
      commands.paste(fromKeys(e.clipboardData?.getData('text/plain') ?? '') ?? undefined);
    };
    // Some browsers send no clipboard event when nothing on the page is selected.
    const onKeyDown = (e) => {
      const type = (e.ctrlKey || e.metaKey) && !e.altKey && !e.shiftKey ? { c: 'copy', x: 'cut', v: 'paste' }[e.key.toLowerCase()] : null;
      if (!type || !mine(e)) return;
      expected = type;
      setTimeout(() => {
        if (expected !== type) return;
        expected = null;
        if (type === 'copy' && !textSelected()) commands.copy();
        else if (type === 'cut' && inEditor() && !textSelected()) commands.cut();
        else if (type === 'paste' && inEditor() && !blocked.current) commands.paste();
      });
    };
    document.addEventListener('copy', onCopy);
    document.addEventListener('cut', onCopy);
    document.addEventListener('paste', onPaste);
    document.addEventListener('keydown', onKeyDown);
    return () => {
      document.removeEventListener('copy', onCopy);
      document.removeEventListener('cut', onCopy);
      document.removeEventListener('paste', onPaste);
      document.removeEventListener('keydown', onKeyDown);
    };
  }, []);

  useEffect(() => () => clearTimeout(shakeTimer.current), []);

  // How long the selected inputs take, once all of them have been checked.
  const selectedTime = useMemo(() => {
    if (!range || !model) return null;
    const steps = new Map(model.steps.map((s) => [s.uid, s]));
    let from = Infinity;
    let to = -Infinity;
    for (let i = range.start; i < range.end; i++) {
      const step = steps.get(sequence.items[i]?.uid);
      if (step?.start == null || step.end == null) return null;
      from = Math.min(from, step.start);
      to = Math.max(to, step.end);
    }
    return axis.at(to) - axis.at(from);
  }, [range?.start, range?.end, model, axis, sequence.items]);

  const closeMenu = useCallback(() => setMenu(null), []);
  const keysOf = (combo) => (mobile ? null : combo);
  const menuItems = [
    { id: 'cut', icon: 'cut', label: t('composer.cut'), keys: keysOf('Ctrl+X'), disabled: !range, run: () => commands.cut() },
    { id: 'copy', icon: 'copy', label: t('composer.copy'), keys: keysOf('Ctrl+C'), disabled: !range, run: () => commands.copy() },
    { id: 'paste', icon: 'paste', label: t('composer.paste'), keys: keysOf('Ctrl+V'), disabled: !canPaste || empty, run: () => commands.paste() },
    { id: 'repeat', icon: 'repeat', label: t('composer.repeat'), keys: keysOf('Ctrl+D'), disabled: !range, run: commands.repeat },
    { id: 'remove', icon: 'trash', label: t('composer.removeSelected'), keys: keysOf('Del'), disabled: !range, danger: true, run: commands.remove },
    'rule',
    { id: 'selectAll', icon: 'selectAll', label: t('composer.selectAll'), keys: keysOf('Ctrl+A'), disabled: !sequence.items.length || allSelected, run: commands.selectAll },
  ];

  const failed = model?.failed;
  const running = run.status === 'running';
  // A result restored from the history or favorites matches the editor but was not computed now.
  const upToDate = Boolean(run.replay) && !stale && run.status === 'ready' && !run.origin;
  const computeLabel = running ? t('composer.computing') : upToDate ? t('composer.upToDate') : run.replay && (stale || run.origin) ? t('composer.recompute') : t('composer.compute');
  const shortcut = (combo) => (mobile ? '' : ` (${combo})`);

  return (
    <section className={styles.composer} aria-label={t('composer.title')} data-zone="composer">
      <SectionTitle
        className={range && mobile ? styles.pinned : ''}
        aside={
          <>
            {range ? (
              <SelectionBar count={range.end - range.start} time={selectedTime} all={allSelected} canPaste={canPaste && !empty} compact={mobile} shortcut={shortcut} />
            ) : (
              <>
                {model && sequence.items.length > 0 && (
                  <span className={styles.summary}>
                    <span className={styles.total}>{formatSeconds(axis.duration)}</span>
                    <span className={`${styles.count} ${full ? styles.countFull : ''}`} title={full ? t('composer.full', { n: MAX_ACTIONS }) : undefined}>
                      {t('composer.count', { n: sequence.items.length, max: MAX_ACTIONS })}
                    </span>
                  </span>
                )}
                {canPaste && !empty && <IconButton icon="paste" size="sm" label={`${t('composer.paste')}${shortcut('Ctrl+V')}`} onClick={() => commands.paste()} />}
              </>
            )}
            {!(range && mobile) && (
              <>
                <IconButton icon="undo" size="sm" label={`${t('composer.undo')}${shortcut('Ctrl+Z')}`} disabled={!canUndo} onClick={sequenceActions.undo} />
                <IconButton icon="redo" size="sm" label={`${t('composer.redo')}${shortcut('Ctrl+Shift+Z')}`} disabled={!canRedo} onClick={sequenceActions.redo} />
              </>
            )}
            {!range && <IconButton icon="trash" size="sm" label={t('composer.clear')} disabled={!sequence.items.length} onClick={() => ask(t('composer.clearConfirm'), sequenceActions.clear, { tone: 'danger' })} />}
            {!mobile && <ShortcutSheet />}
          </>
        }
      >
        {t('composer.title')}
      </SectionTitle>

      <Tape team={team} catalog={catalog} sequence={sequence} model={model} start={filled[0] ?? 0} emptyHint={empty ? t(mobile ? 'composer.emptyTeamMobile' : 'composer.emptyTeam') : t('composer.empty')} onMenu={setMenu} />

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
        {!empty && <ActionPad team={team} catalog={catalog} model={model} ready={ready} active={active} onInsert={insert} shake={shake} compact={mobile} full={!fits(sequence, 1)} />}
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
      {menu && <EditMenu at={menu} items={menuItems} onClose={closeMenu} />}
      {confirmDialog}
    </section>
  );
}

/** The header while inputs are selected: how many and how long, and what can be done with them. */
function SelectionBar({ count, time, all, canPaste, compact, shortcut }) {
  return (
    <motion.div className={styles.selection} role="toolbar" aria-label={t('composer.selected', { n: count })} initial={{ opacity: 0, scale: 0.97 }} animate={{ opacity: 1, scale: 1 }} transition={{ type: 'spring', stiffness: 560, damping: 36 }}>
      <span className={styles.selectionCount} aria-live="polite">
        {t(compact ? 'composer.selectedShort' : 'composer.selected', { n: count })}
        {time != null && !compact && <span className={styles.selectionTime}>{formatSeconds(time)}</span>}
      </span>
      <span className={styles.selectionTools}>
        {!all && <IconButton icon="selectAll" size="sm" label={`${t('composer.selectAll')}${shortcut('Ctrl+A')}`} onClick={commands.selectAll} />}
        <IconButton icon="cut" size="sm" label={`${t('composer.cut')}${shortcut('Ctrl+X')}`} onClick={() => commands.cut()} />
        <IconButton icon="copy" size="sm" label={`${t('composer.copy')}${shortcut('Ctrl+C')}`} onClick={() => commands.copy()} />
        <IconButton icon="paste" size="sm" label={`${t('composer.paste')}${shortcut('Ctrl+V')}`} disabled={!canPaste} onClick={() => commands.paste()} />
        {!compact && <IconButton icon="repeat" size="sm" label={`${t('composer.repeat')}${shortcut('Ctrl+D')}`} onClick={commands.repeat} />}
        <IconButton icon="trash" size="sm" label={`${t('composer.removeSelected')}${shortcut('Del')}`} onClick={commands.remove} />
      </span>
      <IconButton icon="close" size="sm" label={`${t('composer.deselect')}${shortcut('Esc')}`} onClick={commands.deselect} className={styles.deselect} />
    </motion.div>
  );
}

function ShortcutSheet() {
  const gesture = (name) => t(`composer.gestures.${name}`);
  const typing = [
    [[ACTION_KEYS.light], 'light'],
    [[ACTION_KEYS.heavy], 'heavy'],
    [[ACTION_KEYS.e], 'e'],
    [[ACTION_KEYS.q], 'q'],
    [[ACTION_KEYS.kibo], 'kibo'],
    [[ACTION_KEYS.jointStrike], 'jointStrike'],
    [['1', '2', '3'], 'switch'],
    [['←', '→'], 'move'],
    [['Backspace'], 'remove'],
    [['Delete'], 'removeNext'],
    [['Ctrl', 'Z'], 'undo'],
    [['Ctrl', 'Shift', 'Z'], 'redo'],
    [['Ctrl', 'Enter'], 'compute'],
  ];
  const editing = [
    [['Ctrl', 'A'], 'selectAll'],
    [['Shift', '←', '→'], 'extend'],
    [['Ctrl', 'C'], 'copy'],
    [['Ctrl', 'X'], 'cut'],
    [['Ctrl', 'V'], 'paste'],
    [['Ctrl', 'D'], 'repeat'],
    [['Backspace'], 'removeSelected'],
    [['Esc'], 'deselect'],
  ];
  const pointer = [
    [[gesture('drag')], 'drag'],
    [['Shift', gesture('click')], 'extend'],
    [[gesture('doubleClick')], 'pickOne'],
    [[gesture('tripleClick')], 'pickTurn'],
    [[gesture('drag')], 'dragMove'],
    [['Ctrl', gesture('drag')], 'dragCopy'],
    [[gesture('rightClick')], 'menu'],
  ];
  const rows = (list, group) =>
    list.map(([keys, name]) => (
      <div key={`${group}-${name}-${keys.join('')}`} className={styles.shortcut}>
        <span>{t(`composer.keys.${name}`)}</span>
        <span className={styles.keys}>
          {keys.map((k) => (
            <Keycap key={k}>{k}</Keycap>
          ))}
        </span>
      </div>
    ));
  return (
    <Popover width={560} trigger={({ toggle, ref, open }) => <IconButton ref={ref} icon="keyboard" size="sm" label={t('composer.shortcuts')} onClick={toggle} active={open} />}>
      <div className={styles.shortcuts}>
        <div className={styles.shortcutColumn}>
          <div className={styles.shortcutTitle}>{t('composer.typing')}</div>
          {rows(typing, 'typing')}
          <div className={styles.shortcut}>
            <span>{t('composer.hold')}</span>
            <span className={styles.keys}>
              <Icon name="light" size={14} />
            </span>
          </div>
        </div>
        <div className={styles.shortcutColumn}>
          <div className={styles.shortcutTitle}>{t('composer.editing')}</div>
          {rows(editing, 'editing')}
          <span className={styles.shortcutRule} />
          {rows(pointer, 'pointer')}
        </div>
      </div>
    </Popover>
  );
}
