import { LoaderCircle, Mic } from 'lucide-react';
import { IconButton } from '../components/icon-button';
import { t } from '../lib/translate';
import type { useDictation } from './use-dictation';

/** Starts to listen. It turns until the microphone hears; only then does the row for speaking take its place. */
export function VoiceButton({ voice: { state }, disabled, onClick }: { voice: Pick<ReturnType<typeof useDictation>, 'state'>; disabled?: boolean; onClick: () => void }) {
  const opening = state === 'opening';
  return (
    <IconButton
      icon={opening ? LoaderCircle : Mic}
      label={t(opening ? 'voice.opening' : 'voice.start')}
      aria-busy={opening}
      disabled={disabled}
      className={opening ? 'text-accent! [&>svg]:animate-spin' : undefined}
      onMouseDown={(event) => event.preventDefault()}
      onClick={onClick}
    />
  );
}
