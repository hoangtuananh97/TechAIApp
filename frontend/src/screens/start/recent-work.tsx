import { History, ImagePlus, Images, Trash2 } from 'lucide-react';
import { useState, type ReactElement } from 'react';
import type { Drawing } from '../../api/localai/internal/fashion';
import { Button } from '../../components/button';
import { Card } from '../../components/card';
import { ClearAll } from '../../components/clear-all';
import { IconButton } from '../../components/icon-button';
import { formatMoment } from '../../lib/format';
import { t } from '../../lib/translate';
import { useRemoveOrder } from '../pictures/older-orders';
import { usePictures, usePicturesStore } from '../pictures/pictures-context';
import { isMade, ordersOf, type Work } from '../pictures/pictures-store';
import { RecordingRow } from '../transcribe/recording-row';
import { useTranscripts, useTranscriptsStore } from '../transcribe/transcripts-context';
import { DocumentRow } from '../translate/document-row';
import { useDocuments, useDocumentStore } from '../translate/translate-context';
import { RunRow } from '../workflows/earlier-runs';
import { LONG_LIST } from '../workflows/long-list';
import { useWorkflows, useWorkflowsStore } from '../workflows/workflows-context';
import type { WorkflowsView } from '../workflows/workflows-view';
import { isUnfinished } from './unfinished';

const FEW = 3;
const WORKS = ['make', 'edit'] as const;

type Props = { onWorkflow: (view: WorkflowsView) => void; onTranscribe: () => void; onPictures: (work: Work) => void };

/** What was done with all features, the newest first. Chats have their own list in the sidebar, and work that is not over stands above. */
export function RecentWork({ onWorkflow, onTranscribe, onPictures }: Props) {
  const [all, setAll] = useState(false);
  const list = useWorkflows((state) => state.list);
  const runs = useWorkflows((state) => state.runs);
  const documents = useDocuments((state) => state.list);
  const recordings = useTranscripts((state) => state.list);
  const pictures = usePictures();
  const workflowsStore = useWorkflowsStore();
  const documentStore = useDocumentStore();
  const transcriptsStore = useTranscriptsStore();
  const picturesStore = usePicturesStore();
  const rows: { at: number; row: ReactElement; remove: () => Promise<unknown> }[] = [];
  if (list.status === 'ready') {
    for (const { id: workflow, name } of list.data)
      for (const run of runs[workflow] ?? [])
        if (!isUnfinished(run.state)) rows.push({ at: Date.parse(run.created_at), row: <RunRow key={run.id} run={run} name={name} onOpen={(to) => onWorkflow({ name: 'use', id: workflow, run: to })} />, remove: () => workflowsStore.removeRun(workflow, run.id) });
  }
  if (documents.status === 'ready') for (const item of documents.data) if (!isUnfinished(item.state)) rows.push({ at: Date.parse(item.created_at), row: <DocumentRow key={item.id} item={item} kind={t('job.document')} />, remove: () => documentStore.remove(item.id) });
  if (recordings.status === 'ready') for (const item of recordings.data) if (!isUnfinished(item.state)) rows.push({ at: item.created_at, row: <RecordingRow key={item.id} item={item} kind={t('job.transcribe')} onShown={onTranscribe} />, remove: () => transcriptsStore.remove(item.id) });
  for (const work of WORKS) for (const order of ordersOf(pictures, work).filter(isMade)) rows.push({ at: madeAt(order), row: <OrderRow key={order[0]?.batch} work={work} order={order} onOpen={() => onPictures(work)} />, remove: () => picturesStore.remove(order) });
  if (rows.length === 0) return null;
  rows.sort((a, b) => b.at - a.at);
  const clear = async () => {
    for (const { remove } of rows) await remove();
  };
  return (
    <Card title={t('start.recent')} icon={History} actions={<ClearAll count={rows.length} onClear={clear} />}>
      <ul className={all ? LONG_LIST : undefined}>{(all ? rows : rows.slice(0, FEW)).map(({ row }) => row)}</ul>
      {!all && rows.length > FEW && <Button size="sm" variant="ghost" className="mt-2" onClick={() => setAll(true)}>{t('start.recent_all', { n: String(rows.length) })}</Button>}
    </Card>
  );
}

/** In milliseconds; pictures are counted finer. */
const madeAt = (order: Drawing[]) => (order[0]?.created_at ?? 0) / 1000;

function OrderRow({ work, order, onOpen }: { work: Work; order: Drawing[]; onOpen: () => void }) {
  const store = usePicturesStore();
  const { busy, remove } = useRemoveOrder();
  const { words = '' } = order[0] ?? {};
  const Icon = work === 'make' ? ImagePlus : Images;
  const open = () => {
    store.show(work, order);
    onOpen();
  };
  return (
    <li className="flex min-w-0 items-center gap-3 border-t border-border py-2.5 first:border-t-0 first:pt-0 last:pb-0">
      <span className="grid size-7 shrink-0 place-items-center rounded-lg bg-surface-tertiary text-text-secondary"><Icon className="size-3.5" aria-hidden /></span>
      <div className="min-w-0 flex-1">
        <b className="block truncate font-semibold" title={words}>{words}</b>
        <span className="block text-caption text-text-muted">{[t(work === 'make' ? 'job.make_image' : 'job.edit_image'), formatMoment(new Date(madeAt(order)).toISOString())].join(' · ')}</span>
      </div>
      <Button size="sm" aria-label={t('transcript.open_of', { name: words })} onClick={open}>{t('flow.open')}</Button>
      <IconButton size="sm" icon={Trash2} label={t('picture.remove_these', { words })} disabled={busy} onClick={() => void remove(order)} />
    </li>
  );
}
