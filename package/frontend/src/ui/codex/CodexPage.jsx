import { useMemo, useState } from 'react';
import { t } from '../../i18n/index.js';
import { useCatalogModel } from '../../bridge/session.js';
import { useRoute, navigate } from '../../bridge/router.js';
import { useIsMobile } from '../../bridge/ui.js';
import { Tabs } from '../kit/Tabs.jsx';
import { Dialog } from '../kit/Dialog.jsx';
import { Icon } from '../icons/Icon.jsx';
import { PixelMaple } from '../mascot/PixelMaple.jsx';
import { CodexList } from './CodexList.jsx';
import { CharacterDetail } from './CharacterDetail.jsx';
import { SpiritDetail } from './SpiritDetail.jsx';
import { KiboDetail } from './KiboDetail.jsx';
import { ItemDetail } from './ItemDetail.jsx';
import { MechanicsDetail } from './MechanicsDetail.jsx';
import styles from './CodexPage.module.css';

const TABS = ['characters', 'spirits', 'kibo', 'items', 'mechanics'];
const ICON = { characters: 'user', spirits: 'spirit', kibo: 'paw', items: 'ring', mechanics: 'dummy' };

export default function CodexPage() {
  const catalog = useCatalogModel();
  const { rest } = useRoute();
  const mobile = useIsMobile();
  const tab = TABS.includes(rest[0]) ? rest[0] : 'characters';
  const id = rest[1] ? decodeURIComponent(rest[1]) : null;
  const [sheetOpen, setSheetOpen] = useState(Boolean(id));

  const entries = useMemo(() => entriesFor(tab, catalog), [tab, catalog]);
  const selected = id ?? (mobile ? null : entries[0]?.id ?? null);

  const select = (next) => {
    const path = `/codex/${tab}/${encodeURIComponent(next)}`;
    window.history.replaceState(null, '', path);
    window.dispatchEvent(new PopStateEvent('popstate'));
    if (mobile) setSheetOpen(true);
  };

  const detail = selected ? <Detail tab={tab} id={selected} catalog={catalog} /> : null;

  return (
    <main className={styles.page}>
      <header className={styles.head}>
        <div className={styles.titleBlock}>
          <h1 className={styles.title}>{t('codex.title')}</h1>
          <p className={styles.subtitle}>{t('codex.subtitle')}</p>
        </div>
        <Tabs
          tabs={TABS.map((value) => ({ value, label: t(`codex.tabs.${value}`), icon: <Icon name={ICON[value]} size={16} /> }))}
          value={tab}
          onChange={(value) => navigate(`/codex/${value}`)}
          className={styles.tabs}
        />
      </header>
      {tab === 'mechanics' ? (
        <section className={styles.full}>
          <MechanicsDetail catalog={catalog} />
        </section>
      ) : (
        <div className={styles.layout}>
          <CodexList tab={tab} entries={entries} catalog={catalog} selected={selected} onSelect={select} />
          {!mobile && (
            <section className={styles.detail} key={`${tab}-${selected}`}>
              {detail ?? (
                <div className={styles.placeholder}>
                  <PixelMaple size={96} />
                  <p>{t('codex.selectHint')}</p>
                </div>
              )}
            </section>
          )}
        </div>
      )}
      {mobile && (
        <Dialog open={sheetOpen && Boolean(detail)} onClose={() => setSheetOpen(false)} title={null}>
          <div className={styles.sheetDetail}>{detail}</div>
        </Dialog>
      )}
    </main>
  );
}

function entriesFor(tab, catalog) {
  switch (tab) {
    case 'characters':
      return catalog.characters;
    case 'spirits':
      return catalog.spirits;
    case 'kibo':
      return catalog.kibo;
    case 'items':
      return catalog.items;
    default:
      return [];
  }
}

function Detail({ tab, id, catalog }) {
  switch (tab) {
    case 'characters':
      return catalog.character[id] ? <CharacterDetail character={catalog.character[id]} /> : null;
    case 'spirits':
      return catalog.spirit[id] ? <SpiritDetail spirit={catalog.spirit[id]} /> : null;
    case 'kibo':
      return catalog.kiboById[id] ? <KiboDetail kibo={catalog.kiboById[id]} catalog={catalog} /> : null;
    case 'items':
      return catalog.item[id] ? <ItemDetail item={catalog.item[id]} catalog={catalog} /> : null;
    default:
      return null;
  }
}
