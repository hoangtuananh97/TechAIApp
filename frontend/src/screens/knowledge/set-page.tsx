// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
import { BookOpen, FolderPlus, MessageSquare, Pencil, Plus, Search, TextSearch, Trash2 } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import type { Hit, Set as KnowledgeSet, Source } from '../../api/localai/internal/knowledge';
import { Button } from '../../components/button';
import { LoadFailed, Loading } from '../../components/call-state';
import { ClearAll } from '../../components/clear-all';
import { useConfirm } from '../../components/confirm-dialog';
import { Empty } from '../../components/empty';
import { FileBadge } from '../../components/file-badge';
import { Menu } from '../../components/menu';
import { PagePanel } from '../../layout/page-panel';
import { formatBytes } from '../../lib/format';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useBots } from '../bots/bots-context';
import { AskBox } from './ask-box';
import { changedDay } from './changed-day';
import { DocumentList } from './document-list';
import { ExchangeCard } from './exchange-card';
import { useKnowledge, useKnowledgeStore } from './knowledge-context';
import { isRunning, type Exchange } from './knowledge-store';
import { MeaningDialog } from './meaning-dialog';
import { MeaningProgress } from './meaning-progress';
import { PieceDialog } from './piece-dialog';
import { SearchView } from './search-view';
import { SetDialog } from './set-dialog';
import { useAddDocuments } from './use-add-documents';

const NONE: Exchange[] = [];
const FEW = 3;

/** One set: questions on top, the documents they are answered from below. */
export function SetPage({ set, onBack }: { set: KnowledgeSet; onBack: () => void }) {
  const { id, name, about, updated_at } = set;
  const store = useKnowledgeStore();
  const sources = useKnowledge((state) => state.sources[id]);
  const exchanges = useKnowledge((state) => state.exchanges[id] ?? NONE);
  const unread = useKnowledge((state) => state.unread[id]);
  const [all, setAll] = useState(false);
  const adding = useKnowledge((state) => state.adding[id]);
  const [question, setQuestion] = useState('');
  const [mode, setMode] = useState<'start' | 'search' | 'back'>('start'); // back: what had the focus is gone, so the keyboard goes on in the question
  const [shown, setShown] = useState<{ hit: Hit; search?: string } | null>(null);
  const [renaming, setRenaming] = useState(false);
  const [choosing, setChoosing] = useState(false);
  const canChoose = useKnowledge((state) => state.meaning?.available === true);
  const prepared = useKnowledge((state) => state.meaning?.sets.find((one) => one.set === id));
  const field = useRef<HTMLTextAreaElement>(null);
  const addButton = useRef<HTMLButtonElement>(null);
  const users = useBots(({ bots }) => (bots.status === 'ready' ? bots.data.filter(({ sets }) => sets?.includes(id)).length : 0));
  const confirm = useConfirm();
  const { run } = useAction();
  const add = useAddDocuments(id);
  useEffect(() => void store.loadSources(id), [store, id]);
  useEffect(() => void store.loadAnswers(id), [store, id]);

  const documents = sources?.status === 'ready' ? sources.data : [];
  const count = sources?.status === 'ready' ? documents.length : set.sources;
  const canAsk = documents.some(({ error }) => !error);
  const searching = mode === 'search' && canAsk;
  const running = exchanges.some(isRunning);
  const over = exchanges.length - (running ? 1 : 0);
  const free = adding === undefined;

  /** The button that was pressed changes or goes away. */
  const thenType = (action: () => void) => () => {
    action();
    field.current?.focus();
  };
  const drop = async (source: Source) => {
    const yes = await confirm({
      title: t('knowledge.drop_title'),
      text: t('knowledge.drop_text'),
      thing: { icon: <FileBadge name={source.name} />, title: source.name, detail: formatBytes(source.size) },
      confirmLabel: t('knowledge.drop_ok'),
      danger: true,
    });
    if (yes && (await run(() => store.drop(id, source.id), t('knowledge.dropped_out')))) addButton.current?.focus();
  };
  const forget = async (exchange: Exchange) => {
    if (await confirm({ title: t('knowledge.forget_title'), text: t('knowledge.forget_text'), confirmLabel: t('flow.delete'), danger: true })) await run(() => store.forget(id, exchange));
  };
  const remove = async () => {
    const yes = await confirm({ title: t('knowledge.delete_title'), text: [t('knowledge.delete_text'), users > 0 && t('knowledge.delete_used', { n: String(users) })].filter(Boolean).join(' '), thing: { icon: BookOpen, title: name, detail: t('knowledge.count', { n: String(count) }) }, confirmLabel: t('knowledge.delete'), danger: true });
    if (yes && (await run(() => store.remove(id), t('knowledge.deleted')))) onBack();
  };

  const actions = (
    <>
      {canAsk && <Button size="sm" icon={searching ? MessageSquare : Search} onClick={() => setMode(searching ? 'back' : 'search')}>{t(searching ? 'knowledge.to_ask' : 'knowledge.to_search')}</Button>}
      <Menu
        label={t('common.more', { name })}
        items={[
          { label: t('knowledge.rename'), icon: Pencil, onSelect: () => setRenaming(true) },
          ...(canChoose ? [{ label: t('meaning.title'), icon: TextSearch, onSelect: () => setChoosing(true) }] : []),
          { label: t('knowledge.delete'), icon: Trash2, onSelect: () => void remove(), separated: true },
        ]}
      />
    </>
  );
  return (
    <PagePanel focusTitle title={name} subtitle={t('knowledge.set_line', { n: String(count), day: changedDay(updated_at) })} onBack={searching ? () => setMode('back') : onBack} actions={actions}>
      <div className="mx-auto flex w-full max-w-[720px] flex-col gap-4">
        {searching ? <SearchView set={id} onShow={(hit, search) => setShown({ hit, search })} onClose={() => setMode('back')} /> : (
          <>
            {canAsk && (
              <AskBox
                field={field}
                autoFocus={mode === 'back'}
                value={question}
                onChange={setQuestion}
                running={running}
                onAsk={(text) => thenType(() => { setQuestion(''); void store.ask(id, text); })()}
                onStop={thenType(() => store.stop(id))}
              />
            )}
            {canAsk && prepared && <MeaningProgress {...prepared} />}
            {unread && <LoadFailed message={unread} onRetry={() => void store.loadAnswers(id)} />}
            {exchanges.length > 0 && (
              <section aria-label={t('knowledge.answers')} aria-live="polite" className="flex flex-col gap-3">
                {over > 1 && <div className="flex items-center"><h3 className="flex-1 text-[15px] font-semibold">{t('knowledge.answers')}</h3><ClearAll count={over} onClear={() => store.forgetAll(id)} /></div>}
                {(all ? exchanges : exchanges.slice(0, FEW)).map((exchange) => (
                  <ExchangeCard key={exchange.id} exchange={exchange} onShow={(hit) => setShown({ hit })} onAgain={running ? undefined : thenType(() => store.again(id, exchange))} onAdd={free ? () => void add() : undefined} onForget={isRunning(exchange) ? undefined : () => void forget(exchange)} />
                ))}
                {!all && exchanges.length > FEW && <Button size="sm" variant="ghost" className="self-start" onClick={() => setAll(true)}>{t('earlier.see_all', { n: String(exchanges.length) })}</Button>}
              </section>
            )}
            {(!sources || sources.status === 'loading') && <Loading />}
            {sources?.status === 'failed' && <LoadFailed message={sources.message} onRetry={() => void store.loadSources(id)} />}
            {sources?.status === 'ready' && (documents.length === 0 && !adding ? (
              <Empty icon={FolderPlus} title={t('knowledge.empty')} text={t('knowledge.empty_text')} action={<Button ref={addButton} variant="primary" icon={Plus} loading={!free} onClick={() => { setMode('back'); void add(); }}>{t('knowledge.add')}</Button>} />
            ) : (
              <DocumentList sources={documents} adding={adding} addButton={addButton} onAdd={() => void add()} onDrop={(source) => void drop(source)} />
            ))}
          </>
        )}
      </div>
      {shown && <PieceDialog {...shown} onClose={() => setShown(null)} />}
      {renaming && <SetDialog title={t('knowledge.rename_title')} confirm={t('knowledge.rename_ok')} start={{ name, about }} onClose={() => setRenaming(false)} onDone={(to, why) => store.rename(id, to, why)} />}
      {choosing && <MeaningDialog onClose={() => setChoosing(false)} />}
    </PagePanel>
  );
}
