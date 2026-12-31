import { ArrowDown } from 'lucide-react';
import type { Token } from 'marked';
import type { ReactNode } from 'react';
import { cn } from '../../lib/class-names';
import { t } from '../../lib/translate';
import { readDiagram, type Box, type Colour } from './diagram';
import { readInline } from './read-markdown';

const LOOK: Record<Colour, readonly [box: string, label: string]> = {
  '': ['border-border bg-surface-tertiary/40', 'bg-surface-tertiary text-text-secondary'],
  green: ['border-success/40 bg-success/10', 'bg-success/15 text-success-text'],
  blue: ['border-info/40 bg-info/10', 'bg-info/15 text-text-primary'],
  yellow: ['border-warning/40 bg-warning/10', 'bg-warning/5 text-warning-text'],
  red: ['border-error/40 bg-error/10', 'bg-error/15 text-text-primary'],
  orange: ['border-accent/40 bg-accent/10', 'bg-accent/15 text-text-primary'],
};

type Draw = (tokens: Token[]) => ReactNode;

/** Steps as boxes with arrows between them. `draw` is how the words of an answer are drawn. */
export function DiagramView({ text, draw, caret }: { text: string; draw: Draw; caret: ReactNode }) {
  const steps = readDiagram(text);
  return (
    <ol aria-label={t('chat.diagram')} className="flex w-[32rem] max-w-full flex-col gap-1.5 rounded-xl border border-border p-3 leading-snug">
      {steps.map((boxes, i) => (
        <li key={i} className="flex flex-col gap-1.5">
          {i > 0 && <ArrowDown className="size-4 self-center text-text-muted" aria-hidden />}
          <div className="grid grid-cols-[repeat(auto-fit,minmax(min(100%,8.5rem),1fr))] gap-2">
            {boxes.map((box, k) => <Step key={k} box={box} draw={draw} />)}
          </div>
        </li>
      ))}
      {caret && <li className="self-center">{caret}</li>}
    </ol>
  );
}

function Step({ box: { name, about, label, colour }, draw }: { box: Box; draw: Draw }) {
  const [box, tag] = LOOK[colour];
  return (
    <div className={cn('flex min-w-0 flex-col items-center justify-center gap-1 rounded-lg border px-3 py-2.5 text-center', box)}>
      {/* Where some words are bold the others are not, or they would not stand out. */}
      <span className={name.includes('**') ? undefined : 'font-semibold'}>{draw(readInline(name))}</span>
      {about && <span className="text-[13px] text-text-secondary">{draw(readInline(about))}</span>}
      {label && <span className={cn('rounded-full px-2.5 py-0.5 text-[12px] font-medium', tag)}>{label}</span>}
    </div>
  );
}
