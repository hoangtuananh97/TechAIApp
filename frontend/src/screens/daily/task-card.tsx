import { ArrowRight, CalendarClock, CircleCheck, Pencil, Sparkles, Trash2, TriangleAlert } from 'lucide-react';
import type { Task } from '../../api/localai/internal/daily';
import { Button } from '../../components/button';
import { useConfirm } from '../../components/confirm-dialog';
import { Menu } from '../../components/menu';
import { cn, FOCUS } from '../../lib/class-names';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useDailyStore } from './daily-context';
import { STATES, type Level, type State } from './daily-store';
import { asLevel, levelItems, LevelTag } from './level-tag';
import { kindName } from './task-kinds';

type Props = { task: Task; dragged: boolean; onDrag: () => void; onMove: (state: State) => void; onEdit: () => void };

/** One task. It is moved by dragging, from its menu, or with Alt and an arrow key. */
export function TaskCard({ task, dragged, onDrag, onMove, onEdit }: Props) {
  const store = useDailyStore();
  const confirm = useConfirm();
  const { busy, run } = useAction();
  const { id, title, state, reason, late } = task;
  const level = asLevel(task.level);
  const done = state === 'done';
  const guess = task.due_by === 'ai' && !done;
  const rank = (to: Level) => void run(() => store.rank(id, to));
  const drop = async () => {
    if (await confirm({ title: t('daily.drop_title'), text: t('daily.drop_text'), thing: { icon: Trash2, title, detail: '' }, confirmLabel: t('daily.drop'), danger: true })) await run(() => store.drop(id));
  };
  const Icon = done ? CircleCheck : late ? TriangleAlert : guess ? Sparkles : CalendarClock;
  return (
    <li
      draggable
      data-task={id}
      onDragStart={(event) => {
        event.dataTransfer.effectAllowed = 'move';
        event.dataTransfer.setData(DRAGGED, String(id)); // a type of our own, so no text field takes it
        onDrag();
      }}
      onKeyDown={(event) => {
        const by = event.altKey ? ({ ArrowLeft: -1, ArrowRight: 1 } as const)[event.key] : undefined;
        const to = by && STATES[STATES.findIndex((one) => one === state) + by];
        if (!to) return;
        event.preventDefault();
        onMove(to);
      }}
      className={cn('relative cursor-grab rounded-xl border border-border bg-surface-primary p-3 shadow-[var(--shadow-1)] transition-[opacity,border-color] hover:border-text-muted/60 active:cursor-grabbing dark:bg-surface-tertiary', dragged && 'opacity-40')}
    >
      <div className="flex items-start gap-1">
        <button type="button" aria-keyshortcuts="Alt+ArrowLeft Alt+ArrowRight" onClick={onEdit} className={cn('min-w-0 flex-1 cursor-pointer rounded-md text-left text-[13.5px] font-medium leading-5 [overflow-wrap:anywhere]', done && 'text-text-secondary', FOCUS)}>{title}</button>
        <span className="-mr-1.5 -mt-1.5">
          <Menu
            size="sm"
            label={t('daily.more', { name: title })}
            items={[
              { label: t('daily.edit'), icon: Pencil, onSelect: onEdit },
              ...STATES.filter((to) => to !== state).map((to) => ({ label: t('daily.move_to', { column: t(`daily.${to}`) }), icon: ArrowRight, onSelect: () => onMove(to) })),
              ...levelItems(level, rank).map((item, i) => ({ ...item, separated: i === 0 })),
              { label: t('daily.drop'), icon: Trash2, separated: true, onSelect: () => void drop() },
            ]}
          />
        </span>
      </div>
      {reason && (
        <p className={cn('mt-1 flex items-start gap-1.5 text-caption', late ? 'font-medium text-error' : 'text-text-secondary')}>
          <Icon className="mt-0.5 size-3.5 shrink-0" aria-hidden />
          <span className="min-w-0">{reason}</span>
        </p>
      )}
      <div className={cn('flex flex-wrap items-center gap-2 text-caption text-text-muted', ((!done && level !== 'normal') || task.kind !== 'other') && 'mt-2')}>
        {!done && <LevelTag level={level} onRank={rank} />}
        {task.kind !== 'other' && <span>{kindName(task.kind)}</span>}
      </div>
      {guess && (
        <div className="mt-2 flex flex-wrap gap-1.5">
          <Button size="sm" loading={busy} onClick={() => void run(() => store.accept(id))}>{t('daily.accept')}</Button>
          <Button size="sm" variant="ghost" onClick={onEdit}>{t('daily.change')}</Button>
        </div>
      )}
    </li>
  );
}

const DRAGGED = 'application/x-daily-task';
