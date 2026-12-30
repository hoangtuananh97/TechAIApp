import { Info, TriangleAlert } from 'lucide-react';
import { Note } from '../../components/note';
import { ProgressBar } from '../../components/progress-bar';
import { t } from '../../lib/translate';
import { useKnowledge } from './knowledge-context';

/** What part of the documents is not found by its meaning yet, and why. Nothing when all of them are. */
export function MeaningProgress({ pieces, ready }: { pieces: number; ready: number }) {
  const meaning = useKnowledge((state) => state.meaning);
  if (!meaning?.model || ready >= pieces) return null;
  if (meaning.working) {
    const percent = Math.floor((ready / pieces) * 100);
    return (
      <div className="flex flex-col gap-2 rounded-xl border border-border px-3.5 py-3">
        <div className="flex items-baseline gap-3 text-[13px]">
          <b className="min-w-0 flex-1 font-semibold">{t('meaning.preparing')}</b>
          <span className="shrink-0 tabular-nums">{percent}%</span>
        </div>
        <ProgressBar label={t('meaning.preparing')} percent={percent} />
        <p className="text-caption text-text-secondary">{t('meaning.preparing_text')}</p>
      </div>
    );
  }
  if (meaning.failed) return <Note tone="warn" icon={TriangleAlert} title={t('meaning.failed')}>{t('meaning.failed_text')}</Note>;
  if (meaning.full) return <Note tone="muted" icon={Info} title={t('meaning.full')}>{t('meaning.full_text')}</Note>;
  return null;
}
