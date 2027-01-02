import { FileText, ListTodo } from 'lucide-react';
import { Button } from '../../components/button';
import { formatWeekday } from '../../lib/format';
import { t } from '../../lib/translate';
import { useDaily } from '../daily/daily-context';
import { firstOnes } from '../daily/daily-store';

/** The work of the day in one line: a report to read, what comes first, or the question what there is to do. day: the report to open. */
export function TodayCard({ onOpen }: { onOpen: (day?: string) => void }) {
  const view = useDaily((state) => state.view);
  const first = useDaily(firstOnes);
  if (view.status !== 'ready') return null;
  const { tasks, notes, report_day: day } = view.data;
  const left = tasks.filter(({ state }) => state !== 'done').length;
  const some = tasks.length + notes.length > 0;
  const Icon = day ? FileText : ListTodo;
  const title = day ? t('daily.report_ready') : first ? t('daily.first', { n: String(first) }) : some ? t('daily.left', { n: String(left) }) : t('daily.ask');
  const text = day ? formatWeekday(day) : first ? tasks.filter(({ group }) => group === 'now').slice(0, 2).map((task) => task.title).join(' · ') : t(some ? 'daily.left_text' : 'daily.ask_hint');
  return (
    <section aria-label={t('nav.daily')} className="flex items-center gap-3.5 rounded-[var(--radius-panel)] border border-border bg-surface-primary px-4 py-3 shadow-[var(--shadow-1)] dark:bg-surface-secondary">
      <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-accent/12 text-accent"><Icon className="size-5" aria-hidden /></span>
      <div className="min-w-0 flex-1">
        <h2 className="text-[14.5px] font-semibold">{title}</h2>
        <p className="truncate text-[13px] text-text-secondary">{text}</p>
      </div>
      {day ? <Button onClick={() => onOpen(day)}>{t('daily.report_see')}</Button> : <Button onClick={() => onOpen()}>{t(some ? 'daily.open' : 'daily.begin')}</Button>}
    </section>
  );
}
