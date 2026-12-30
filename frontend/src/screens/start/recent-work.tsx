import { History, ImagePlus, Images } from 'lucide-react';
import type { ReactElement } from 'react';
import type { Drawing } from '../../api/localai/internal/fashion';
import { EarlierList, EarlierRow } from '../../components/earlier-list';
import { formatMoment } from '../../lib/format';
import { t } from '../../lib/translate';
import { AskedRow } from '../knowledge/asked-row';
import { useKnowledge, useKnowledgeStore } from '../knowledge/knowledge-context';
import { useRemoveOrder } from '../pictures/older-orders';
import { usePictures, usePicturesStore } from '../pictures/pictures-context';
import { isMade, ordersOf, type Work } from '../pictures/pictures-store';
import { useReportsStore } from '../reports/reports-context';
import { SeenRow, useSeen } from '../reports/seen-row';
import { ReadingRow } from '../speak/reading-row';
import { useSpeak, useSpeakStore } from '../speak/speak-context';
import { RecordingRow } from '../transcribe/recording-row';
import { useTranscripts, useTranscriptsStore } from '../transcribe/transcripts-context';
import { DocumentRow } from '../translate/document-row';
import { KeptTextRow } from '../translate/kept-texts';
import { useDocuments, useDocumentStore, useKeptTexts, useTextStore } from '../translate/translate-context';
import { RunRow } from '../workflows/earlier-runs';
import { useWorkflows, useWorkflowsStore } from '../workflows/workflows-context';
import type { WorkflowsView } from '../workflows/workflows-view';
import { isUnfinished } from './unfinished';

const WORKS = ['make', 'edit'] as const;

type Props = { onWorkflow: (view: WorkflowsView) => void; onTranscribe: () => void; onPictures: (work: Work) => void; onText: () => void; onSet: (set: string) => void; onSpeak: () => void; onReport: () => void };

/** What was done with all features, the newest first. Chats have their own list in the sidebar, and work that is not over stands above. */
export function RecentWork({ onWorkflow, onTranscribe, onPictures, onText, onSet, onSpeak, onReport }: Props) {
  const list = useWorkflows((state) => state.list);
  const runs = useWorkflows((state) => state.runs);
  const documents = useDocuments((state) => state.list);
  const recordings = useTranscripts((state) => state.list);
  const pictures = usePictures();
  const texts = useKeptTexts();
  const sets = useKnowledge((state) => state.list);
  const workflowsStore = useWorkflowsStore();
  const documentStore = useDocumentStore();
  const transcriptsStore = useTranscriptsStore();
  const picturesStore = usePicturesStore();
  const textStore = useTextStore();
  const knowledgeStore = useKnowledgeStore();
  const readings = useSpeak().list;
  const speakStore = useSpeakStore();
  const reports = useSeen();
  const reportsStore = useReportsStore();
  const rows: { at: number; row: ReactElement; remove: () => Promise<unknown> }[] = [];
  if (list.status === 'ready') {
    for (const { id: workflow, name } of list.data)
      for (const run of runs[workflow] ?? [])
        if (!isUnfinished(run.state)) rows.push({ at: Date.parse(run.created_at), row: <RunRow key={run.id} run={run} name={name} onOpen={(to) => onWorkflow({ name: 'use', id: workflow, run: to })} />, remove: () => workflowsStore.removeRun(workflow, run.id) });
  }
  if (documents.status === 'ready') for (const item of documents.data) if (!isUnfinished(item.state)) rows.push({ at: Date.parse(item.created_at), row: <DocumentRow key={item.id} item={item} kind={t('job.document')} />, remove: () => documentStore.remove(item.id) });
  if (recordings.status === 'ready') for (const item of recordings.data) if (!isUnfinished(item.state)) rows.push({ at: item.created_at, row: <RecordingRow key={item.id} item={item} kind={t('job.transcribe')} onShown={onTranscribe} />, remove: () => transcriptsStore.remove(item.id) });
  for (const work of WORKS) for (const order of ordersOf(pictures, work).filter(isMade)) rows.push({ at: madeAt(order), row: <OrderRow key={order[0]?.batch} work={work} order={order} onOpen={() => onPictures(work)} />, remove: () => picturesStore.remove(order) });
  for (const item of texts) rows.push({ at: Date.parse(item.created_at), row: <KeptTextRow key={item.id} item={item} kind={t('job.text')} onShown={onText} />, remove: () => textStore.remove(item.id) });
  for (const item of readings) if (!isUnfinished(item.state)) rows.push({ at: Date.parse(item.created_at), row: <ReadingRow key={item.id} item={item} kind={t('job.voice')} onShown={onSpeak} />, remove: () => speakStore.remove(item.id) });
  for (const item of reports) rows.push({ at: Date.parse(item.seen_at), row: <SeenRow key={item.id} item={item} kind={t('nav.reports')} onShown={onReport} />, remove: () => reportsStore.forget([item.id]) });
  if (sets.status === 'ready') for (const set of sets.data) if (set.asked > 0) rows.push({ at: Date.parse(set.asked_at ?? ''), row: <AskedRow key={set.id} set={set} onOpen={() => onSet(set.id)} />, remove: () => knowledgeStore.forgetAll(set.id) });
  rows.sort((a, b) => b.at - a.at);
  const clear = async () => {
    for (const { remove } of rows) await remove();
  };
  return <EarlierList title={t('start.recent')} icon={History} rows={rows.map(({ row }) => row)} onClear={clear} />;
}

/** In milliseconds; pictures are counted finer. */
const madeAt = (order: Drawing[]) => (order[0]?.created_at ?? 0) / 1000;

function OrderRow({ work, order, onOpen }: { work: Work; order: Drawing[]; onOpen: () => void }) {
  const store = usePicturesStore();
  const { busy, remove } = useRemoveOrder();
  const { words = '' } = order[0] ?? {};
  const open = () => {
    store.show(work, order);
    onOpen();
  };
  return (
    <EarlierRow
      icon={work === 'make' ? ImagePlus : Images}
      title={words}
      facts={[t(work === 'make' ? 'job.make_image' : 'job.edit_image'), formatMoment(new Date(madeAt(order)).toISOString())]}
      openLabel={t('transcript.open_of', { name: words })}
      removeLabel={t('picture.remove_these', { words })}
      busy={busy}
      onOpen={open}
      onRemove={() => void remove(order)}
    />
  );
}
