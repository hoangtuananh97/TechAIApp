import { Mic } from 'lucide-react';
import { IconButton } from '../components/icon-button';
import { t } from '../lib/translate';
import type { useDictation } from './use-dictation';
import { VoiceCount } from './voice-count';

type Props = { voice: Pick<ReturnType<typeof useDictation>, 'count' | 'end'>; disabled?: boolean; onClick: () => void };

/** Starts to listen. A count comes first, until the microphone hears. */
export function VoiceButton({ voice: { count, end }, disabled, onClick }: Props) {
  return (
    <>
      <IconButton icon={Mic} label={t('voice.start')} disabled={disabled} onMouseDown={(event) => event.preventDefault()} onClick={onClick} />
      {count !== null && <VoiceCount left={count} onCancel={() => end('cancel')} />}
    </>
  );
}
