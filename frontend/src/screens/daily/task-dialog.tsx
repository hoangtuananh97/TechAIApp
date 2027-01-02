import { useId, useRef, useState, type FormEvent } from 'react';
import { Edit, type Task } from '../../api/localai/internal/daily';
import { Button } from '../../components/button';
import { DateField } from '../../components/date-field';
import { Dialog } from '../../components/dialog';
import { Select } from '../../components/select';
import { TextField } from '../../components/text-field';
import { lettersOver } from '../../lib/count-letters';
import { placeTime } from '../../lib/time-zone';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useDailyStore } from './daily-context';
import { LEVELS } from './daily-store';
import { asLevel, levelName } from './level-tag';
import { asKind, KINDS, kindName } from './task-kinds';

const MOST_TITLE = 300; // as in internal/daily

/** Reads "9", "9h30" and "9:30" as "09:30". Empty when there is no such hour. */
export function readHour(text: string): string {
  const [, hour = '', minute = ''] = /^\s*(\d{1,2})\s*(?:[:hg.]\s*(\d{2})?)?\s*$/i.exec(text) ?? [];
  return hour && Number(hour) < 24 && Number(minute) < 60 ? `${hour.padStart(2, '0')}:${minute.padStart(2, '0')}` : '';
}

const dayIn = (days: number) => placeTime(new Date(Date.now() + days * 86_400_000)).day;

/** Adds one task just as it is filled in, or changes one. */
export function TaskDialog({ task, onClose }: { task?: Task; onClose: () => void }) {
  const store = useDailyStore();
  const [title, setTitle] = useState(task?.title ?? '');
  const [kind, setKind] = useState(asKind(task?.kind ?? ''));
  const [level, setLevel] = useState(asLevel(task?.level ?? ''));
  const [day, setDay] = useState(task?.day ?? '');
  const [set, setSet] = useState(0); // the field keeps what is typed, so a day from a button needs a new one
  const [dayTyped, setDayTyped] = useState(true); // what stands in the field is a day, or nothing
  const [time, setTime] = useState(task?.time ?? '');
  const field = useRef<HTMLInputElement>(null);
  const form = useId();
  const { busy, run } = useAction();
  const hour = readHour(time);
  const wrongTime = !time.trim() ? undefined : !hour ? t('daily.no_hour') : !day ? t('daily.hour_needs_day') : undefined;
  const fits = title.trim() !== '' && !lettersOver(title, MOST_TITLE) && !wrongTime && dayTyped;
  const choose = (to: string) => {
    setDay(to);
    setDayTyped(true);
    setSet(set + 1);
    if (!to) setTime('');
  };
  const send = async (event: FormEvent) => {
    event.preventDefault();
    if (fits && !busy && (await run(() => store.save(new Edit({ id: task?.id ?? 0, title: title.trim(), kind, level, day, time: hour }))))) onClose();
  };
  return (
    <Dialog
      title={t(task ? 'daily.edit' : 'daily.new')}
      first={field}
      onClose={onClose}
      footer={<><Button onClick={onClose}>{t('common.cancel')}</Button><Button type="submit" form={form} variant="primary" disabled={!fits} loading={busy}>{t('daily.save')}</Button></>}
    >
      <form id={form} onSubmit={(event) => void send(event)} className="flex flex-col gap-3.5 text-text-primary">
        <TextField label={t('daily.title')} field={field} value={title} onChange={setTitle} most={MOST_TITLE} placeholder={t('daily.title_example')} />
        <div className="flex gap-3">
          <Select label={t('daily.level')} value={level} onChange={setLevel} options={LEVELS.map((value) => ({ value, label: levelName(value) }))} />
          <Select label={t('daily.kind')} value={kind} onChange={setKind} options={KINDS.map((value) => ({ value, label: kindName(value) }))} />
        </div>
        <div>
          <div className="flex gap-3">
            <DateField key={set} label={t('daily.day')} value={day} onChange={(to, typed) => { setDay(to); setDayTyped(to !== '' || typed.trim() === ''); }} />
            <TextField label={t('daily.time')} value={time} onChange={setTime} placeholder="15:00" error={wrongTime} />
          </div>
          <div className="mt-2 flex flex-wrap gap-1.5">
            <Button size="sm" onClick={() => choose(dayIn(0))}>{t('daily.today')}</Button>
            <Button size="sm" onClick={() => choose(dayIn(1))}>{t('daily.tomorrow')}</Button>
            {(day || time) && <Button size="sm" variant="ghost" onClick={() => choose('')}>{t('daily.no_due')}</Button>}
          </div>
        </div>
        {task?.said && (
          <div className="rounded-xl bg-surface-tertiary px-3 py-2.5 text-[13px]">
            <p className="text-caption text-text-muted">{t('daily.said')}</p>
            <p className="mt-0.5 max-h-32 overflow-y-auto whitespace-pre-line [overflow-wrap:anywhere]">“{task.said}”</p>
          </div>
        )}
      </form>
    </Dialog>
  );
}
