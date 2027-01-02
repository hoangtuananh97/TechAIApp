import { BellRing } from 'lucide-react';
import type { Task } from '../../api/localai/internal/daily';
import { Button } from '../../components/button';
import { Note } from '../../components/note';
import { useToast } from '../../components/toast';
import { useSetting, useSettings } from '../../lib/settings-context';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useNotices } from './use-notices';

/** Asks once whether the system should remind the person, as soon as that would be of use. */
export function NoticeOffer({ tasks }: { tasks: Task[] }) {
  const { save } = useSettings();
  const toast = useToast();
  const { busy, run } = useAction();
  const { notices, turn } = useNotices();
  const asked = useSetting('daily.notify_asked');
  const useful = tasks.some(({ state, time, due_by }) => state !== 'done' && time && due_by !== 'ai');
  if (asked !== false || notices !== 'off' || !useful) return null;
  const yes = () =>
    run(async () => {
      if ((await turn(true)) === 'refused') toast(t('daily.notice_refused'), 'err');
      await save('daily.notify_asked', true);
    });
  return (
    <Note
      tone="info"
      icon={BellRing}
      title={t('daily.notice_ask')}
      action={
        <>
          <Button size="sm" variant="ghost" disabled={busy} onClick={() => void save('daily.notify_asked', true)}>{t('daily.notice_no')}</Button>
          <Button size="sm" variant="primary" loading={busy} onClick={() => void yes()}>{t('daily.notice_yes')}</Button>
        </>
      }
    >
      {t('daily.notice_text')}
    </Note>
  );
}
