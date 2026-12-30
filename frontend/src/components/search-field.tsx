import { Search, X } from 'lucide-react';
import { useRef } from 'react';
import { cn, FOCUS } from '../lib/class-names';
import { t } from '../lib/translate';
import { IconButton } from './icon-button';

type Props = { label: string; value: string; onChange: (value: string) => void };

/** Narrows what stands below it while the person types. Escape empties it. */
export function SearchField({ label, value, onChange }: Props) {
  const field = useRef<HTMLInputElement>(null);
  const clear = () => {
    onChange('');
    field.current?.focus();
  };
  return (
    <div className="relative">
      <Search className="pointer-events-none absolute left-3 top-3 size-4 text-text-muted" aria-hidden />
      <input
        ref={field}
        value={value}
        aria-label={label}
        placeholder={label}
        autoComplete="off"
        spellCheck={false}
        onChange={(event) => onChange(event.target.value)}
        onKeyDown={(event) => event.key === 'Escape' && !event.nativeEvent.isComposing && clear()}
        className={cn('h-10 w-full rounded-[var(--radius-control)] border border-border bg-surface-primary pl-9 pr-10 text-body placeholder:text-text-muted', FOCUS)}
      />
      {value && <span className="absolute inset-y-0 right-1 grid place-items-center"><IconButton size="sm" icon={X} label={t('search.clear')} onClick={clear} /></span>}
    </div>
  );
}

/** Stands where the results would be. */
export const NothingFound = ({ query }: { query: string }) => <p role="status" className="py-6 text-center text-[13.5px] text-text-secondary [overflow-wrap:anywhere]">{t('search.none', { query: query.trim() })}</p>;
