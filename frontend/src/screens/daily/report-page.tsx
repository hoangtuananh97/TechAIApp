import { CalendarClock, CircleCheck, CircleDashed, Copy, FileText, ListOrdered, LoaderCircle, RefreshCw, TriangleAlert, type LucideIcon } from 'lucide-react';
import { useCallback, useEffect } from 'react';
import { DailyService } from '../../api/localai/internal/api';
import { Line, Report } from '../../api/localai/internal/daily';
import { Button } from '../../components/button';
import { LoadFailed, Loading } from '../../components/call-state';
import { Card } from '../../components/card';
import { Empty } from '../../components/empty';
import { Fold } from '../../components/fold';
import { Note } from '../../components/note';
import { Select } from '../../components/select';
import { SettingRow } from '../../components/setting-row';
import { Switch } from '../../components/switch';
import { PagePanel } from '../../layout/page-panel';
import { unwrap } from '../../lib/call';
import { cn } from '../../lib/class-names';
import { useCopyText } from '../../lib/copy-text';
import { formatTime, formatWeekday } from '../../lib/format';
import { useSetting, useSettings } from '../../lib/settings-context';
import { placeTime } from '../../lib/time-zone';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useAppEvent } from '../../lib/use-app-event';
import { useCall } from '../../lib/use-call';
import { useDaily } from './daily-context';
import { asLevel, LevelMark } from './level-tag';
import { HourSetting, NumberSetting } from './typed-setting';
import { useNotices } from './use-notices';

type Props = { day: string; onDay: (day: string) => void; onBack: () => void };

/** What was done on a day, as the app wrote it, and when it writes that by itself. */
export function ReportPage({ day, onDay, onBack }: Props) {
  const copy = useCopyText();
  const { busy, run } = useAction();
  const load = useCallback(async () => {
    const days = await unwrap(DailyService.Days(), [] as string[]);
    return { days, report: days.includes(day) ? await unwrap(DailyService.Report(day), new Report()) : null };
  }, [day]);
  const { state, reload } = useCall(load);
  useAppEvent('daily.changed', useCallback(() => void reload(), [reload]));
  const report = state.status === 'ready' ? state.data.report : null;
  const unread = useDaily(({ view }) => (view.status === 'ready' ? view.data.report_day : ''));
  const read = report?.day;
  // Looking at the report takes its card off the start page, and nothing tells of it any more. In a closed window nobody looks at it.
  useEffect(() => {
    if (!read || read !== unread) return;
    const see = () => void (document.visibilityState === 'visible' && document.hasFocus() && DailyService.See(read).catch(() => undefined));
    see();
    window.addEventListener('focus', see);
    document.addEventListener('visibilitychange', see);
    return () => {
      window.removeEventListener('focus', see);
      document.removeEventListener('visibilitychange', see);
    };
  }, [read, unread]);

  const today = placeTime(new Date()).day;
  const write = () =>
    run(async () => {
      await unwrap(DailyService.Write(day), false);
      await reload();
    });
  const days = [...new Set([today, day, ...(state.status === 'ready' ? state.data.days : [])])].sort().reverse();
  const year = (one: string) => one.slice(0, 4) !== today.slice(0, 4);
  return (
    <PagePanel
      focusTitle
      title={t('daily.report')}
      subtitle={report ? t('daily.report_made', { time: formatTime(report.made_at) }) : undefined}
      onBack={onBack}
      actions={report && <Button icon={Copy} onClick={() => void run(async () => copy(await unwrap(DailyService.Text(day), '')))}>{t('daily.report_copy')}</Button>}
    >
      <div className="flex max-w-72">
        <Select label={t('daily.day')} value={day} onChange={onDay} options={days.map((one) => ({ value: one, label: one === today ? t('daily.today') : formatWeekday(one, year(one)) }))} />
      </div>
      {state.status === 'loading' && <Loading />}
      {state.status === 'failed' && <LoadFailed message={state.message} onRetry={() => void reload()} />}
      {report?.stale && (
        <Note tone="muted" icon={RefreshCw} action={<Button size="sm" loading={busy} onClick={() => void write()}>{t('daily.report_again')}</Button>}>{t('daily.report_stale')}</Note>
      )}
      {report && <Parts report={report} />}
      {state.status === 'ready' && !report && <NoReport today={day === today} busy={busy} onWrite={() => void write()} />}
      <ByItself />
    </PagePanel>
  );
}

function NoReport({ today, busy, onWrite }: { today: boolean; busy: boolean; onWrite: () => void }) {
  const auto = useSetting('daily.auto_report') === true;
  const at = String(useSetting('daily.report_at') ?? '');
  return (
    <Empty
      icon={FileText}
      title={t(today ? 'daily.report_none' : 'daily.report_none_then')}
      text={today && auto ? t('daily.report_later', { time: at }) : t('daily.report_write_hint')}
      action={<Button variant="primary" loading={busy} onClick={onWrite}>{t('daily.report_write')}</Button>}
    />
  );
}

function Parts({ report: { overview, done, doing, late, open, tomorrow } }: { report: Report }) {
  const nothing = done.length + doing.length + late.length + open.length === 0;
  if (nothing) return <p className="px-1 text-text-secondary">{t('daily.report_empty')}</p>;
  return (
    <>
      {overview && <p className="max-w-prose px-1 text-body leading-6 [overflow-wrap:anywhere]">{overview}</p>}
      <div className="@container">
        <div className="grid items-start gap-3 @2xl:grid-cols-2">
          <Part icon={CircleCheck} name={t('daily.done')} lines={done} />
          <Part icon={TriangleAlert} name={t('daily.late')} lines={late} late />
          <Part icon={LoaderCircle} name={t('daily.doing')} lines={doing} />
          <Part icon={CircleDashed} name={t('daily.report_open')} lines={open} />
          <Part icon={ListOrdered} name={t('daily.report_next')} lines={tomorrow} uncounted />
        </div>
      </div>
    </>
  );
}

/** uncounted: a proposal, not a part of the work that was counted. */
function Part({ icon, name, lines, late = false, uncounted = false }: { icon: LucideIcon; name: string; lines: Line[]; late?: boolean; uncounted?: boolean }) {
  if (lines.length === 0) return null;
  const title = uncounted ? name : `${name} (${lines.length})`;
  return (
    <section aria-label={title}>
      <Card title={title} icon={icon}>
        <ul className="flex flex-col divide-y divide-border">
          {lines.map(({ title: what, level, reason }, i) => (
            <li key={i} className="flex items-start gap-2 py-2 first:pt-0 last:pb-0">
              <div className="min-w-0 flex-1">
                <p className="text-[13.5px] leading-5 [overflow-wrap:anywhere]">{what}</p>
                {reason && !uncounted && (
                  <p className={cn('mt-0.5 flex items-center gap-1.5 text-caption', late ? 'text-error' : 'text-text-secondary')}>
                    <CalendarClock className="size-3.5 shrink-0" aria-hidden />
                    {reason}
                  </p>
                )}
              </div>
              {!uncounted && <LevelMark level={asLevel(level)} />}
            </li>
          ))}
        </ul>
      </Card>
    </section>
  );
}

function ByItself() {
  const { save } = useSettings();
  const auto = useSetting('daily.auto_report') === true;
  const { notices, turn } = useNotices();
  const { busy, run } = useAction();
  const on = notices === 'on';
  const hint = notices === 'refused' ? 'daily.notice_refused' : notices === 'unavailable' ? 'daily.notice_unavailable' : 'daily.notice_text';
  return (
    <>
      <Card>
        <SettingRow title={t('daily.auto')} hint={t('daily.auto_hint')}>
          <Switch label={t('daily.auto')} checked={auto} onChange={(next) => void save('daily.auto_report', next)} />
        </SettingRow>
        {auto && <div className="flex max-w-72 pb-4"><HourSetting name="daily.report_at" label={t('daily.report_at')} /></div>}
        <SettingRow title={t('daily.notice')} hint={t(hint)}>
          <Switch label={t('daily.notice')} checked={on} disabled={busy || notices === '' || notices === 'unavailable'} onChange={(next) => void run(async () => void (await turn(next)))} />
        </SettingRow>
        {on && <div className="flex max-w-72 pt-3.5"><HourSetting name="daily.morning_at" label={t('daily.morning_at')} /></div>}
      </Card>
      <Fold title={t('daily.advanced')}>
        <div className="flex flex-wrap gap-4">
          {on && <div className="flex w-72"><NumberSetting name="daily.notify_before" label={t('daily.notify_before')} least={0} most={120} /></div>}
          <div className="flex w-72"><NumberSetting name="daily.keep_days" label={t('daily.keep_days')} least={7} most={3650} /></div>
        </div>
      </Fold>
    </>
  );
}
