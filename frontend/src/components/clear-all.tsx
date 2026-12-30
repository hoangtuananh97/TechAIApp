import { Trash2 } from 'lucide-react';
import { t } from '../lib/translate';
import { useAction } from '../lib/use-action';
import { Button } from './button';
import { useConfirm } from './confirm-dialog';

/** Deletes a whole list of earlier work. For a single thing its own button is enough. */
export function ClearAll({ count, onClear }: { count: number; onClear: () => Promise<void> }) {
  const confirm = useConfirm();
  const { busy, run } = useAction();
  if (count < 2) return null;
  const clear = async () => {
    if (await confirm({ title: t('clear.title', { n: String(count) }), text: t('clear.text'), confirmLabel: t('clear.all'), danger: true })) await run(onClear, t('clear.done'));
  };
  return <Button size="sm" variant="ghost" icon={Trash2} loading={busy} onClick={() => void clear()}>{t('clear.all')}</Button>;
}
