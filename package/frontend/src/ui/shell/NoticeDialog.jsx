import { t } from '../../i18n/index.js';
import { site } from '../../config/site.js';
import { Dialog } from '../kit/Dialog.jsx';
import { Button } from '../kit/Button.jsx';
import { Icon } from '../icons/Icon.jsx';
import { PixelMaple } from '../mascot/PixelMaple.jsx';
import styles from './NoticeDialog.module.css';

const EMPHASIS = /！！！(.+?)！！！/;

export function NoticeDialog({ open, onClose }) {
  const items = t('notice.items');
  return (
    <Dialog open={open} onClose={onClose} width={560} className={styles.dialog} labelledBy="notice-title" bare>
      <div className={styles.peek} aria-hidden="true">
        <PixelMaple size={64} />
      </div>
      <h2 id="notice-title" className={styles.title}>
        {t('notice.title')}
      </h2>
      <ol className={styles.list}>
        {(Array.isArray(items) ? items : []).map((item, i) => {
          const match = item.match(EMPHASIS);
          return (
            <li key={i} className={styles.item} style={{ '--i': i }}>
              <span className={styles.index}>{String(i + 1).padStart(2, '0')}</span>
              {match ? (
                <span>
                  {item.slice(0, match.index)}
                  <mark className={styles.emphasis}>
                    <Icon name="warning" size={15} />
                    {match[0]}
                  </mark>
                  {item.slice(match.index + match[0].length)}
                </span>
              ) : (
                <span>{item}</span>
              )}
            </li>
          );
        })}
      </ol>
      <a className={styles.repo} href={site.repository} target="_blank" rel="noreferrer noopener">
        <Icon name="github" size={18} />
        <span className={styles.repoLabel}>{t('notice.github')}</span>
        <span className={styles.repoUrl}>{site.repository.replace(/^https:\/\//, '')}</span>
        <Icon name="external" size={14} />
      </a>
      <div className={styles.footer}>
        <a className={styles.license} href={site.licenseUrl} target="_blank" rel="noreferrer noopener">
          {t('notice.license')}
        </a>
        <Button variant="primary" size="lg" onClick={onClose} className={styles.confirm}>
          {t('notice.confirm')}
        </Button>
      </div>
    </Dialog>
  );
}
