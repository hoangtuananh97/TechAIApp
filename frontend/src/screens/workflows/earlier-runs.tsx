import { FilePlus2, RotateCcw, Trash2 } from 'lucide-react';
import { useState } from 'react';
import type { RunInfo } from '../../api/localai/internal/flow';
import { Button } from '../../components/button';
import { Card } from '../../components/card';
import { ClearAll } from '../../components/clear-all';
import { useConfirm } from '../../components/confirm-dialog';
import { IconButton } from '../../components/icon-button';
import { useToast } from '../../components/toast';
import { formatCount } from '../../lib/count-letters';
import { formatDuration, formatMoment } from '../../lib/format';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { LONG_LIST } from './long-list';
import { RunStateIcon } from './node-state-icon';
import { lookOfRun } from './run-look';
import { isActive } from './run-states';
import { useWorkflows, useWorkflowsStore } from './workflows-context';

const FEW = 3;

type Props = { workflow: string; /** The run on the page, which is not listed once more. */ except?: string; /** null: the form. */ onOpen: (run: string | null) => void };

/** The runs of a workflow, the newest first. Nothing is shown before the first one. */
export function EarlierRuns({ workflow, except, onOpen }: Props) {
  const store = useWorkflowsStore();
  const known = useWorkflows((state) => state.runs[workflow]);
  const [all, setAll] = useState(false);
  const runs = known?.filter(({ id }) => id !== except) ?? [];
  if (!runs.length) return null;
  const over = runs.filter(({ state }) => !isActive(state)).map(({ id }) => id);
  return (
    <Card title={t('flow.earlier')} actions={<ClearAll count={over.length} onClear={() => store.removeRuns(workflow, over)} />}>
      <ul className={all ? LONG_LIST : undefined}>{(all ? runs : runs.slice(0, FEW)).map((one) => <RunRow key={one.id} run={one} onOpen={onOpen} />)}</ul>
      {!all && runs.length > FEW && <Button variant="ghost" size="sm" className="mt-2" onClick={() => setAll(true)}>{t('flow.see_all', { n: String(runs.length) })}</Button>}
    </Card>
  );
}

const tellFiles = ({ files = 0, first = '' }: RunInfo) => (files > 1 ? t('flow.run_files', { name: first, n: formatCount(files - 1) }) : first);

/** One run that can be opened, done again or deleted. `name`: of the workflow, in a list with runs of others. */
export function RunRow({ run: info, name, onOpen }: { run: RunInfo; name?: string; onOpen: (run: string | null) => void }) {
  const { id, workflow, state, created_at, finished_at, progress } = info;
  const store = useWorkflowsStore();
  const confirm = useConfirm();
  const { busy, run } = useAction();
  const at = formatMoment(created_at);
  const took = finished_at ? (Date.parse(finished_at) - Date.parse(created_at)) / 1000 : 0;
  const detail = isActive(state) ? `${Math.floor(progress * 100)}%` : took > 0 ? t('flow.took', { time: formatDuration(took) }) : '';
  const facts = [name, tellFiles(info), at].filter(Boolean);
  const remove = async () => {
    if (await confirm({ title: t('flow.delete_run_title'), text: t('flow.delete_run_text'), confirmLabel: t('flow.delete'), danger: true })) void run(() => store.removeRun(workflow, id));
  };
  return (
    <li className="flex items-center gap-3 border-t border-border py-2.5 first:border-t-0 first:pt-0 last:pb-0">
      <RunStateIcon run={info} />
      <div className="min-w-0 flex-1 [overflow-wrap:anywhere]">
        <b className="block font-semibold tabular-nums">{facts[0]}</b>
        <span className="block text-caption text-text-muted">{[...facts.slice(1), t(lookOfRun(info).label), !name && detail].filter(Boolean).join(' · ')}</span>
      </div>
      <Button size="sm" aria-label={t('flow.open_run', { at })} onClick={() => onOpen(id)}>{t('flow.open')}</Button>
      {!isActive(state) && <AgainButton run={info} small onReady={() => onOpen(null)} />}
      {!isActive(state) && <IconButton size="sm" icon={Trash2} label={t('flow.delete_run', { at })} disabled={busy} onClick={() => void remove()} />}
    </li>
  );
}

/** Fills in the form as it was for a run. What was read then is not read again, so more files can be added to it. */
export function AgainButton({ run: { id, workflow, more, created_at }, small = false, onReady }: { run: RunInfo; small?: boolean; onReady: () => void }) {
  const store = useWorkflowsStore();
  const confirm = useConfirm();
  const toast = useToast();
  const { busy, run } = useAction();
  const at = formatMoment(created_at);
  const again = async () => {
    if (store.hasOwnFiles(workflow) && !(await confirm({ title: t('flow.refill_title'), text: t('flow.refill_text'), confirmLabel: t('flow.refill') }))) return;
    if (!(await run(() => store.refill(workflow, id)))) return;
    toast(t('flow.refilled'));
    onReady();
  };
  return (
    <Button size={small ? 'sm' : 'md'} icon={more ? FilePlus2 : RotateCcw} loading={busy} aria-label={small ? t(more ? 'flow.add_files_to' : 'flow.again_of', { at }) : undefined} onClick={() => void again()}>
      {t(more ? 'flow.add_files' : 'flow.again')}
    </Button>
  );
}
