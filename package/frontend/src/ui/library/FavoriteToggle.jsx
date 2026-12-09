import { useState } from 'react';
import { t } from '../../i18n/index.js';
import { libraryActions, showLibrary, useFavorite } from '../../bridge/library.js';
import { toast } from '../kit/Toast.jsx';
import { Icon } from '../icons/Icon.jsx';
import styles from './FavoriteToggle.module.css';

/** Keeps the result on screen in the favorites, or takes it out again. `compact` shows only the ribbon. */
export function FavoriteToggle({ run, compact = false }) {
  const favorite = useFavorite(run.snapshot?.hash);
  const [pop, setPop] = useState(0);
  const [pending, setPending] = useState(false);
  if (!run.snapshot) return null;

  const toggle = async () => {
    if (pending) return;
    setPending(true);
    try {
      if (favorite) {
        const undo = await libraryActions.unfavoriteRun();
        if (undo) toast(t('library.unfavorited'), { action: { label: t('library.undo'), onClick: undo } });
      } else if (await libraryActions.favoriteRun()) {
        setPop((n) => n + 1);
        toast(t('library.favorited'), { tone: 'good', action: { label: t('library.view'), onClick: () => showLibrary('favorites') } });
      }
    } finally {
      setPending(false);
    }
  };

  const label = favorite ? t('library.favorited') : t('library.favorite');
  return (
    <button
      type="button"
      className={`${styles.toggle} ${favorite ? styles.on : ''} ${compact ? styles.compact : ''}`}
      onClick={toggle}
      aria-pressed={Boolean(favorite)}
      aria-label={compact ? label : undefined}
      title={favorite ? t('library.unfavorite') : compact ? label : undefined}
    >
      <span key={pop} className={`${styles.ribbon} ${pop ? styles.pop : ''}`}>
        <Icon name={favorite ? 'bookmarkFilled' : 'bookmark'} size={16} />
      </span>
      {!compact && <span>{label}</span>}
    </button>
  );
}
