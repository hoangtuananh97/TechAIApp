import { ChevronRight, Images } from 'lucide-react';
import { useState } from 'react';
import type { FileRef, RunView } from '../../api/localai/internal/flow';
import { Button } from '../../components/button';
import { Card } from '../../components/card';
import { FileThumb, isPicture } from '../../components/file-thumb';
import { cn, FOCUS } from '../../lib/class-names';
import { formatCount } from '../../lib/count-letters';
import { t } from '../../lib/translate';
import type { Graph } from './graph';
import { LONG_LIST } from '../../components/long-list';
import { PictureTile } from './picture-tile';
import { readFiles } from './run-files';

/** So many photos are added at a time. Each starts a process that makes it small. */
const STEP = 20;

/** The photos a run has read, to compare them with what came out. A click shows one large. */
export function RunPhotos({ graph, view }: { graph: Graph; view: RunView }) {
  const [drawn, setDrawn] = useState(STEP);
  const [open, setOpen] = useState<number | null>(null);
  const photos = readFiles(graph, view).flatMap(({ files }) => files.filter(({ name }) => isPicture(name)));
  if (photos.length === 0) return null;
  const more = Math.min(STEP, photos.length - drawn);
  return (
    <Card title={t('reader.photos', { n: formatCount(photos.length) })} icon={Images}>
      <div className={LONG_LIST}>
        <ul className="flex flex-col gap-2">
          {photos.slice(0, drawn).map((file, i) => <Photo key={i} file={file} open={open === i} onToggle={() => setOpen(open === i ? null : i)} />)}
        </ul>
        {more > 0 && <div className="mt-2"><Button size="sm" variant="ghost" onClick={() => setDrawn(drawn + STEP)}>{t('flow.see_more', { n: formatCount(more) })}</Button></div>}
      </div>
    </Card>
  );
}

function Photo({ file, open, onToggle }: { file: FileRef; open: boolean; onToggle: () => void }) {
  return (
    <li className="min-w-0 rounded-xl border border-border">
      <button type="button" aria-expanded={open} onClick={onToggle} className={cn('flex w-full min-w-0 cursor-pointer items-center gap-3 rounded-xl px-3 py-2.5 text-left', FOCUS)}>
        <FileThumb file={file} />
        <b className="min-w-0 flex-1 font-semibold [overflow-wrap:anywhere]">{file.name}</b>
        <ChevronRight className={cn('size-3.5 shrink-0 text-text-secondary transition-transform duration-200 motion-reduce:transition-none', open && 'rotate-90')} aria-hidden />
      </button>
      {open && <div className="mx-auto max-w-lg px-3 pb-3"><PictureTile file={file} /></div>}
    </li>
  );
}
