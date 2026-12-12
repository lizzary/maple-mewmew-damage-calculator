import { useState } from 'react';
import { t } from '../../i18n/index.js';
import { Dialog } from './Dialog.jsx';
import { Button } from './Button.jsx';
import styles from './Confirm.module.css';

/** Omit onConfirm for a message with a single acknowledgment button. */
export function useConfirm() {
  const [state, setState] = useState(null);
  const ask = (message, onConfirm, { confirmLabel, tone = 'primary' } = {}) => setState({ message, onConfirm, confirmLabel, tone });
  const close = () => setState(null);
  const element = (
    <Dialog open={Boolean(state)} onClose={close} label={state?.message} width={380} closable>
      <p className={styles.message}>{state?.message}</p>
      <div className={styles.actions}>
        {state?.onConfirm && <Button onClick={close}>{t('common.cancel')}</Button>}
        <Button
          variant={state?.tone === 'danger' ? 'danger' : 'primary'}
          onClick={() => {
            state?.onConfirm?.();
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
