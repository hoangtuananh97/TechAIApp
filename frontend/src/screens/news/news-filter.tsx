import { Cpu, Hash, type LucideIcon } from 'lucide-react';
import { Filter, type Site, type Topic } from '../../api/localai/internal/news';
import { cn, FOCUS } from '../../lib/class-names';
import { t } from '../../lib/translate';
import { useNews, useNewsStore } from './news-context';
import { ALL } from './news-store';

/** Chooses all articles, those about a topic, those of the websites about technology or those of one website. A number says how many were not seen. */
export function NewsFilter({ sites, topics }: { sites: Site[]; topics: Topic[] }) {
  const store = useNewsStore();
  const { site, topic, tech } = useNews((state) => state.filter);
  const technology = sites.filter((one) => one.tech);
  return (
    <div role="group" aria-label={t('news.show')} className="flex flex-wrap items-center gap-1.5">
      <Chip label={t('news.all')} on={!site && !topic && !tech} onClick={() => void store.choose(ALL)} />
      {topics.map(({ id, name, unseen }) => <Chip key={id} icon={Hash} label={name} unseen={unseen} on={topic === id} onClick={() => void store.choose(new Filter({ topic: id }))} />)}
      {topics.length > 0 && <span className="mx-1 h-5 w-px bg-border" aria-hidden />}
      {technology.length > 0 && <Chip icon={Cpu} label={t('news.technology')} unseen={technology.reduce((all, { unseen }) => all + unseen, 0)} on={tech} onClick={() => void store.choose(new Filter({ tech: true }))} />}
      {sites.map(({ id, name, unseen }) => <Chip key={id} label={name} unseen={unseen} on={site === id} onClick={() => void store.choose(new Filter({ site: id }))} />)}
    </div>
  );
}

type Props = { icon?: LucideIcon; label: string; unseen?: number; on: boolean; onClick: () => void };

function Chip({ icon: Icon, label, unseen = 0, on, onClick }: Props) {
  return (
    <button
      type="button"
      aria-pressed={on}
      onClick={onClick}
      className={cn('inline-flex min-h-8 max-w-full cursor-pointer items-center gap-1.5 rounded-full border px-3 py-1 text-[13px] font-medium transition-colors duration-150', on ? 'border-accent-fill bg-accent-fill text-on-accent' : 'border-border bg-surface-primary text-text-secondary hover:bg-surface-tertiary hover:text-text-primary dark:bg-surface-secondary', FOCUS)}
    >
      {Icon && <Icon className="size-3 shrink-0" aria-hidden />}
      <span className="min-w-0 text-left [overflow-wrap:anywhere]">{label}</span>
      {unseen > 0 && <span className={cn('shrink-0 text-caption tabular-nums', !on && 'text-accent')}>{unseen}<span className="sr-only"> {t('news.unseen')}</span></span>}
    </button>
  );
}
