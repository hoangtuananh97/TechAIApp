import { ChevronDown, ChevronUp, ExternalLink, Sparkles, Square } from 'lucide-react';
import { useContext } from 'react';
import type { Item, Summary } from '../../api/localai/internal/news';
import { Button } from '../../components/button';
import { Spinner } from '../../components/spinner';
import { cn, FOCUS } from '../../lib/class-names';
import { formatTime } from '../../lib/format';
import { useSetting } from '../../lib/settings-context';
import { opening } from '../../lib/opening';
import { OpenModels } from '../../lib/open-models';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { howLongAgo } from './how-long-ago';
import { useNews, useNewsStore } from './news-context';
import { NewsPicture } from './news-picture';

const MOST = 170; // letters of an introduction: about two lines
const NEEDS_MODEL = ['no_model', 'no_engine'];

/** One article. Title and introduction come from a website, so they are only ever text. */
export function NewsItem({ item }: { item: Item }) {
  const { id, title, about, host, at, guessed, seen, readable, picture, kept, sites, topics, summary } = item;
  const store = useNewsStore();
  const open = useNews((state) => state.open[id] === true);
  const writing = useNews((state) => state.writing);
  const fault = useNews((state) => state.faults[id]);
  const openModels = useContext(OpenModels);
  const pictures = useSetting('news.pictures') === true;
  const { run } = useAction();
  const read = () => void run(() => store.read(id));
  const facts = [sites.join(', '), guessed ? t('news.seen_at', { time: formatTime(at) }) : howLongAgo(at), topics.join(', ')].filter(Boolean);
  return (
    <li className="flex gap-3 border-t border-border py-3.5 first:border-t-0">
      <span className="grid h-6 w-2 shrink-0 place-items-center">
        {!seen && <span role="img" aria-label={t('news.not_seen')} data-tip={t('news.not_seen')} className="size-2 rounded-full bg-accent" />}
      </span>
      <div className="min-w-0 flex-1 [overflow-wrap:anywhere]">
        <button type="button" onClick={read} data-tip={t('news.opens', { host })} className={cn('cursor-pointer rounded text-left text-[15px] leading-6 hover:text-accent hover:underline', seen ? 'font-medium text-text-secondary' : 'font-semibold', FOCUS)}>{title}</button>
        <p className="mt-0.5 text-caption text-text-muted">{facts.join(' · ')}</p>
        {about && <p className="mt-1 text-[13px] leading-5 text-text-secondary" title={about}>{opening(about, MOST)}</p>}
        <div className="mt-2 flex flex-wrap items-center gap-2">
          {writing === id ? (
            <>
              <span role="status" className="inline-flex items-center gap-2 text-[13px] text-text-secondary"><Spinner />{t('news.writing')}</span>
              <Button size="sm" icon={Square} onClick={store.stop}>{t('news.stop')}</Button>
            </>
          ) : summary ? (
            <Button size="sm" icon={open ? ChevronUp : ChevronDown} aria-expanded={open} onClick={() => store.toggle(id)}>{t(open ? 'news.hide_summary' : 'news.show_summary')}</Button>
          ) : (
            readable && <Button size="sm" icon={Sparkles} disabled={writing !== null} onClick={() => void store.summarize(item)}>{t('news.summarize')}</Button>
          )}
          <Button size="sm" variant="ghost" icon={ExternalLink} onClick={read}>{t('news.open')}</Button>
        </div>
        {fault && (
          <div role="alert" className="mt-2 flex flex-wrap items-center gap-2 text-[13px] text-error">
            <span>{fault.message}</span>
            {NEEDS_MODEL.includes(fault.code) && <Button size="sm" onClick={openModels}>{t('news.to_models')}</Button>}
          </div>
        )}
        {summary && open && <Points summary={summary} />}
      </div>
      {picture && pictures && <NewsPicture item={id} kept={kept} />}
    </li>
  );
}

function Points({ summary: { points, cut } }: { summary: Summary }) {
  return (
    <div className="mt-2.5 rounded-xl border border-border bg-surface-secondary px-3.5 py-3 dark:bg-surface-tertiary">
      <ul className="flex list-disc flex-col gap-1.5 pl-4 text-[13.5px] leading-5">
        {points.map((point, i) => <li key={i}>{point}</li>)}
      </ul>
      <p className="mt-2 text-caption text-text-muted">{t(cut ? 'news.summary_cut' : 'news.summary_note')}</p>
    </div>
  );
}
