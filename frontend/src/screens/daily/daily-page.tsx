import { FileText, Sparkles } from 'lucide-react';
import { useState } from 'react';
import type { Task, View } from '../../api/localai/internal/daily';
import { Button } from '../../components/button';
import { LoadFailed, Loading } from '../../components/call-state';
import { Note } from '../../components/note';
import { Spinner } from '../../components/spinner';
import { PagePanel } from '../../layout/page-panel';
import { formatWeekday } from '../../lib/format';
import { placeTime } from '../../lib/time-zone';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useDaily, useDailyStore } from './daily-context';
import { NoticeOffer } from './notice-offer';
import { TaskBoard } from './task-board';
import { TaskDialog } from './task-dialog';
import { TaskInput } from './task-input';

export function DailyPage({ onReport }: { onReport: (day: string) => void }) {
  const store = useDailyStore();
  const view = useDaily((state) => state.view);
  const today = placeTime(new Date()).day;
  // The one nobody has read yet comes first.
  const report = (view.status === 'ready' && view.data.report_day) || today;
  return (
    <PagePanel focusTitle title={t('nav.daily')} subtitle={formatWeekday(today)} actions={<Button icon={FileText} onClick={() => onReport(report)}>{t('daily.report')}</Button>}>
      {view.status === 'loading' && <Loading />}
      {view.status === 'failed' && <LoadFailed message={view.message} onRetry={() => void store.load()} />}
      {view.status === 'ready' && <Work view={view.data} />}
    </PagePanel>
  );
}

function Work({ view: { tasks, notes } }: { view: View }) {
  const store = useDailyStore();
  const [edited, setEdited] = useState<Task | 'new' | null>(null);
  const { busy, run } = useAction();
  const waiting = notes.filter(({ state }) => state === 'waiting');
  const plain = notes.filter(({ state }) => state === 'plain');
  return (
    <>
      <TaskInput />
      {waiting.length > 0 && (
        <div className="flex items-start gap-2.5 px-1 text-[13px] text-text-secondary">
          <span className="mt-0.5 text-accent"><Spinner /></span>
          <div className="min-w-0 flex-1">
            <p role="status" className="font-medium text-text-primary">{t('daily.sorting')}</p>
            {waiting.map(({ id, text }) => <p key={id} className="line-clamp-2 [overflow-wrap:anywhere]">{text}</p>)}
          </div>
        </div>
      )}
      {plain.length > 0 && (
        <Note tone="muted" icon={Sparkles} action={<Button size="sm" loading={busy} onClick={() => void run(() => store.again(plain.map(({ id }) => id)))}>{t('daily.again')}</Button>}>
          {t('daily.plain')}
        </Note>
      )}
      <NoticeOffer tasks={tasks} />
      <TaskBoard tasks={tasks} onEdit={setEdited} onNew={() => setEdited('new')} />
      {edited && <TaskDialog task={edited === 'new' ? undefined : edited} onClose={() => setEdited(null)} />}
    </>
  );
}
