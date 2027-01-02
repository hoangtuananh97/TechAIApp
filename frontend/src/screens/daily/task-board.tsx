import { Plus } from 'lucide-react';
import { useEffect, useLayoutEffect, useRef, useState, type ReactNode } from 'react';
import type { Task } from '../../api/localai/internal/daily';
import { IconButton } from '../../components/icon-button';
import { useToast } from '../../components/toast';
import { messageOf } from '../../lib/call';
import { cn } from '../../lib/class-names';
import { t } from '../../lib/translate';
import { useDailyStore } from './daily-context';
import { STATES, type State } from './daily-store';
import { TaskCard } from './task-card';

const GROUPS = ['now', 'next', 'later'] as const;

type Props = { tasks: Task[]; onEdit: (task: Task) => void; onNew: () => void };

/** Three columns. A card goes to another one by dragging it there; the app decides about the order inside. */
export function TaskBoard({ tasks, onEdit, onNew }: Props) {
  const store = useDailyStore();
  const toast = useToast();
  const [dragged, setDragged] = useState<Task | null>(null);
  const [over, setOver] = useState<State | null>(null);
  const [told, setTold] = useState('');
  const board = useRef<HTMLDivElement>(null);
  const moved = useRef(0); // the card that was moved with a key keeps the focus, in whatever column it is drawn next
  useLayoutEffect(() => {
    if (moved.current && document.activeElement === document.body) board.current?.querySelector<HTMLElement>(`[data-task="${moved.current}"] button`)?.focus();
  });
  useEffect(() => () => store.hold(false), [store]);

  const end = () => {
    setDragged(null);
    setOver(null);
    store.hold(false);
  };
  const move = async (task: Task, to: State) => {
    setTold(t('daily.moved', { name: task.title, column: t(`daily.${to}`) }));
    try {
      await store.move(task.id, to);
    } catch (error) {
      setTold('');
      toast(messageOf(error), 'err');
    }
  };
  const list = (label: string, some: Task[]) => (
    <ul aria-label={label} className="flex flex-col gap-2">
      {some.map((task) => (
        <TaskCard
          key={task.id}
          task={task}
          dragged={task.id === dragged?.id}
          onDrag={() => {
            store.hold(true);
            setDragged(task);
          }}
          onMove={(to) => {
            moved.current = task.id;
            void move(task, to);
          }}
          onEdit={() => onEdit(task)}
        />
      ))}
    </ul>
  );
  const fill = (state: State, mine: Task[]): ReactNode => {
    if (mine.length === 0) return <p className="grid flex-1 place-items-center px-3 py-6 text-center text-caption text-text-muted">{t(`daily.none_${state}`)}</p>;
    if (state !== 'todo') return list(t(`daily.${state}`), mine);
    return GROUPS.map((group) => {
      const some = mine.filter((task) => task.group === group || (group === 'later' && !task.group)); // one that was done a moment ago has no group yet
      return some.length > 0 && (
        <div key={group}>
          <h3 className="mb-1.5 px-0.5 text-caption font-semibold text-text-secondary">{t(`daily.group_${group}`)}</h3>
          {list(t(`daily.group_${group}`), some)}
        </div>
      );
    });
  };
  return (
    <div ref={board} className="@container relative" onDragEnd={end} onBlur={(event) => event.relatedTarget && (moved.current = 0)}>
      <div className="grid items-stretch gap-3 @2xl:grid-cols-3">
        {STATES.map((state) => {
          const mine = tasks.filter((task) => task.state === state);
          const takes = dragged !== null && dragged.state !== state;
          const name = t(state === 'done' ? 'daily.done_today' : `daily.${state}`);
          return (
            <section
              key={state}
              aria-label={`${name} (${mine.length})`}
              onDragOver={(event) => {
                if (!dragged) return; // text or a file from elsewhere
                event.preventDefault();
                event.dataTransfer.dropEffect = 'move';
                setOver(state);
              }}
              onDragLeave={(event) => !event.currentTarget.contains(event.relatedTarget as Node | null) && setOver((now) => (now === state ? null : now))}
              onDrop={(event) => {
                if (!dragged) return;
                event.preventDefault();
                const task = dragged;
                end();
                if (takes) void move(task, state);
              }}
              className={cn('flex min-h-40 min-w-0 flex-col gap-3 rounded-[var(--radius-panel)] border p-2.5 transition-colors', takes && over === state ? 'border-accent bg-accent/10' : 'border-border bg-surface-secondary/60', takes && over !== state && 'border-dashed')}
            >
              <div className="flex min-h-8 items-center gap-1.5 pl-1">
                <h2 className="min-w-0 text-[14px] font-semibold">{name}</h2>
                <span className="flex-1 text-caption tabular-nums text-text-muted" aria-hidden>{mine.length}</span>
                {state === 'todo' && <IconButton size="sm" icon={Plus} label={t('daily.new')} onClick={onNew} />}
              </div>
              {fill(state, mine)}
            </section>
          );
        })}
      </div>
      <p role="status" className="sr-only">{told}</p>
    </div>
  );
}
