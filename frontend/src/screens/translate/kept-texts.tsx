import { Languages as LanguagesIcon } from 'lucide-react';
import type { KeptText } from '../../api/localai/internal/workflows/translate';
import { useConfirm } from '../../components/confirm-dialog';
import { EarlierList, EarlierRow } from '../../components/earlier-list';
import { formatMoment } from '../../lib/format';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { tellLanguages } from './languages';
import { useKeptTexts, useText, useTextStore, useTranslateChoices } from './translate-context';

/** The texts that were translated before. */
export function KeptTexts() {
  const store = useTextStore();
  const kept = useKeptTexts();
  return <EarlierList title={t('translate.kept')} rows={kept.map((item) => <KeptTextRow key={item.id} item={item} />)} onClear={() => store.removeAll(kept.map(({ id }) => id))} />;
}

/** `kind`: what was done, in a list with other work. */
export function KeptTextRow({ item: { id, text, source, target, created_at }, kind, onShown }: { item: KeptText; kind?: string; onShown?: () => void }) {
  const store = useTextStore();
  const choices = useTranslateChoices();
  const running = useText().status === 'running';
  const confirm = useConfirm();
  const { busy, run } = useAction();
  const words = text.split(/\s+/).join(' ').trim();
  const open = async () => {
    const draft = choices.state.draft;
    if (!store.isKept(draft) && !(await confirm({ title: t('translate.replace_title'), text: t('translate.replace_text'), confirmLabel: t('translate.replace') }))) return;
    await run(async () => {
      const opened = await store.open(id);
      if (!opened) return;
      choices.setDraft(opened.text);
      choices.setLanguages({ source: opened.asked, target: opened.target });
      onShown?.();
    });
  };
  const remove = async () => {
    if (await confirm({ title: t('translate.remove_title'), text: t('translate.remove_text'), confirmLabel: t('flow.delete'), danger: true })) await run(() => store.remove(id));
  };
  return (
    <EarlierRow
      icon={LanguagesIcon}
      title={words}
      facts={[kind, tellLanguages({ source, target }), formatMoment(created_at)]}
      openLabel={t('translate.open_of', { words })}
      removeLabel={t('translate.remove_of', { words })}
      closed={running ? t('translate.wait') : undefined}
      busy={busy}
      onOpen={() => void open()}
      onRemove={() => void remove()}
    />
  );
}
