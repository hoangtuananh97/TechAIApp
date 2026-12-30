import { Volume2 } from 'lucide-react';
import type { Kept } from '../../api/localai/internal/speak';
import { useConfirm } from '../../components/confirm-dialog';
import { EarlierList, EarlierRow } from '../../components/earlier-list';
import { formatDuration, formatMoment } from '../../lib/format';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useSpeak, useSpeakStore } from './speak-context';

/** What was read aloud before. */
export function Readings() {
  const store = useSpeakStore();
  const { list } = useSpeak();
  const over = list.filter(({ state }) => state !== 'running').map(({ id }) => id);
  return <EarlierList title={t('speak.earlier')} rows={list.map((item) => <ReadingRow key={item.id} item={item} />)} count={over.length} onClear={() => store.removeAll(over)} />;
}

/** `kind`: what was done, in a list with other work. */
export function ReadingRow({ item, kind, onShown }: { item: Kept; kind?: string; onShown?: () => void }) {
  const { id, title: name, voice, state, ms, created_at } = item;
  const store = useSpeakStore();
  const confirm = useConfirm();
  const { busy, run } = useAction();
  const open = () => void run(async () => {
    await store.open(id);
    onShown?.();
  });
  const remove = async () => {
    if (await confirm({ title: t('speak.remove_title'), text: t('speak.remove_text'), confirmLabel: t('flow.delete'), danger: true })) await run(() => store.remove(id));
  };
  return (
    <EarlierRow
      icon={Volume2}
      title={name}
      facts={[kind, voice, ms >= 1000 && formatDuration(ms / 1000), formatMoment(created_at), tellState(item)]}
      openLabel={t('speak.open_of', { name })}
      removeLabel={t('speak.remove_of', { name })}
      busy={busy}
      onOpen={open}
      onRemove={state === 'running' ? undefined : () => void remove()}
    />
  );
}

function tellState({ state, code, read, lines }: Kept): string {
  if (state === 'running') return t('speak.now');
  if (code === 'cleared') return t('speak.cleared_short');
  if (state !== 'done') return t('speak.read_part', { n: String(read), total: String(lines) });
  return '';
}
