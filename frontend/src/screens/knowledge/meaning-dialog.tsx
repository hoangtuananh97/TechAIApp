import { Check, Download, HardDrive, Info, SlidersHorizontal, Sparkles, TextSearch } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import type { Model } from '../../api/localai/internal/models';
import { Button } from '../../components/button';
import { Dialog } from '../../components/dialog';
import { Fold } from '../../components/fold';
import { Note } from '../../components/note';
import { Pill } from '../../components/pill';
import { RadioGroup } from '../../components/radio-group';
import { cn } from '../../lib/class-names';
import { formatBytes } from '../../lib/format';
import { useSettings } from '../../lib/settings-context';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { DownloadPanel } from '../models/download-panel';
import { ModelActions } from '../models/model-actions';
import { ModelLogo } from '../models/model-logo';
import { useModels, useModelsStore } from '../models/models-context';
import { progressOf } from '../models/models-store';
import { useKnowledge, useKnowledgeStore } from './knowledge-context';
import { MeaningProgress } from './meaning-progress';

const NONE: Model[] = [];
type Way = 'words' | 'both';

/** How documents are searched: by their words, or also by what they mean. The second way needs a small model. */
export function MeaningDialog({ onClose }: { onClose: () => void }) {
  const knowledge = useKnowledgeStore();
  const store = useModelsStore();
  const { save } = useSettings();
  const meaning = useKnowledge((state) => state.meaning);
  const view = useModels((state) => state.view);
  const all = view.status === 'ready' ? view.data.models : NONE;
  const models = all.filter(({ roles }) => roles.includes('embed'));
  const used = models.find(({ used_for }) => used_for.includes('embed'));
  const moving = useModels((state) => models.some((model) => progressOf(state, model) !== null));
  const [picked, setPicked] = useState<Way | null>(null);
  const way = picked ?? (meaning?.on && (used || moving) ? 'both' : 'words');
  const first = useRef<HTMLButtonElement>(null);
  useEffect(() => void store.load(), [store]);

  const choose = (next: Way) => {
    setPicked(next);
    void save('knowledge.meaning', next === 'both').then(knowledge.loadMeaning);
  };
  return (
    <Dialog wide title={t('meaning.title')} first={first} onClose={onClose} footer={<Button variant="primary" onClick={onClose}>{t('meaning.done')}</Button>}>
      <RadioGroup
        first={first}
        label={t('meaning.title')}
        value={way}
        onChange={choose}
        className="flex flex-col gap-2 p-0.5 text-text-primary"
        optionClass="flex items-start gap-3 rounded-xl border border-border bg-surface-primary px-3.5 py-3 text-left aria-checked:border-accent aria-checked:bg-accent/5"
        options={[
          { value: 'words', label: t('meaning.words'), content: <Choice icon={TextSearch} title={t('meaning.words')} text={t('meaning.words_text')} /> },
          { value: 'both', label: t('meaning.both'), content: <Choice icon={Sparkles} title={t('meaning.both')} text={t('meaning.both_text')} /> },
        ]}
      />
      {way === 'both' && (
        <div className="flex flex-col gap-3 text-text-primary">
          {used ? <Used model={used} /> : <Suggested models={models} />}
          <Fold title={t('models.advanced')} icon={SlidersHorizontal}>
            <p className="text-caption text-text-secondary">{t('meaning.models_text')}</p>
            <ul className="flex flex-col gap-2">
              {models.map((model) => <Row key={model.id} model={model} />)}
            </ul>
          </Fold>
        </div>
      )}
    </Dialog>
  );
}

function Choice({ icon: Icon, title, text }: { icon: typeof Info; title: string; text: string }) {
  return (
    <>
      <Icon className="mt-0.5 size-4 shrink-0 text-text-secondary group-aria-checked:text-accent" aria-hidden />
      <span className="min-w-0 flex-1">
        <b className="block text-[13.5px] font-semibold">{title}</b>
        <span className="block text-caption text-text-secondary">{text}</span>
      </span>
      <Check className="mt-0.5 size-4 shrink-0 text-accent opacity-0 group-aria-checked:opacity-100" aria-hidden />
    </>
  );
}

/** The model that is used now, and how far the documents are. */
function Used({ model }: { model: Model }) {
  const sets = useKnowledge((state) => state.meaning?.sets);
  const pieces = sets?.reduce((sum, set) => sum + set.pieces, 0) ?? 0;
  const ready = sets?.reduce((sum, set) => sum + set.ready, 0) ?? 0;
  return (
    <>
      <div className="flex items-center gap-3 rounded-xl border border-border px-3.5 py-3">
        <ModelLogo family={model.family} />
        <div className="min-w-0 flex-1">
          <b className="block text-[13.5px] font-semibold">{model.name}</b>
          <span className="block text-caption text-text-secondary">{t(pieces > 0 && ready === pieces ? 'meaning.all_ready' : 'meaning.in_use')}</span>
        </div>
      </div>
      <MeaningProgress pieces={pieces} ready={ready} />
    </>
  );
}

/** Offers what suits this machine. */
function Suggested({ models }: { models: Model[] }) {
  const store = useModelsStore();
  const { busy, run } = useAction();
  const moving = useModels((state) => models.find((model) => progressOf(state, model) !== null));
  const progress = useModels((state) => (moving ? progressOf(state, moving) : null));
  if (moving && progress) return <DownloadPanel model={moving} progress={progress} />;
  const best = models.find(({ best_for }) => best_for.includes('embed'));
  if (!best) return <Note tone="muted" icon={Info} title={t('meaning.none_fits')}>{t('meaning.none_fits_text')}</Note>;
  return (
    <Note
      tone="info"
      icon={Sparkles}
      title={t('meaning.suggested', { name: best.name })}
      action={<Button size="sm" variant="primary" icon={Download} loading={busy} onClick={() => void run(() => store.download(best.id))}>{t('models.get')}</Button>}
    >
      {t('meaning.suggested_text', { size: formatBytes(best.size) })}
    </Note>
  );
}

function Row({ model }: { model: Model }) {
  const progress = useModels((state) => progressOf(state, model));
  const used = model.used_for.includes('embed');
  return (
    <li aria-label={model.name} className={cn('flex min-w-0 flex-col gap-2 rounded-lg border px-3 py-2.5', used ? 'border-accent/60' : 'border-border')}>
      <div className="flex flex-wrap items-center gap-x-2 gap-y-1.5">
        <b className="mr-auto min-w-0 text-[13px] font-semibold">{model.name}</b>
        <Pill>{model.label}</Pill>
        <Pill icon={HardDrive}>{formatBytes(model.size)}</Pill>
        {used && <Pill icon={Check} tone="ready">{t('meaning.used')}</Pill>}
      </div>
      {progress ? <DownloadPanel model={model} progress={progress} /> : <div className="flex flex-wrap items-center justify-end gap-2 empty:hidden"><ModelActions model={model} role="embed" /></div>}
    </li>
  );
}
