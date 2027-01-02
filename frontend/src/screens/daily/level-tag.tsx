import { Check, ChevronDown, ChevronUp, CircleAlert, Minus, type LucideIcon } from 'lucide-react';
import { useRef, useState } from 'react';
import { MenuList, type MenuItem } from '../../components/menu';
import { cn, FOCUS } from '../../lib/class-names';
import { t } from '../../lib/translate';
import { LEVELS, type Level } from './daily-store';

const LOOK: Record<Level, { icon: LucideIcon; tone: string }> = {
  urgent: { icon: CircleAlert, tone: 'border-error/45 text-error' },
  high: { icon: ChevronUp, tone: 'border-warning/45 text-warning-text' },
  normal: { icon: Minus, tone: 'border-border text-text-secondary' },
  low: { icon: ChevronDown, tone: 'border-border text-text-muted' },
};

export const asLevel = (level: string): Level => LEVELS.find((one) => one === level) ?? 'normal';
export const levelName = (level: Level) => t(`daily.level_${level}`);
export const levelItems = (level: Level, onRank: (level: Level) => void): MenuItem[] =>
  LEVELS.map((one) => ({ label: levelName(one), icon: Check, checked: one === level, onSelect: () => one !== level && onRank(one) }));

/** A priority above the usual, only to be read. */
export function LevelMark({ level }: { level: Level }) {
  const { icon: Icon, tone } = LOOK[level];
  if (level !== 'urgent' && level !== 'high') return null;
  return <span className={cn('inline-flex h-6 shrink-0 items-center gap-1 rounded-full border bg-surface-primary px-2 text-caption font-medium', tone)}><Icon className="size-3 shrink-0" aria-hidden />{levelName(level)}</span>;
}

/** The priority of a task, and the way to change it. The usual one is only read out, so that the others stand out. */
export function LevelTag({ level, onRank }: { level: Level; onRank: (level: Level) => void }) {
  const [open, setOpen] = useState(false);
  const trigger = useRef<HTMLButtonElement>(null);
  const name = t('daily.level_is', { level: levelName(level) });
  if (level === 'normal') return <span className="sr-only">{name}</span>;
  const { icon: Icon, tone } = LOOK[level];
  return (
    <>
      <button
        ref={trigger}
        type="button"
        aria-label={name}
        aria-haspopup="menu"
        aria-expanded={open}
        data-tip={t('daily.level_change')}
        onClick={() => setOpen(!open)}
        className={cn('inline-flex h-6 shrink-0 cursor-pointer items-center gap-1 rounded-full border bg-surface-primary px-2 text-caption font-medium hover:bg-surface-tertiary', tone, FOCUS)}
      >
        <Icon className="size-3 shrink-0" aria-hidden />
        {levelName(level)}
      </button>
      {open && (
        <MenuList
          label={t('daily.level')}
          trigger={trigger}
          items={levelItems(level, onRank)}
          onClose={(returnFocus) => {
            setOpen(false);
            if (returnFocus) trigger.current?.focus();
          }}
        />
      )}
    </>
  );
}
