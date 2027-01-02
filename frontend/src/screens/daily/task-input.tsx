import { Mic, Plus } from 'lucide-react';
import { useId, useRef } from 'react';
import { Button } from '../../components/button';
import { IconButton } from '../../components/icon-button';
import { useToast } from '../../components/toast';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useDictation } from '../../voice/use-dictation';
import { VoiceRow } from '../../voice/voice-row';
import { useDaily, useDailyStore } from './daily-context';

const LEAST = 2;
const MOST = 10; // lines; more can be scrolled

/** Takes one task or many, typed or spoken. The app takes them apart afterwards. */
export function TaskInput() {
  const store = useDailyStore();
  const draft = useDaily((state) => state.draft);
  const field = useRef<HTMLTextAreaElement>(null);
  const toast = useToast();
  const { busy, run } = useAction();
  const id = useId();
  const send = async () => {
    // Words can come before React has drawn them, so the store is asked.
    if (busy || !store.state.draft.trim()) return;
    await run(store.add);
    field.current?.focus();
  };
  const voice = useDictation({
    onWords: (words, now) => {
      const before = store.state.draft.trimEnd();
      store.write(before ? `${before}\n${words}` : words);
      if (now) void send();
    },
    onProblem: (message) => toast(message, 'err'),
  });
  const listening = voice.state !== 'off';
  return (
    <div className="overflow-hidden rounded-[var(--radius-panel)] border border-border bg-surface-secondary transition-colors focus-within:border-accent/45">
      <label htmlFor={id} className="block px-4 pt-3 text-[15px] font-semibold">{t('daily.ask')}</label>
      <textarea
        ref={field}
        id={id}
        rows={Math.min(MOST, Math.max(LEAST, draft.split('\n').length))}
        value={draft}
        readOnly={busy}
        placeholder={t('daily.ask_example')}
        spellCheck={false}
        onChange={(event) => store.write(event.target.value)}
        onKeyDown={(event) => {
          if (event.nativeEvent.isComposing) return;
          if (event.key === 'Escape' && listening) voice.end('cancel');
          else if (event.key === 'Enter' && !event.shiftKey) {
            if (listening) voice.end('send');
            else void send();
          } else return;
          event.preventDefault();
        }}
        className="block w-full resize-none bg-transparent px-4 pb-1 pt-1.5 text-body outline-none placeholder:text-text-muted"
      />
      <div className="flex items-center gap-1.5 px-2 pb-2">
        {listening ? <VoiceRow voice={voice} /> : (
          <>
            <span className="min-w-0 flex-1 px-2 text-caption text-text-muted">{t('daily.ask_hint')}</span>
            <IconButton
              icon={Mic}
              label={t('voice.start')}
              disabled={busy}
              onMouseDown={(event) => event.preventDefault()}
              onClick={() => {
                field.current?.focus();
                voice.start();
              }}
            />
            <Button variant="primary" icon={Plus} loading={busy} disabled={!draft.trim()} onClick={() => void send()}>{t('daily.add')}</Button>
          </>
        )}
      </div>
    </div>
  );
}
