import type { LucideIcon } from 'lucide-react';
import { Trash2 } from 'lucide-react';
import { useState, type ReactElement } from 'react';
import { t } from '../lib/translate';
import { Button } from './button';
import { Card } from './card';
import { ClearAll } from './clear-all';
import { IconButton } from './icon-button';
import { LONG_LIST } from './long-list';

const FEW = 3;

type ListProps = {
  title: string;
  icon?: LucideIcon;
  rows: ReactElement[];
  /** How many of them can go; work that is not over stays. */
  count?: number;
  onClear: () => Promise<void>;
};

/** What was done before, the newest first: a few of them, and all when asked for. Nothing is shown before the first one. */
export function EarlierList({ title, icon, rows, count = rows.length, onClear }: ListProps) {
  const [all, setAll] = useState(false);
  if (rows.length === 0) return null;
  return (
    <Card title={title} icon={icon} actions={<ClearAll count={count} onClear={onClear} />}>
      <ul className={all ? LONG_LIST : undefined}>{all ? rows : rows.slice(0, FEW)}</ul>
      {!all && rows.length > FEW && <Button size="sm" variant="ghost" className="mt-2" onClick={() => setAll(true)}>{t('earlier.see_all', { n: String(rows.length) })}</Button>}
    </Card>
  );
}

type RowProps = {
  icon: LucideIcon;
  title: string;
  facts: (string | false | undefined)[];
  openLabel: string;
  removeLabel: string;
  onOpen: () => void;
  /** Missing while it is in work. */
  onRemove?: () => void;
  busy: boolean;
  /** Why it cannot be opened now. */
  closed?: string;
};

/** One piece of earlier work that can be opened or deleted. */
export function EarlierRow({ icon: Icon, title, facts, openLabel, removeLabel, onOpen, onRemove, busy, closed }: RowProps) {
  return (
    <li className="flex min-w-0 items-center gap-3 border-t border-border py-2.5 first:border-t-0 first:pt-0 last:pb-0">
      <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-surface-tertiary text-text-secondary"><Icon className="size-3.5" aria-hidden /></span>
      <div className="min-w-0 flex-1">
        <b className="block truncate font-semibold" title={title}>{title}</b>
        <span className="block text-caption text-text-muted">{facts.filter(Boolean).join(' · ')}</span>
      </div>
      <Button size="sm" aria-label={openLabel} data-tip={closed} disabled={busy || !!closed} onClick={onOpen}>{t('flow.open')}</Button>
      {onRemove && <IconButton size="sm" icon={Trash2} label={removeLabel} disabled={busy} onClick={onRemove} />}
    </li>
  );
}
