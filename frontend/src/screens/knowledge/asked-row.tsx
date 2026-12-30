import { BookOpen } from 'lucide-react';
import type { Set as KnowledgeSet } from '../../api/localai/internal/knowledge';
import { useConfirm } from '../../components/confirm-dialog';
import { EarlierRow } from '../../components/earlier-list';
import { formatMoment } from '../../lib/format';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useKnowledgeStore } from './knowledge-context';

/** What was asked in a set, as one line in a list with other work. Deleting it leaves the set as it is. */
export function AskedRow({ set: { id, name, asked, question = '', asked_at = '' }, onOpen }: { set: KnowledgeSet; onOpen: () => void }) {
  const store = useKnowledgeStore();
  const confirm = useConfirm();
  const { busy, run } = useAction();
  const n = String(asked);
  const remove = async () => {
    if (await confirm({ title: t('knowledge.forget_set_title', { n }), text: t('knowledge.forget_set_text', { name }), confirmLabel: t('flow.delete'), danger: true })) await run(() => store.forgetAll(id));
  };
  return (
    <EarlierRow
      icon={BookOpen}
      title={question}
      facts={[t('knowledge.asked_in', { name }), t('knowledge.asked', { n }), formatMoment(asked_at)]}
      openLabel={t('knowledge.open_asked', { name })}
      removeLabel={t('knowledge.forget_asked', { name })}
      busy={busy}
      onOpen={onOpen}
      onRemove={() => void remove()}
    />
  );
}
