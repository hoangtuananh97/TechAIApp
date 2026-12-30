import { ChartColumn } from 'lucide-react';
import { useEffect } from 'react';
import { useConfirm } from '../../components/confirm-dialog';
import { EarlierList, EarlierRow } from '../../components/earlier-list';
import { formatMoment } from '../../lib/format';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import type { Seen } from './report-api';
import { useReports, useReportsStore } from './reports-context';

/** The list, read anew whenever a page with it opens. */
export function useSeen(): Seen[] {
  const { loadSeen } = useReportsStore();
  useEffect(() => void loadSeen(), [loadSeen]);
  return useReports((state) => state.seen);
}

/** The reports that were looked at before. */
export function SeenReports() {
  const store = useReportsStore();
  const seen = useSeen();
  return <EarlierList title={t('report.seen')} rows={seen.map((item) => <SeenRow key={item.id} item={item} />)} count={seen.length} onClear={() => store.forget(seen.map(({ id }) => id))} />;
}

/** `kind`: what was done, in a list with other work. */
export function SeenRow({ item, kind, onShown }: { item: Seen; kind?: string; onShown?: () => void }) {
  const { id, template, file, gone, seen_at } = item;
  const store = useReportsStore();
  const confirm = useConfirm();
  const { busy, run } = useAction();
  const name = `${template} · ${file}`;
  const open = () => void run(async () => {
    if (!(await store.openSeen(id))) {
      if (!(await confirm({ title: t('report.moved_title'), text: t('report.moved_text', { name: file }), confirmLabel: t('report.moved_find') }))) return;
      if (!(await store.findSeen(id))) return;
    }
    onShown?.();
  });
  const remove = async () => {
    if (await confirm({ title: t('report.seen_remove_title'), text: t('report.seen_remove_text'), confirmLabel: t('flow.delete'), danger: true })) await run(() => store.forget([id]));
  };
  return (
    <EarlierRow
      icon={ChartColumn}
      title={template}
      facts={[kind, file, formatMoment(seen_at), gone && t('report.seen_gone')]}
      openLabel={t('report.seen_open', { name })}
      removeLabel={t('report.seen_remove', { name })}
      busy={busy}
      closed={gone ? t('report.seen_gone') : undefined}
      onOpen={open}
      onRemove={() => void remove()}
    />
  );
}
