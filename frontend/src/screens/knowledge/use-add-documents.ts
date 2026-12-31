import { createElement } from 'react';
import type { Added } from '../../api/localai/internal/api';
import type { Source } from '../../api/localai/internal/knowledge';
import { useConfirm, type ConfirmRequest } from '../../components/confirm-dialog';
import { FileBadge } from '../../components/file-badge';
import { useToast } from '../../components/toast';
import { messageOf } from '../../lib/call';
import { formatBytes } from '../../lib/format';
import { t } from '../../lib/translate';
import { changedDay } from './changed-day';
import { useKnowledgeStore } from './knowledge-context';

/** Lets the person choose documents for a set, and says what became of them, also when they are on another page by then. */
export function useAddDocuments(set: string) {
  const store = useKnowledgeStore();
  const toast = useToast();
  const confirm = useConfirm();
  return async () => {
    try {
      const added = await store.add(set);
      if (!added) return;
      toast(tellAdded(added), added.sources.some(({ error }) => !error) || added.known.length ? 'ok' : 'err');
      const chosen = new Set(added.sources.map(({ id }) => id)); // two of the same name that come together are both wanted
      const sources = added.sources.map((source) => ({ ...source, alike: (source.alike ?? []).filter((id) => !chosen.has(id)) }));
      const old = [...new Set(sources.flatMap(({ alike }) => alike))];
      if (!old.length) return;
      const here = store.state.sources[set];
      if (!(await confirm(askAlike(sources, here?.status === 'ready' ? here.data : [])))) return;
      for (const id of old) await store.drop(set, id);
      toast(t('knowledge.alike_done', { n: String(old.length) }));
    } catch (error) {
      toast(messageOf(error), 'err');
    }
  };
}

/** One question for all documents whose name was in the set already. here is what stood in the set. */
function askAlike(added: (Source & { alike: string[] })[], here: Source[]): ConfirmRequest {
  const twice = added.filter(({ alike }) => alike.length);
  const old = here.filter(({ id }) => twice.some(({ alike }) => alike.includes(id)));
  const [one] = old;
  return {
    title: t('knowledge.alike_title'),
    text: t('knowledge.alike_text'),
    ...(one && twice.length === 1 && old.length === 1
      ? { thing: { icon: createElement(FileBadge, { name: one.name }), title: one.name, detail: [t('knowledge.alike_old'), formatBytes(one.size), changedDay(one.created_at)].join(' · ') } }
      : { points: { title: t('knowledge.alike_names'), lines: twice.map(({ name }) => name) } }),
    confirmLabel: t('knowledge.alike_ok'),
    cancelLabel: t('knowledge.alike_keep'),
  };
}

export function tellAdded({ sources, known }: Added): string {
  const unopened = sources.filter(({ id, error }) => error && !id).map(({ name }) => name); // the list does not have them
  const failed = sources.filter(({ id, error }) => error && id).length;
  const replaced = sources.filter((source) => source.replaced).length;
  const good = sources.length - unopened.length - failed - replaced;
  return [
    good && t('knowledge.added', { n: String(good) }),
    replaced && t('knowledge.updated', { n: String(replaced) }),
    known.length && t('knowledge.known', { n: String(known.length) }),
    failed && t('knowledge.unreadable', { n: String(failed) }),
    unopened.length && t('knowledge.unopened', { names: unopened.join(', ') }),
  ].filter(Boolean).join(' ');
}
