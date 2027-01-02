import { CircleCheck, Copy, RefreshCw, TriangleAlert } from 'lucide-react';
import { PrivacyService, type AppInfo, type Problem } from '../../api/localai/internal/api';
import { Button } from '../../components/button';
import { Loading, LoadFailed } from '../../components/call-state';
import { Card } from '../../components/card';
import { Empty } from '../../components/empty';
import { Fold } from '../../components/fold';
import { ListRow } from '../../components/list-row';
import { unwrap } from '../../lib/call';
import { useCopyText } from '../../lib/copy-text';
import { formatMoment } from '../../lib/format';
import { t } from '../../lib/translate';
import { useCall } from '../../lib/use-call';

const load = () => unwrap<Problem[]>(PrivacyService.GetLog(), []);

/** What went wrong lately, and its codes for somebody who looks for the cause. */
export function LogSection({ info }: { info: AppInfo }) {
  const { state, reload } = useCall(load);
  const copy = useCopyText();
  if (state.status === 'loading') return <Loading />;
  if (state.status === 'failed') return <LoadFailed message={state.message} onRetry={() => void reload()} />;
  const problems = state.data;
  const lines = problems.map(({ line }) => line).join('\n');
  return (
    <>
      <p className="text-text-secondary">{t('log.text')}</p>
      <div className="flex flex-wrap gap-2">
        {problems.length > 0 && <Button icon={Copy} onClick={() => void copy(`${info.name} ${info.version} (${info.os})\n${lines}`)}>{t('log.copy')}</Button>}
        <Button icon={RefreshCw} variant="ghost" onClick={() => void reload()}>{t('log.again')}</Button>
      </div>
      {problems.length === 0 ? <Empty icon={CircleCheck} title={t('log.none')} text={t('log.none_text')} /> : (
        <Card>
          {/* They have no id, and the list is only ever replaced as a whole. */}
          {problems.map(({ at, text }, i) => <ListRow key={i} icon={TriangleAlert} tone="err" title={text} detail={formatMoment(at)} />)}
        </Card>
      )}
      {problems.length > 0 && <Fold title={t('log.advanced')}>
        <pre tabIndex={0} aria-label={t('log.advanced')} className="max-h-96 select-text overflow-y-auto whitespace-pre-wrap font-mono text-[12px] leading-relaxed [overflow-wrap:anywhere]">{lines}</pre>
      </Fold>}
    </>
  );
}
