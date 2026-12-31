import { BookOpen } from 'lucide-react';
import { use, useEffect } from 'react';
import { Button } from '../../components/button';
import { Loading, LoadFailed } from '../../components/call-state';
import { Checkbox } from '../../components/checkbox';
import { Note } from '../../components/note';
import { OpenKnowledge } from '../../lib/open-knowledge';
import { t } from '../../lib/translate';
import { useKnowledge, useKnowledgeStore } from '../knowledge/knowledge-context';

/** The limit of internal/bots/bots.go. */
const MOST_SETS = 5;

type Props = { /** Ids. */ chosen: string[]; onChange: (chosen: string[]) => void };

/** In which knowledge sets an assistant looks things up. */
export function SetsChoice({ chosen, onChange }: Props) {
  const store = useKnowledgeStore();
  const list = useKnowledge((state) => state.list);
  const toKnowledge = use(OpenKnowledge);
  useEffect(() => void store.load(), [store]);
  return (
    <div className="mt-4 flex flex-col gap-2.5 border-t border-border pt-4">
      <p className="text-[13px] font-medium text-text-secondary">{t('bots.sets')}</p>
      {list.status === 'loading' && <Loading />}
      {list.status === 'failed' && <LoadFailed message={list.message} onRetry={() => void store.load()} />}
      {list.status === 'ready' && (list.data.length === 0 ? (
        <Note tone="muted" icon={BookOpen} action={<Button size="sm" onClick={toKnowledge}>{t('bots.sets_make')}</Button>}>{t('bots.sets_none')}</Note>
      ) : (
        <Sets all={list.data} chosen={chosen} onChange={onChange} />
      ))}
    </div>
  );
}

function Sets({ all, chosen, onChange }: Props & { all: { id: string; name: string; sources: number }[] }) {
  const ticked = all.filter(({ id }) => chosen.includes(id)).map(({ id }) => id); // without those that were deleted
  const full = ticked.length >= MOST_SETS;
  return (
    <>
      <p className="text-[13px] text-text-secondary">{t('bots.sets_text')}</p>
      <ul aria-label={t('bots.sets')} className="flex max-h-64 flex-col overflow-y-auto rounded-xl border border-border px-3 py-1">
        {all.map(({ id, name, sources }) => (
          <li key={id} className="border-t border-border py-1 first:border-t-0">
            <Checkbox
              label={
                <span className="block min-w-0 text-[13px] leading-5 [overflow-wrap:anywhere]">
                  <b className="font-semibold">{name}</b>
                  <span className="block text-caption text-text-secondary">{sources ? t('knowledge.count', { n: String(sources) }) : t('knowledge.empty')}</span>
                </span>
              }
              checked={ticked.includes(id)}
              disabled={full && !ticked.includes(id)}
              onChange={(on) => onChange(on ? [...ticked, id] : ticked.filter((one) => one !== id))}
            />
          </li>
        ))}
      </ul>
      {full && all.length > MOST_SETS && <p className="text-caption text-text-secondary">{t('bots.sets_most', { n: String(MOST_SETS) })}</p>}
    </>
  );
}
