import { useRef, useState } from 'react';
import { Button } from '../components/button';
import { Dialog } from '../components/dialog';
import { Spinner } from '../components/spinner';
import { t } from '../lib/translate';

const DOUBLE = 600; // the second half of a double click on the microphone lands behind the dialog

/** Counts down to the moment from which the person is recorded. */
export function VoiceCount({ left, onCancel }: { left: number; onCancel: () => void }) {
  const cancel = useRef<HTMLButtonElement>(null);
  const [began] = useState(() => Date.now());
  return (
    <Dialog
      title={t('voice.count_title')}
      text={t(left ? 'voice.count_text' : 'voice.count_wait')}
      first={cancel}
      onClose={() => Date.now() - began > DOUBLE && onCancel()}
      footer={<Button ref={cancel} onClick={onCancel}>{t('common.cancel')}</Button>}
    >
      <div role="timer" className="mx-auto my-3 grid size-28 place-items-center rounded-full border-4 border-accent/25 text-[52px] font-semibold leading-none tabular-nums text-accent">
        {left || <span className="grid scale-200 place-items-center"><Spinner /></span>}
      </div>
    </Dialog>
  );
}
