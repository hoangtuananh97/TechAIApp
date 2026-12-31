// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
import { useState } from 'react';
import { Button } from '../../components/button';
import { cn, FOCUS } from '../../lib/class-names';
import { t } from '../../lib/translate';
import { formatCount } from '../../lib/count-letters';
import { readTable, tellCell } from './value-parts';

const STEP = 50;
const MOST_COLUMNS = 40;
/** With more columns than this, a table takes the width of the window where it can. */
const NARROW = 5;

/** A date, a code, a name: broken in two it is hard to read. A longer text gets a wide column. */
const SHORT = 24;
const isShort = (cell: unknown) => typeof cell === 'string' && cell.length <= SHORT;
const isLong = (cell: unknown) => typeof cell === 'string' && cell.length > SHORT;

export function TableView({ data }: { data: unknown }) {
  const [most, setMost] = useState(STEP);
  const table = readTable(data);
  if (!table) return null;
  const columns = table.columns.slice(0, MOST_COLUMNS);
  const rows = table.rows.slice(0, most);
  const widths = columns.map((_, x) => (rows.some((row) => isLong(row[x])) ? 'min-w-60' : 'min-w-24'));
  return (
    <div data-wide={columns.length > NARROW || undefined} className="min-w-0">
      <div data-may-scroll tabIndex={0} role="region" aria-label={t('flow.kind_table')} className={cn('max-h-[420px] overflow-auto rounded-xl border border-border', FOCUS)}>
        <table className="w-full border-collapse text-left text-[13px]">
          <thead className="sticky top-0 bg-surface-popover">
            <tr>{columns.map((name, i) => <th key={i} scope="col" className={cn('max-w-80 border-b border-border px-3 py-2 align-top font-semibold', widths[i])}>{name}</th>)}</tr>
          </thead>
          <tbody>
            {rows.map((row, i) => (
              <tr key={i} className="border-t border-border first:border-t-0">
                {columns.map((_, x) => <td key={x} className={cn('max-w-80 px-3 py-2 align-top [overflow-wrap:anywhere]', typeof row[x] === 'number' ? 'whitespace-nowrap text-right tabular-nums' : isShort(row[x]) && 'whitespace-nowrap')}>{tellCell(row[x])}</td>)}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      <div className="mt-2 flex items-center gap-3 text-caption text-text-muted">
        <span>{t('flow.table_size', { rows: formatCount(table.rows.length), columns: formatCount(table.columns.length) })}</span>
        {table.rows.length > most && <Button size="sm" variant="ghost" onClick={() => setMost(most + STEP * 4)}>{t('flow.see_more', { n: formatCount(table.rows.length - most) })}</Button>}
      </div>
    </div>
  );
}
