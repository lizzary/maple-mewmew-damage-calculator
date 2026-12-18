// Team history and favorites in a panel beside the page. Picking an entry brings
// back its team, rotation and result exactly as they were computed.
import { useEffect, useMemo, useRef, useState } from 'react';
import { AnimatePresence, motion } from 'motion/react';
import { t } from '../../i18n/index.js';
import { dayAndTime, dayLabel, number, seconds, startOfDay, timeOfDay } from '../../data/format.js';
import { useCatalogModel, useRun, useTimeAxisKind } from '../../bridge/session.js';
import { useLibrary, useLibraryPanel, hideLibrary, setLibraryTab, libraryActions, summaryDuration, NAME_LIMIT } from '../../bridge/library.js';
import { playback } from '../../bridge/playback.js';
import { navigate, useRoute } from '../../bridge/router.js';
import { revealReplay, useIsMobile } from '../../bridge/ui.js';
import { Dialog } from '../kit/Dialog.jsx';
import { Tabs } from '../kit/Tabs.jsx';
import { Button, IconButton } from '../kit/Button.jsx';
import { Portrait } from '../kit/Portrait.jsx';
import { SearchField, Spinner } from '../kit/Bits.jsx';
import { useConfirm } from '../kit/Confirm.jsx';
import { toast } from '../kit/Toast.jsx';
import { Icon } from '../icons/Icon.jsx';
import { PixelMaple } from '../mascot/PixelMaple.jsx';
import styles from './LibraryPanel.module.css';

/** A list longer than this gets a search field. */
const SEARCH_FROM = 6;

const memberName = (member, catalog) => catalog?.character[member.id]?.name ?? member.name;
const teamName = (entry, catalog) => entry.summary.members.map((m) => memberName(m, catalog)).join(' · ');

function matches(entry, query, catalog) {
  return (entry.name ?? '').includes(query) || entry.summary.members.some((m) => memberName(m, catalog).includes(query));
}

/** Entries by the day they were saved, newest first. */
function byDay(entries) {
  const groups = [];
  for (const entry of entries) {
    const day = startOfDay(entry.savedAt);
    if (groups.at(-1)?.day !== day) groups.push({ day, entries: [] });
    groups.at(-1).entries.push(entry);
  }
  return groups;
}

export function LibraryPanel() {
  const { open, tab } = useLibraryPanel();
  const lib = useLibrary();
  const catalog = useCatalogModel();
  const run = useRun();
  const { page } = useRoute();
  const mobile = useIsMobile();
  const [query, setQuery] = useState('');
  const [busy, setBusy] = useState(null);
  const [ask, confirmDialog] = useConfirm();
  const failures = useRef(lib.failures);

  useEffect(() => {
    if (lib.failures > failures.current) toast(t('library.saveFailed'), { tone: 'warn', duration: 4200 });
    failures.current = lib.failures;
  }, [lib.failures]);

  // Each list, and each opening, starts unfiltered.
  useEffect(() => setQuery(''), [tab, open]);

  const kind = tab === 'favorites' ? 'favorites' : 'history';
  const entries = lib[kind];
  const favorites = useMemo(() => new Set(lib.favorites.map((f) => f.hash)), [lib.favorites]);
  const q = query.trim();
  const shown = useMemo(() => (q ? entries.filter((entry) => matches(entry, q, catalog)) : entries), [entries, q, catalog]);
  const current = run.snapshot?.hash ?? null;

  const restore = async (entry) => {
    if (busy) return;
    setBusy(entry.id);
    playback.arm();
    const { undo, failure } = await libraryActions.restore(kind, entry.id).catch(() => ({ failure: 'gone' }));
    setBusy(null);
    if (failure) {
      playback.disarm();
      // A team that no longer loads is reported by the app, as at start-up.
      if (failure === 'gone') toast(t('library.restoreFailed'), { tone: 'bad' });
      if (failure === 'migration') ask(t('library.migrationFailed'));
      return;
    }
    hideLibrary();
    if (page !== 'calculator') navigate('/');
    revealReplay();
    toast(t('library.restored'), { tone: 'good', action: { label: t('library.undo'), onClick: undo } });
  };

  const remove = async (entry) => {
    const undo = await libraryActions.remove(kind, entry.id);
    if (undo) toast(t(kind === 'favorites' ? 'library.unfavorited' : 'library.removed'), { action: { label: t('library.undo'), onClick: undo } });
  };

  const toggleFavorite = async (entry) => {
    const was = favorites.has(entry.hash);
    const undo = await libraryActions.toggleFavorite(entry.id);
    if (undo?.failure === 'migration') return ask(t('library.migrationFailed'));
    if (was && undo) toast(t('library.unfavorited'), { action: { label: t('library.undo'), onClick: undo } });
    else if (!was) toast(t('library.favorited'), { tone: 'good', action: { label: t('library.view'), onClick: () => setLibraryTab('favorites') } });
  };

  const clear = () =>
    ask(
      t('library.clearConfirm', { n: lib.history.length }),
      async () => {
        await libraryActions.clearHistory();
        toast(t('library.cleared'));
      },
      { tone: 'danger', confirmLabel: t('library.clear') },
    );

  const card = (entry) => (
    <EntryCard
      key={entry.id}
      entry={entry}
      kind={kind}
      catalog={catalog}
      compact={mobile}
      current={entry.hash === current}
      favorite={kind === 'history' && favorites.has(entry.hash)}
      busy={busy === entry.id}
      onRestore={() => restore(entry)}
      onRemove={() => remove(entry)}
      onToggleFavorite={() => toggleFavorite(entry)}
      onRename={(name) => libraryActions.rename(entry.id, name)}
    />
  );

  const title = (
    <Tabs
      value={kind}
      onChange={setLibraryTab}
      className={styles.tabs}
      tabs={[
        { value: 'history', label: t('library.history'), icon: <Icon name="history" size={16} />, badge: lib.history.length || null },
        { value: 'favorites', label: t('library.favorites'), icon: <Icon name="bookmark" size={16} />, badge: lib.favorites.length || null },
      ]}
    />
  );

  const footer =
    kind === 'history' && lib.history.length > 0 ? (
      <Button variant="ghost" size="sm" icon="trash" onClick={clear} className={styles.clear}>
        {t('library.clear')}
      </Button>
    ) : null;

  return (
    <Dialog open={open} onClose={hideLibrary} placement="side" width={520} title={title} label={t('library.title')} footer={footer} className={styles.panel}>
      <div className={styles.body} key={kind}>
        {lib.status === 'ready' && !lib.persistent && (
          <p className={styles.notice}>
            <Icon name="info" size={15} />
            {t('library.notPersistent')}
          </p>
        )}
        {entries.length > SEARCH_FROM && <SearchField value={query} onChange={setQuery} placeholder={t('library.search')} />}
        {lib.status === 'loading' ? (
          <div className={styles.loading}>
            <Spinner size={22} />
          </div>
        ) : entries.length === 0 ? (
          <Empty kind={kind} />
        ) : shown.length === 0 ? (
          <p className={styles.none}>{t('library.noMatch')}</p>
        ) : kind === 'history' ? (
          byDay(shown).map((group) => (
            <section key={group.day} className={styles.group}>
              <h3 className={styles.day}>{dayLabel(group.day)}</h3>
              <AnimatePresence initial={false}>{group.entries.map(card)}</AnimatePresence>
            </section>
          ))
        ) : (
          <div className={styles.group}>
            <AnimatePresence initial={false}>{shown.map(card)}</AnimatePresence>
          </div>
        )}
      </div>
      {confirmDialog}
    </Dialog>
  );
}

function Empty({ kind }) {
  return (
    <div className={styles.empty}>
      <PixelMaple size={72} interactive={false} />
      <p className={styles.emptyTitle}>{t(`library.${kind}Empty`)}</p>
      <p className={styles.emptyHint}>{t(`library.${kind}EmptyHint`)}</p>
    </div>
  );
}

function EntryCard({ entry, kind, catalog, compact, current, favorite, busy, onRestore, onRemove, onToggleFavorite, onRename }) {
  const [editing, setEditing] = useState(false);
  const { summary } = entry;
  const axis = useTimeAxisKind();
  const title = kind === 'favorites' ? entry.name : teamName(entry, catalog);
  const meta = [kind === 'favorites' ? dayAndTime(entry.savedAt) : timeOfDay(entry.savedAt), t('library.actions', { n: summary.actions }), seconds(summaryDuration(summary, axis))];
  const team = (
    <span className={styles.team}>
      {summary.members.map((m) => {
        const character = catalog?.character[m.id];
        return <Portrait key={m.position} src={character?.portrait} name={memberName(m, catalog)} element={character?.element} size={compact ? 26 : 30} shape="round" ring="var(--paper-0)" />;
      })}
    </span>
  );

  return (
    <motion.article
      layout="position"
      initial={{ opacity: 0, y: 6 }}
      animate={{ opacity: 1, y: 0 }}
      exit={{ opacity: 0, x: 28, transition: { duration: 0.16 } }}
      transition={{ type: 'spring', stiffness: 520, damping: 40 }}
      className={`${styles.card} ${current ? styles.current : ''} ${editing ? styles.editing : ''}`}
    >
      {editing ? (
        <RenameForm team={team} name={entry.name} onDone={() => setEditing(false)} onRename={onRename} />
      ) : (
        <button type="button" className={styles.main} onClick={onRestore} disabled={busy} aria-busy={busy || undefined}>
          {team}
          <span className={styles.text}>
            <span className={styles.titleRow}>
              {favorite && <Icon name="bookmarkFilled" size={13} className={styles.mark} />}
              <span className={styles.title}>{title}</span>
              {current && <span className={styles.tag}>{t('library.current')}</span>}
            </span>
            <span className={styles.meta}>{meta.join(' · ')}</span>
          </span>
          <span className={styles.figures}>
            <span className={styles.total}>{number(summary.total)}</span>
            <span className={styles.dps}>{t('library.dps', { v: number(summary.dps) })}</span>
          </span>
          <span className={styles.share} aria-hidden="true">
            {summary.members.map((m) => (
              <span key={m.position} style={{ flexGrow: Math.max(0.001, m.damage / (summary.total || 1)), background: `var(--slot-${m.position + 1})` }} />
            ))}
          </span>
        </button>
      )}
      {!editing && (
        <div className={styles.actions}>
          {kind === 'history' ? (
            <IconButton size="sm" icon={favorite ? 'bookmarkFilled' : 'bookmark'} label={favorite ? t('library.unfavorite') : t('library.favorite')} onClick={onToggleFavorite} className={favorite ? styles.on : ''} />
          ) : (
            <IconButton size="sm" icon="pencil" label={t('library.rename')} onClick={() => setEditing(true)} />
          )}
          <IconButton size="sm" icon="trash" label={t(kind === 'favorites' ? 'library.unfavorite' : 'library.remove')} onClick={onRemove} />
        </div>
      )}
      {busy && (
        <span className={styles.busy}>
          <Spinner size={18} />
        </span>
      )}
    </motion.article>
  );
}

/** The favorite's name as a field: Enter or leaving it saves, Esc keeps the old name. */
function RenameForm({ team, name, onRename, onDone }) {
  const input = useRef(null);
  const settled = useRef(false);
  useEffect(() => {
    input.current?.focus();
    input.current?.select();
  }, []);
  const finish = (save) => {
    if (settled.current) return;
    settled.current = true;
    if (save) onRename(input.current?.value ?? '');
    onDone();
  };
  return (
    <form
      className={styles.rename}
      onSubmit={(e) => {
        e.preventDefault();
        finish(true);
      }}
    >
      {team}
      <input
        ref={input}
        defaultValue={name}
        maxLength={NAME_LIMIT}
        aria-label={t('library.rename')}
        enterKeyHint="done"
        onBlur={() => finish(true)}
        onKeyDown={(e) => {
          if (e.key !== 'Escape') return;
          e.stopPropagation();
          finish(false);
        }}
      />
    </form>
  );
}
