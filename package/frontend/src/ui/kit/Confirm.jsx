import { useState } from 'react';
import { t } from '../../i18n/index.js';
import { Dialog } from './Dialog.jsx';
import { Button } from './Button.jsx';
import styles from './Confirm.module.css';

/** Returns [ask, element]. ask(message, onConfirm, {tone}) opens a small confirmation. */
export function useConfirm() {
  const [state, setState] = useState(null);
  const ask = (message, onConfirm, { confirmLabel, tone = 'primary' } = {}) => setState({ message, onConfirm, confirmLabel, tone });
  const close = () => setState(null);
  const element = (
    <Dialog open={Boolean(state)} onClose={close} width={380} closable>
      <p className={styles.message}>{state?.message}</p>
      <div className={styles.actions}>
        <Button onClick={close}>{t('common.cancel')}</Button>
        <Button
          variant={state?.tone === 'danger' ? 'danger' : 'primary'}
          onClick={() => {
            state?.onConfirm();
            close();
          }}
        >
          {state?.confirmLabel ?? t('common.confirm')}
        </Button>
      </div>
    </Dialog>
  );
  return [ask, element];
}
