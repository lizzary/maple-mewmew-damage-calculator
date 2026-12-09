import { t } from '../../i18n/index.js';
import { PixelMaple } from '../mascot/PixelMaple.jsx';
import { Button } from '../kit/Button.jsx';
import { Spinner } from '../kit/Bits.jsx';
import styles from './LoadState.module.css';

export function LoadState({ status, error, onRetry }) {
  const failed = status === 'error';
  return (
    <div className={styles.root} role={failed ? 'alert' : 'status'}>
      <PixelMaple size={128} mood={failed ? 'error' : 'working'} />
      {failed ? (
        <>
          <p className={styles.title}>{error?.offline ? t('status.offline') : t('status.loadFailed')}</p>
          <p className={styles.hint}>{error?.offline ? t('status.offlineHint') : error?.message}</p>
          <Button variant="primary" icon="refresh" onClick={onRetry}>
            {t('common.retry')}
          </Button>
        </>
      ) : (
        <p className={styles.loading}>
          <Spinner size={18} />
          {t('common.loading')}
        </p>
      )}
    </div>
  );
}
