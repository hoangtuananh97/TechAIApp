import { useEffect, useState, type FormEvent } from 'react';
import type { Paper } from '../../api/localai/internal/news';
import { Button } from '../../components/button';
import { Card } from '../../components/card';
import { Checkbox } from '../../components/checkbox';
import { TextField } from '../../components/text-field';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useNewsStore } from './news-context';
import { topicIdeas } from './topic-ideas';
import { useFollow } from './use-follow';

/** Nothing is followed yet. The person chooses, and nothing is chosen for them. */
export function FirstSteps({ onBusy }: { onBusy: (busy: boolean) => void }) {
  const store = useNewsStore();
  const { follow } = useFollow();
  const [papers, setPapers] = useState<Paper[]>([]);
  const [chosen, setChosen] = useState<string[]>([]);
  const [other, setOther] = useState('');
  const [topic, setTopic] = useState('');
  const [ideas, setIdeas] = useState<string[]>([]);
  const { busy, run } = useAction();
  useEffect(() => void store.papers().then(setPapers), [store]);
  const start = async (event: FormEvent) => {
    event.preventDefault();
    if (busy) return;
    onBusy(true);
    await run(async () => {
      // What was added is taken away here at once, so that it is not added twice when a website below cannot be followed.
      for (const { name, words } of topicIdeas()) {
        if (!ideas.includes(name)) continue;
        await store.saveTopic(0, name, words);
        setIdeas((now) => now.filter((one) => one !== name));
      }
      if (topic.trim()) {
        await store.saveTopic(0, topic.trim(), '');
        setTopic('');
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
        {[papers.filter(({ tech }) => !tech), papers.filter(({ tech }) => tech)].map((some, tech) => some.length > 0 && (
          <Choices key={tech} title={t(tech ? 'news.first_technology' : 'news.first_papers')} busy={busy} all={some.map(({ host, name }) => ({ id: host, name, detail: host }))} chosen={chosen} onChange={setChosen} />
        ))}
        <TextField label={t('news.first_other')} value={other} onChange={setOther} disabled={busy} placeholder={t('news.address_example')} />
        <Choices title={t('news.first_ideas')} busy={busy} all={topicIdeas().map(({ name }) => ({ id: name, name }))} chosen={ideas} onChange={setIdeas} />
        <TextField label={t('news.first_topic')} value={topic} onChange={setTopic} disabled={busy} most={60} placeholder={t('news.topic_example')} />
        <p className="text-caption text-text-muted">{t('news.first_privacy')}</p>
        <div><Button type="submit" variant="primary" loading={busy} disabled={chosen.length === 0 && !other.trim()}>{t('news.first_start')}</Button></div>
      </form>
    </Card>
  );
}

type ChoicesProps = { title: string; busy: boolean; all: { id: string; name: string; detail?: string }[]; chosen: string[]; onChange: (chosen: string[]) => void };

function Choices({ title, busy, all, chosen, onChange }: ChoicesProps) {
  return (
    <fieldset disabled={busy}>
      <legend className="mb-1 text-[13px] font-medium text-text-secondary">{title}</legend>
      <div className="grid grid-cols-2 gap-x-4">
        {all.map(({ id, name, detail }) => (
          <Checkbox key={id} label={<>{name}{detail && <span className="block text-caption text-text-muted">{detail}</span>}</>} checked={chosen.includes(id)} disabled={busy} onChange={(on) => onChange(on ? [...chosen, id] : chosen.filter((one) => one !== id))} />
        ))}
      </div>
    </fieldset>
  );
}
