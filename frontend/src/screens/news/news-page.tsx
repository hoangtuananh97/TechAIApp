import { CheckCheck, Newspaper, RefreshCw, SlidersHorizontal, TriangleAlert } from 'lucide-react';
import { useEffect, useState } from 'react';
import type { NewsView } from '../../api/localai/internal/api';
import { Button } from '../../components/button';
import { LoadFailed, Loading } from '../../components/call-state';
import { Empty } from '../../components/empty';
import { Note } from '../../components/note';
import { PagePanel } from '../../layout/page-panel';
import { formatTime } from '../../lib/format';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { FirstSteps } from './first-steps';
import { NewsFilter } from './news-filter';
import { NewsItem } from './news-item';
import { useNews, useNewsStore } from './news-context';

export function NewsPage({ onFollow }: { onFollow: () => void }) {
  const store = useNewsStore();
  const view = useNews((state) => state.view);
  const working = useNews((state) => state.working);
  const { run } = useAction();
  const [starting, setStarting] = useState(false); // the first websites are added one by one, and all of them belong to the same step
  useEffect(() => void store.load(), [store]);
  const first = view.status === 'ready' && (starting || view.data.sites.length === 0);
  const looked = view.status === 'ready' && view.data.updated_at;
  return (
    <PagePanel
      focusTitle
      title={t('nav.news')}
      subtitle={looked && !first ? t('news.updated_at', { time: formatTime(looked) }) : t('news.subtitle')}
      actions={view.status === 'ready' && !first && (
        <>
          <Button size="sm" icon={SlidersHorizontal} onClick={onFollow}>{t('news.follow')}</Button>
          <Button size="sm" variant="primary" icon={RefreshCw} loading={working} onClick={() => void run(store.update)}>{t('news.update')}</Button>
        </>
      )}
    >
      {view.status === 'loading' && <Loading />}
      {view.status === 'failed' && <LoadFailed message={view.message} onRetry={() => void store.load()} />}
      {first && <FirstSteps onBusy={setStarting} />}
      {view.status === 'ready' && !first && <List view={view.data} onFollow={onFollow} />}
    </PagePanel>
  );
}

function List({ view: { sites, topics, items, more }, onFollow }: { view: NewsView; onFollow: () => void }) {
  const store = useNewsStore();
  const filter = useNews((state) => state.filter);
  const { busy, run } = useAction();
  const troubled = sites.filter(({ error }) => error !== '');
  const topic = topics.find(({ id }) => id === filter.topic);
  return (
    <>
      <NewsFilter sites={sites} topics={topics} />
      {troubled.length > 0 && (
        <Note tone="warn" icon={TriangleAlert} action={<Button size="sm" onClick={onFollow}>{t('news.trouble_see')}</Button>}>
          {t('news.trouble', { n: String(troubled.length), names: troubled.slice(0, 3).map(({ name }) => name).join(', ') + (troubled.length > 3 ? '…' : '') })}
        </Note>
      )}
      {items.length === 0 ? (
        <Empty icon={Newspaper} title={topic ? t('news.none_topic', { name: topic.name }) : t('news.none')} text={t(topic ? 'news.none_topic_text' : 'news.none_text')} action={topic && <Button onClick={onFollow}>{t('news.change_topic')}</Button>} />
      ) : (
        <div>
          {items.some(({ seen }) => !seen) && (
            <div className="mb-1 flex justify-end"><Button size="sm" variant="ghost" icon={CheckCheck} onClick={() => void run(store.seenAll)}>{t('news.seen_all')}</Button></div>
          )}
          <ul aria-label={t('nav.news')} className="rounded-[var(--radius-panel)] border border-border bg-surface-primary px-4 dark:bg-surface-secondary">
            {items.map((item) => <NewsItem key={item.id} item={item} />)}
          </ul>
          {more && <div className="mt-3 flex justify-center"><Button loading={busy} onClick={() => void run(store.more)}>{t('news.more')}</Button></div>}
        </div>
      )}
    </>
  );
}
