import { useId, useRef, useState, type FormEvent } from 'react';
import type { Topic } from '../../api/localai/internal/news';
import { Button } from '../../components/button';
import { Dialog } from '../../components/dialog';
import { TextField } from '../../components/text-field';
import { lettersOver } from '../../lib/count-letters';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useNewsStore } from './news-context';

/** The limits of internal/news/match.go. */
const MOST_NAME = 60;
const MOST_WORDS = 500;

/** Adds a topic, or changes one. */
export function TopicDialog({ topic, onClose }: { topic?: Topic; onClose: () => void }) {
  const store = useNewsStore();
  const [name, setName] = useState(topic?.name ?? '');
  const [words, setWords] = useState(topic?.words ?? '');
  const field = useRef<HTMLInputElement>(null);
  const form = useId();
  const { busy, run } = useAction();
  const fits = name.trim() !== '' && !lettersOver(name, MOST_NAME) && !lettersOver(words, MOST_WORDS);
  const send = async (event: FormEvent) => {
    event.preventDefault();
    if (fits && !busy && (await run(() => store.saveTopic(topic?.id ?? 0, name.trim(), words.trim())))) onClose();
  };
  return (
    <Dialog
      title={t(topic ? 'news.topic_edit' : 'news.topic_add')}
      first={field}
      onClose={onClose}
      footer={<><Button onClick={onClose}>{t('common.cancel')}</Button><Button type="submit" form={form} variant="primary" disabled={!fits} loading={busy}>{t('news.save')}</Button></>}
    >
      <form id={form} onSubmit={(event) => void send(event)} className="flex flex-col gap-3.5 text-text-primary">
        <TextField label={t('news.topic_name')} field={field} value={name} onChange={setName} most={MOST_NAME} placeholder={t('news.topic_example')} />
        <TextField label={t('news.topic_words')} value={words} onChange={setWords} most={MOST_WORDS} placeholder={t('news.topic_words_example')} />
        <p className="text-caption text-text-muted">{t('news.topic_hint')}</p>
      </form>
    </Dialog>
  );
}
