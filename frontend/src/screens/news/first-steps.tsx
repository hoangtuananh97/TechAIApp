import { useEffect, useState, type FormEvent } from 'react';
import type { Paper } from '../../api/localai/internal/news';
import { Button } from '../../components/button';
import { Card } from '../../components/card';
import { Checkbox } from '../../components/checkbox';
import { TextField } from '../../components/text-field';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useNewsStore } from './news-context';
import { useFollow } from './use-follow';

/** Nothing is followed yet. The person chooses, and nothing is chosen for them. */
export function FirstSteps({ onBusy }: { onBusy: (busy: boolean) => void }) {
  const store = useNewsStore();
  const { follow } = useFollow();
  const [papers, setPapers] = useState<Paper[]>([]);
  const [chosen, setChosen] = useState<string[]>([]);
  const [other, setOther] = useState('');
  const [topic, setTopic] = useState('');
  const { busy, run } = useAction();
  useEffect(() => void store.papers().then(setPapers), [store]);
  const start = async (event: FormEvent) => {
    event.preventDefault();
    if (busy) return;
    onBusy(true);
    await run(async () => {
      if (topic.trim()) {
        await store.saveTopic(0, topic.trim(), '');
        setTopic(''); // it is there now, also when a website below cannot be followed
      }
      // One after the other: any of them may lead to a question.
      for (const host of chosen) if (await follow(host)) setChosen((now) => now.filter((one) => one !== host));
      if (other.trim() && (await follow(other.trim()))) setOther('');
    });
    onBusy(false);
  };
  return (
    <Card title={t('news.first_title')}>
      <form onSubmit={(event) => void start(event)} className="flex flex-col gap-4">
        <p className="text-text-secondary">{t('news.first_text')}</p>
        <fieldset disabled={busy}>
          <legend className="mb-1 text-[13px] font-medium text-text-secondary">{t('news.first_papers')}</legend>
          <div className="grid grid-cols-2 gap-x-4">
            {papers.map(({ host, name }) => (
              <Checkbox key={host} label={<>{name}<span className="block text-caption text-text-muted">{host}</span></>} checked={chosen.includes(host)} disabled={busy} onChange={(on) => setChosen((now) => (on ? [...now, host] : now.filter((one) => one !== host)))} />
            ))}
          </div>
        </fieldset>
        <TextField label={t('news.first_other')} value={other} onChange={setOther} disabled={busy} placeholder={t('news.address_example')} />
        <TextField label={t('news.first_topic')} value={topic} onChange={setTopic} disabled={busy} most={60} placeholder={t('news.topic_example')} />
        <p className="text-caption text-text-muted">{t('news.first_privacy')}</p>
        <div><Button type="submit" variant="primary" loading={busy} disabled={chosen.length === 0 && !other.trim()}>{t('news.first_start')}</Button></div>
      </form>
    </Card>
  );
}
