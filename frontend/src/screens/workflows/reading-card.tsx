// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
import { Eye } from 'lucide-react';
import type { RunView } from '../../api/localai/internal/flow';
import { Card } from '../../components/card';
import { FileThumb, isPicture } from '../../components/file-thumb';
import { Note } from '../../components/note';
import { t } from '../../lib/translate';
import { readFiles } from './run-files';
import { kindOfNode, type Graph } from './graph';
import { hasOutput } from './run-look';

/** The photo that is being read, and afterwards a word of care about what came out of photos. */
export function ReadingCard({ graph, view }: { graph: Graph; view: RunView }) {
  const readers = readFiles(graph, view);
  for (const { node, files } of readers) {
    const state = view.nodes.find((one) => one.node === node);
    const file = files[(state?.done ?? 0) + (state?.failed ?? 0)];
    if (state?.state !== 'running' || !file || !isPicture(file.name)) continue;
    return (
      <Card title={t('reader.now')}>
        <div className="flex items-center gap-4">
          <div className="relative grid h-40 w-32 shrink-0 place-items-center overflow-hidden rounded-lg border border-border">
            <FileThumb key={file.id} file={file} large />
            <i className="absolute inset-x-0 top-0 h-1/3 animate-scan bg-gradient-to-b from-transparent via-accent/45 to-transparent" aria-hidden />
          </div>
          <div className="min-w-0 flex-1 text-[13px]">
            <b className="block text-[14px] font-semibold [overflow-wrap:anywhere]">{file.name}</b>
            <p className="mt-1 text-text-secondary">{t('reader.now_text')}</p>
          </div>
        </div>
      </Card>
    );
  }
  const photos = readers.filter(({ node }) => hasOutput(view.nodes.find((one) => one.node === node)?.state)).flatMap(({ files }) => files.filter(({ name }) => isPicture(name))).length;
  if (view.state !== 'done' || photos === 0) return null;
  const cards = graph.nodes.some(({ type }) => kindOfNode(type) === 'id.read');
  return (
    <Note tone="warn" icon={Eye} title={t('reader.read', { n: String(photos) })}>
      {cards ? <><p>{t('reader.check_cards')}</p><p className="mt-1">{t('reader.keep_cards')}</p></> : t('reader.check')}
    </Note>
  );
}
