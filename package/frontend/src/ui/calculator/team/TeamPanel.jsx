import { lazy, Suspense, useId, useRef, useState } from 'react';
import { Reorder } from 'motion/react';
import { t } from '../../../i18n/index.js';
import { filledPositions } from '../../../data/team.js';
import { useCatalogModel, useComposer, useTeam, teamActions, exportTeamFile } from '../../../bridge/session.js';
import { Popover, MenuItem, MenuRule } from '../../kit/Popover.jsx';
import { IconButton } from '../../kit/Button.jsx';
import { SectionTitle } from '../../kit/Bits.jsx';
import { useConfirm } from '../../kit/Confirm.jsx';
import { toast } from '../../kit/Toast.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { useTeamFilePicker } from '../../transfer/TeamTransfer.jsx';
import { SlotCard } from './SlotCard.jsx';
import { TargetCard } from './TargetCard.jsx';
import styles from './TeamPanel.module.css';

// The loadout editor and its tabs come in a chunk of their own, fetched as soon as the
// panel shows (it is mounted closed), well before anyone opens it.
const LoadoutEditor = lazy(() => import('./LoadoutEditor.jsx').then((module) => ({ default: module.LoadoutEditor })));

/** A stable identity per position: the member's ID, or a placeholder for an empty one. */
function slotKeys(slots) {
  let empty = 0;
  return slots.map((member) => member?.id ?? `empty-${empty++}`);
}

const buzz = () => navigator.vibrate?.(8);

export function TeamPanel({ layout = 'rail' }) {
  const catalog = useCatalogModel();
  const team = useTeam();
  const composer = useComposer();
  const [editor, setEditor] = useState(null);
  const [ask, confirmDialog] = useConfirm();
  const [pickFile, filePicker] = useTeamFilePicker();
  const hintId = useId();
  const filled = filledPositions(team);
  const active = composer.model?.cursor?.active ?? filled[0] ?? null;
  const memberError = composer.error?.kind === 'member' ? composer.error : null;

  // While a card is dragged the order lives here and the team is saved on release,
  // so the rotation is not re-checked at every step. Keyboard moves save at once.
  const keys = slotKeys(team.slots);
  const positionOf = Object.fromEntries(keys.map((key, position) => [key, position]));
  const [pending, setPending] = useState(null);
  const [lifted, setLifted] = useState(null);
  const drag = useRef({ key: null, order: null });
  const order = pending ?? keys;

  const save = (next) => teamActions.reorder(next.map((key) => positionOf[key]));
  const onReorder = (next) => {
    buzz();
    if (drag.current.key == null) {
      save(next);
      return;
    }
    drag.current.order = next;
    setPending(next);
  };
  const onDragStart = (key) => {
    drag.current = { key, order: null };
    setLifted(key);
    buzz();
  };
  const onDragEnd = () => {
    if (drag.current.order) save(drag.current.order);
    drag.current = { key: null, order: null };
    setPending(null);
    setLifted(null);
  };

  return (
    <section className={`${styles.panel} ${styles[layout]}`} aria-label={t('team.title')}>
      <SectionTitle
        aside={
          <Popover width={236} trigger={({ toggle, ref, open }) => <IconButton ref={ref} icon="more" size="sm" label={t('nav.more')} onClick={toggle} active={open} />}>
            {(close) => (
              <>
                <MenuItem
                  icon={<Icon name="fileImport" size={17} />}
                  title={t('team.import')}
                  hint={t('team.importHint')}
                  onClick={() => {
                    close();
                    pickFile();
                  }}
                />
                <MenuItem
                  icon={<Icon name="fileExport" size={17} />}
                  title={t('team.export')}
                  disabled={filled.length === 0}
                  onClick={() => {
                    close();
                    if (exportTeamFile()) toast(t('team.exported'), { tone: 'good' });
                  }}
                />
                <MenuRule />
                <MenuItem
                  icon={<Icon name="sparkle" size={17} />}
                  title={t('team.sample')}
                  onClick={() => {
                    close();
                    ask(t('team.sampleConfirm'), teamActions.loadSample);
                  }}
                />
                <MenuItem
                  icon={<Icon name="trash" size={17} />}
                  title={t('team.reset')}
                  onClick={() => {
                    close();
                    ask(t('team.resetConfirm'), teamActions.clear, { tone: 'danger' });
                  }}
                />
              </>
            )}
          </Popover>
        }
      >
        {t('team.title')}
      </SectionTitle>
      <span id={hintId} className="visually-hidden">
        {t('team.reorderHint')}
      </span>
      <Reorder.Group as="div" axis={layout === 'strip' ? 'x' : 'y'} values={order} onReorder={onReorder} className={styles.slots}>
        {order.map((key, slot) => {
          const position = positionOf[key];
          return (
            <SlotCard
              key={key}
              value={key}
              slot={slot}
              member={team.slots[position]}
              catalog={catalog}
              active={active === position && filled.length > 1}
              error={memberError?.position === position ? memberError.message : null}
              lifted={lifted === key}
              hintId={hintId}
              onOpen={(tab) => setEditor({ position, tab })}
              onDragStart={() => onDragStart(key)}
              onDragEnd={onDragEnd}
            />
          );
        })}
      </Reorder.Group>
      <TargetCard target={team.target} catalog={catalog} wide={layout === 'strip'} />
      <Suspense fallback={null}>
        <LoadoutEditor state={editor} onTab={(tab) => setEditor((e) => e && { ...e, tab })} onClose={() => setEditor(null)} />
      </Suspense>
      {confirmDialog}
      {filePicker}
    </section>
  );
}
