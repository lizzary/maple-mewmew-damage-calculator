import { useRef } from 'react';
import { t } from '../../../i18n/index.js';
import { useCatalogModel, useTeam, teamActions } from '../../../bridge/session.js';
import { useIsMobile } from '../../../bridge/ui.js';
import { roleLabel } from '../../../data/labels.js';
import { isUnconfigured } from '../../../data/team.js';
import { Dialog } from '../../kit/Dialog.jsx';
import { Tabs } from '../../kit/Tabs.jsx';
import { Button, IconButton } from '../../kit/Button.jsx';
import { Popover, MenuItem } from '../../kit/Popover.jsx';
import { useConfirm } from '../../kit/Confirm.jsx';
import { Portrait } from '../../kit/Portrait.jsx';
import { Icon } from '../../icons/Icon.jsx';
import { ElementIcon, RoleIcon } from '../../icons/ElementIcon.jsx';
import { CharacterTab } from './CharacterTab.jsx';
import { SpiritTab } from './SpiritTab.jsx';
import { KiboTab } from './KiboTab.jsx';
import { ItemsTab } from './ItemsTab.jsx';
import styles from './LoadoutEditor.module.css';

export function LoadoutEditor({ state, onTab, onClose }) {
  const catalog = useCatalogModel();
  const team = useTeam();
  // Keep the last position while the panel animates out.
  const last = useRef(state);
  if (state) last.current = state;
  const view = state ?? last.current ?? { position: 0, tab: 'character' };
  const position = view.position;
  const member = team.slots[position];
  const character = member && catalog.character[member.id];
  const tab = member ? view.tab : 'character';
  const slot = position + 1;

  const title = (
    <div className={styles.title} style={{ '--slot': `var(--slot-${slot})` }}>
      {character ? (
        <Portrait src={character.portrait} name={character.name} element={character.element} size={46} />
      ) : (
        <span className={styles.emptyPortrait}>
          <Icon name="user" size={22} />
        </span>
      )}
      <div className={styles.titleText}>
        <span className={styles.slotTag}>{t('team.slot', { n: slot })}</span>
        <span className={styles.name}>{character ? character.name : t('editor.chooseCharacter')}</span>
        {character && (
          <span className={styles.meta}>
            {character.elements.map((el) => (
              <ElementIcon key={el} element={el} size={14} />
            ))}
            <RoleIcon role={character.role} size={14} />
            {roleLabel(character.role)}
          </span>
        )}
      </div>
    </div>
  );

  const tabs = [
    { value: 'character', label: t('editor.character'), icon: <Icon name="user" size={16} /> },
    { value: 'spirit', label: t('editor.spirit'), icon: <Icon name="spirit" size={16} /> },
    { value: 'kibo', label: t('editor.kibo'), icon: <Icon name="paw" size={16} /> },
    { value: 'items', label: t('editor.items'), icon: <Icon name="ring" size={16} /> },
  ];

  return (
    <Dialog open={Boolean(state)} onClose={onClose} placement="left" width={640} title={title} className={styles.dialog}>
      <div className={styles.tabsRow}>
        <Tabs tabs={member ? tabs : tabs.slice(0, 1)} value={tab} onChange={onTab} />
        {member && character && <MemberActions position={position} member={member} character={character} onRemoved={onClose} />}
      </div>
      <div className={styles.content} key={`${position}-${tab}`}>
        {tab === 'character' && <CharacterTab position={position} member={member} catalog={catalog} team={team} />}
        {tab === 'spirit' && member && <SpiritTab position={position} member={member} catalog={catalog} />}
        {tab === 'kibo' && member && <KiboTab position={position} member={member} catalog={catalog} />}
        {tab === 'items' && member && <ItemsTab position={position} member={member} catalog={catalog} />}
      </div>
    </Dialog>
  );
}

/**
 * Clearing a member's configuration and taking them out of the team. Phones keep the tabs
 * room to breathe and fold both into a menu.
 */
function MemberActions({ position, member, character, onRemoved }) {
  const mobile = useIsMobile();
  const [ask, confirmDialog] = useConfirm();
  const blank = isUnconfigured(member, character);
  const clear = () => ask(t('team.clearConfigConfirm', { name: character.name }), () => teamActions.clearConfig(position), { tone: 'danger', confirmLabel: t('team.clearConfig') });
  const remove = () => {
    teamActions.remove(position);
    onRemoved();
  };
  return (
    <>
      {mobile ? (
        <Popover width={200} trigger={({ toggle, ref, open }) => <IconButton ref={ref} icon="more" size="sm" label={t('nav.more')} onClick={toggle} active={open} className={styles.more} />}>
          {(close) => (
            <>
              <MenuItem
                icon={<Icon name="eraser" size={17} />}
                title={t('team.clearConfig')}
                disabled={blank}
                onClick={() => {
                  close();
                  clear();
                }}
              />
              <MenuItem
                icon={<Icon name="trash" size={17} />}
                title={t('team.remove')}
                onClick={() => {
                  close();
                  remove();
                }}
              />
            </>
          )}
        </Popover>
      ) : (
        <div className={styles.actions}>
          <Button variant="ghost" size="sm" icon="eraser" className={styles.action} disabled={blank} onClick={clear}>
            {t('team.clearConfig')}
          </Button>
          <Button variant="ghost" size="sm" icon="trash" className={styles.action} onClick={remove}>
            {t('team.remove')}
          </Button>
        </div>
      )}
      {confirmDialog}
    </>
  );
}
