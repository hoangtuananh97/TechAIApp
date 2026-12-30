import { Activity, Clapperboard, Shirt } from 'lucide-react';
import { Button } from '../../components/button';
import { Card } from '../../components/card';
import { ListRow } from '../../components/list-row';
import { t } from '../../lib/translate';
import { useFashion } from '../fashion/fashion-context';
import { clipsOf, isWaiting, looksOf } from '../fashion/fashion-store';
import { ReadingRow } from '../speak/reading-row';
import { useSpeak } from '../speak/speak-context';
import { RecordingRow } from '../transcribe/recording-row';
import { useTranscripts } from '../transcribe/transcripts-context';
import { DocumentRow } from '../translate/document-row';
import { useDocuments } from '../translate/translate-context';
import { WorkflowRuns } from '../workflows/workflow-runs';
import { useWorkflows } from '../workflows/workflows-context';
import type { WorkflowsView } from '../workflows/workflows-view';

/** States of all kinds of work that is not over. A run that waits for an answer is one of them. */
const UNFINISHED = ['running', 'queued', 'paused', 'interrupted', 'waiting_confirm'];
export const isUnfinished = (state: string) => UNFINISHED.includes(state);

type Props = { onWorkflow: (view: WorkflowsView) => void; onTranscribe: () => void; onFashion: () => void; onSpeak: () => void };

/** What the app works on, or was stopped at. */
export function Unfinished({ onWorkflow, onTranscribe, onFashion, onSpeak }: Props) {
  const looks = useFashion(looksOf);
  const dressing = looks.some(isWaiting);
  const clips = useFashion(clipsOf);
  const filming = clips.some(isWaiting);
  const list = useDocuments((state) => state.list);
  const sounds = useTranscripts((state) => state.list);
  const items = list.status === 'ready' ? list.data.filter(({ state }) => isUnfinished(state)) : [];
  const recordings = sounds.status === 'ready' ? sounds.data.filter(({ state }) => isUnfinished(state)) : [];
  const flows = useWorkflows((state) => state.runs);
  const working = Object.values(flows).flat().filter(({ state }) => isUnfinished(state));
  const readings = useSpeak().list.filter(({ state }) => isUnfinished(state));
  if (items.length + recordings.length + working.length + readings.length === 0 && !dressing && !filming) return null;
  return (
    <Card title={t('start.unfinished')} icon={Activity}>
      <ul>
        {dressing && (
          <li>
            <ListRow icon={Shirt} tone="info" title={t('fashion.unfinished')} detail={t('fashion.made', { n: String(looks.filter(({ picture }) => picture).length), total: String(looks.length) })}>
              <Button size="sm" onClick={onFashion}>{t('fashion.unfinished_open')}</Button>
            </ListRow>
          </li>
        )}
        {filming && (
          <li>
            <ListRow icon={Clapperboard} tone="info" title={t('fashion.film_unfinished')} detail={t('fashion.film_left', { n: String(clips.filter(isWaiting).length) })}>
              <Button size="sm" onClick={onFashion}>{t('fashion.unfinished_open')}</Button>
            </ListRow>
          </li>
        )}
        <WorkflowRuns runs={working} onOpen={(id, run) => onWorkflow({ name: 'use', id, run })} />
        {readings.map((item) => <ReadingRow key={item.id} item={item} kind={t('job.voice')} onShown={onSpeak} />)}
        {recordings.map((item) => <RecordingRow key={item.id} item={item} onShown={onTranscribe} />)}
        {items.map((item) => <DocumentRow key={item.id} item={item} />)}
      </ul>
    </Card>
  );
}
