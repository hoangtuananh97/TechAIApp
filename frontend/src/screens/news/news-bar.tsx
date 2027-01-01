import { CheckCheck, Sparkles, Square } from 'lucide-react';
import { Period } from '../../api/localai/internal/news';
import { Button } from '../../components/button';
import { Segmented } from '../../components/segmented';
import { Spinner } from '../../components/spinner';
import { useToast } from '../../components/toast';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useNews, useNewsStore } from './news-context';
import { NewsFault } from './news-fault';

const PERIODS = [
  { value: Period.Day, label: 'news.day', text: 'news.day_text' },
  { value: Period.Week, label: 'news.week', text: 'news.week_text' },
  { value: Period.Month, label: 'news.month', text: 'news.month_text' },
] as const;

/** Chooses the time whose most important articles are shown, and lets the model look at them. */
export function NewsBar({ empty, unseen }: { empty: boolean; unseen: boolean }) {
  const store = useNewsStore();
  const toast = useToast();
  const period = useNews((state) => state.period);
  const reviewing = useNews((state) => state.reviewing);
  const fault = useNews((state) => state.reviewFault);
  const writing = useNews((state) => state.writing !== null);
  const { run } = useAction();
  const ask = async () => {
    const out = await store.askModel();
    if (out) toast(out.read === 0 ? t('news.reviewed_all') : t('news.reviewed', { n: String(out.read), changed: String(out.changed) }));
  };
  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-wrap items-center gap-x-3 gap-y-2">
        <Segmented<Period> label={t('news.period')} options={PERIODS.map(({ value, label }) => ({ value, label: t(label) }))} value={period} onChange={(value) => void store.choosePeriod(value)} />
        <span className="min-w-0 flex-1 basis-48 text-caption text-text-muted">{PERIODS.map(({ value, text }) => value === period && t(text))}</span>
        {reviewing ? (
          <span className="flex items-center gap-2">
            <span role="status" className="inline-flex items-center gap-2 text-[13px] text-text-secondary"><Spinner />{reviewing.of ? t('news.reviewing', { done: String(reviewing.done), of: String(reviewing.of) }) : t('news.review_starting')}</span>
            <Button size="sm" icon={Square} onClick={store.stopModel}>{t('news.stop')}</Button>
          </span>
        ) : (
          !empty && <Button size="sm" icon={Sparkles} disabled={writing} data-tip={t('news.review_tip')} onClick={() => void ask()}>{t('news.review')}</Button>
        )}
        {unseen && !reviewing && <Button size="sm" variant="ghost" icon={CheckCheck} onClick={() => void run(store.seenAll)}>{t('news.seen_all')}</Button>}
      </div>
      {fault && <NewsFault fault={fault} />}
    </div>
  );
}
