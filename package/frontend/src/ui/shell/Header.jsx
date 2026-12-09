import { useEffect, useState } from 'react';
import { motion } from 'motion/react';
import { t, LANGUAGES, setLanguage } from '../../i18n/index.js';
import { useLanguage, useIsMobile } from '../../bridge/ui.js';
import { useRoute, navigate } from '../../bridge/router.js';
import { useRun } from '../../bridge/session.js';
import { markNotified, updatesSupported, useUpdates } from '../../bridge/updates.js';
import { showLibrary, useLibrary } from '../../bridge/library.js';
import { site } from '../../config/site.js';
import { PixelMaple } from '../mascot/PixelMaple.jsx';
import { Icon } from '../icons/Icon.jsx';
import { IconButton } from '../kit/Button.jsx';
import { Popover, MenuItem } from '../kit/Popover.jsx';
import { Dialog } from '../kit/Dialog.jsx';
import { toast } from '../kit/Toast.jsx';
import { NoticeDialog } from './NoticeDialog.jsx';
import { UpdateDialog } from './UpdateDialog.jsx';
import styles from './Header.module.css';

export function useMascotMood() {
  const run = useRun();
  const [mood, setMood] = useState('idle');
  useEffect(() => {
    if (run.status === 'running') {
      setMood('working');
      return undefined;
    }
    if (run.status === 'ready' && run.id > 0) {
      setMood('done');
      const timer = setTimeout(() => setMood('idle'), 2600);
      return () => clearTimeout(timer);
    }
    if (run.status === 'error') {
      setMood('error');
      const timer = setTimeout(() => setMood('idle'), 4000);
      return () => clearTimeout(timer);
    }
    setMood('idle');
    return undefined;
  }, [run.status, run.id]);
  return mood;
}

const NAV = [
  { page: 'calculator', path: '/', icon: 'calculator' },
  { page: 'codex', path: '/codex', icon: 'codex' },
];

export function Header() {
  const { page } = useRoute();
  const mobile = useIsMobile();
  const mood = useMascotMood();
  const [notice, setNotice] = useState(false);
  const [menu, setMenu] = useState(false);
  const [updating, setUpdating] = useState(false);
  const [scrolled, setScrolled] = useState(false);
  const update = useUpdates();
  const updateShown = updatesSupported && update.allowed;
  const updateReady = updateShown && update.status === 'available';

  // Announce each new release once; the button keeps a dot until it is installed.
  useEffect(() => {
    if (!updateReady || !update.latest || update.notified === update.latest) return;
    toast(t('update.found', { v: update.latest }), { tone: 'good', duration: 4200 });
    markNotified(update.latest);
  }, [updateReady, update.latest, update.notified]);

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 4);
    onScroll();
    window.addEventListener('scroll', onScroll, { passive: true });
    return () => window.removeEventListener('scroll', onScroll);
  }, []);

  return (
    <header className={`${styles.header} ${scrolled ? styles.scrolled : ''}`}>
      <a
        className={styles.brand}
        href="/"
        onClick={(e) => {
          e.preventDefault();
          navigate('/');
        }}
      >
        <PixelMaple size={mobile ? 44 : 52} mood={mood} />
        <span className={styles.wordmark}>
          <span className={styles.name}>{t('app.name')}</span>
          <span className={styles.tagline}>{t('app.tagline')}</span>
        </span>
      </a>

      {!mobile && (
        <nav className={styles.nav} aria-label="primary">
          {NAV.map((item) => {
            const active = page === item.page;
            return (
              <a
                key={item.page}
                href={item.path}
                className={`${styles.navLink} ${active ? styles.navActive : ''}`}
                aria-current={active ? 'page' : undefined}
                onClick={(e) => {
                  e.preventDefault();
                  navigate(item.path);
                }}
              >
                <Icon name={item.icon} size={17} />
                {t(`nav.${item.page}`)}
                {active && <motion.span layoutId="nav-indicator" className={styles.navIndicator} transition={{ type: 'spring', stiffness: 520, damping: 40 }} />}
              </a>
            );
          })}
        </nav>
      )}

      <div className={styles.tools}>
        {mobile ? (
          <>
            <IconButton
              icon={page === 'codex' ? 'calculator' : 'codex'}
              label={t(page === 'codex' ? 'nav.calculator' : 'nav.codex')}
              onClick={() => navigate(page === 'codex' ? '/' : '/codex')}
            />
            <span className={styles.dotted}>
              <IconButton icon="more" label={t('nav.more')} onClick={() => setMenu(true)} />
              {updateReady && <span className={styles.dot} />}
            </span>
          </>
        ) : (
          <>
            <IconButton icon="history" label={t('library.history')} onClick={() => showLibrary('history')} />
            <IconButton icon="bookmark" label={t('library.favorites')} onClick={() => showLibrary('favorites')} />
            <span className={styles.divider} aria-hidden="true" />
            {updateShown && <UpdateButton state={update} onOpen={() => setUpdating(true)} />}
            <IconButton icon="book" label={t('header.notice')} onClick={() => setNotice(true)} />
            <FeedbackMenu />
            <LanguageMenu />
            <StarButton />
          </>
        )}
      </div>

      <NoticeDialog open={notice} onClose={() => setNotice(false)} />
      {updatesSupported && <UpdateDialog open={updating} onClose={() => setUpdating(false)} />}
      {mobile && <MobileMenu open={menu} onClose={() => setMenu(false)} onNotice={() => setNotice(true)} update={updateShown ? update : null} onUpdate={() => setUpdating(true)} />}
    </header>
  );
}

const WORKING = new Set(['installing', 'restarting', 'updated']);

function UpdateButton({ state, onOpen }) {
  const ready = state.status === 'available';
  const working = WORKING.has(state.status);
  const label = ready ? `${t('header.updateAvailable')} ${state.latest}` : t('header.update');
  return (
    <span className={styles.dotted}>
      <IconButton icon="download" label={label} onClick={onOpen} className={ready ? styles.updateReady : ''} />
      {(ready || working) && <span className={`${styles.dot} ${working ? styles.dotWorking : ''}`} />}
    </span>
  );
}

function updateHint(state) {
  if (state.status === 'available') return t('update.available', { v: state.latest });
  if (WORKING.has(state.status)) return t(state.status === 'installing' ? 'update.installing' : state.status === 'restarting' ? 'update.restarting' : 'update.updated', { v: state.latest ?? state.current });
  return state.current ? t('update.current', { v: state.current }) : undefined;
}

function StarButton() {
  return (
    <a className={styles.star} href={site.repository} target="_blank" rel="noreferrer noopener" title={t('header.starHint')}>
      <Icon name="github" size={17} />
      <span className={styles.starDivider} />
      <span className={styles.starIcon}>
        <Icon name="star" size={15} />
      </span>
      {t('header.star')}
    </a>
  );
}

function FeedbackMenu() {
  return (
    <Popover width={272} trigger={({ toggle, ref, open }) => <IconButton ref={ref} icon="feedback" label={t('header.feedback')} onClick={toggle} active={open} />}>
      {(close) => <FeedbackItems onDone={close} />}
    </Popover>
  );
}

function FeedbackItems({ onDone }) {
  const copyGroup = async () => {
    try {
      await navigator.clipboard.writeText(site.group);
      toast(t('feedback.copied'), { tone: 'good' });
    } catch {
      /* clipboard unavailable */
    }
    onDone?.();
  };
  return (
    <div>
      <div className={styles.menuTitle}>{t('feedback.title')}</div>
      <MenuItem icon={<Icon name="github" size={17} />} title={t('feedback.issue')} hint={t('feedback.issueHint')} href={site.issues} onClick={onDone} end={<Icon name="external" size={14} />} />
      {site.group && (
        <MenuItem icon={<Icon name="feedback" size={17} />} title={t('feedback.group')} hint={t('feedback.groupHint', { id: site.group })} onClick={copyGroup} end={<Icon name="copy" size={14} />} />
      )}
    </div>
  );
}

function LanguageMenu() {
  const lang = useLanguage();
  return (
    <Popover width={200} trigger={({ toggle, ref, open }) => <IconButton ref={ref} icon="language" label={t('header.language')} onClick={toggle} active={open} />}>
      {(close) => <LanguageItems current={lang} onDone={close} />}
    </Popover>
  );
}

function LanguageItems({ current, onDone }) {
  return LANGUAGES.map((language) => (
    <MenuItem
      key={language.code}
      icon={<span className={styles.langShort}>{language.short}</span>}
      title={language.label}
      hint={language.inProgress ? t('language.inProgress') : undefined}
      end={current === language.code ? <Icon name="check" size={16} /> : null}
      onClick={() => {
        onDone?.();
        if (current !== language.code) {
          setLanguage(language.code);
          if (language.inProgress) setTimeout(() => toast(t('language.pendingNotice')), 60);
        }
      }}
    />
  ));
}

function MobileMenu({ open, onClose, onNotice, update, onUpdate }) {
  const lang = useLanguage();
  const library = useLibrary();
  const openLibrary = (tab) => {
    onClose();
    showLibrary(tab);
  };
  const count = (n) => (n ? <span className={styles.menuCount}>{n}</span> : null);
  return (
    <Dialog open={open} onClose={onClose} title={t('app.title')}>
      <div className={styles.mobileMenu}>
        <MenuItem icon={<Icon name="history" size={17} />} title={t('library.history')} onClick={() => openLibrary('history')} end={count(library.history.length)} />
        <MenuItem icon={<Icon name="bookmark" size={17} />} title={t('library.favorites')} onClick={() => openLibrary('favorites')} end={count(library.favorites.length)} />
        <span className={styles.menuRule} />
        <MenuItem
          icon={<Icon name="book" size={17} />}
          title={t('header.notice')}
          onClick={() => {
            onClose();
            onNotice();
          }}
        />
        {update && (
          <MenuItem
            icon={<Icon name="download" size={17} />}
            title={t('header.update')}
            hint={updateHint(update)}
            end={update.status === 'available' ? <span className={styles.menuDot} /> : null}
            onClick={() => {
              onClose();
              onUpdate();
            }}
          />
        )}
        <MenuItem icon={<Icon name="github" size={17} />} title={`${t('header.github')} · ${t('header.star')}`} hint={t('header.starHint')} href={site.repository} end={<Icon name="external" size={14} />} />
        <FeedbackItems onDone={onClose} />
        <div className={styles.menuTitle}>{t('header.language')}</div>
        <LanguageItems current={lang} onDone={onClose} />
      </div>
    </Dialog>
  );
}
