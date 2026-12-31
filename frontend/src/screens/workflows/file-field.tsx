// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
import { Files, FolderOpen, X } from 'lucide-react';
import { useCallback, useState, type ReactNode } from 'react';
import { WorkflowService, type PickedFolder } from '../../api/localai/internal/api';
import type { FileRef } from '../../api/localai/internal/flow';
import { Button } from '../../components/button';
import { Card } from '../../components/card';
import { FileThumb } from '../../components/file-thumb';
import { IconButton } from '../../components/icon-button';
import { Pill } from '../../components/pill';
import { ProgressBar } from '../../components/progress-bar';
import { cn } from '../../lib/class-names';
import { formatCount } from '../../lib/count-letters';
import { formatBytes } from '../../lib/format';
import { unwrap } from '../../lib/call';
import { t } from '../../lib/translate';
import { useAction } from '../../lib/use-action';
import { useAppEvent, type WorkflowCopying } from '../../lib/use-app-event';
import { filesIn, type FormField } from './form-values';
import { LONG_LIST } from '../../components/long-list';

type Props = { workflow: string; field: FormField & { control: 'files' }; value: unknown; error?: string; /** how: the new value, made from what stands there now. It is asked at once. */ onChange: (how: (now: unknown) => FileRef | FileRef[] | undefined) => void; /** What the chosen files still need. */ children?: ReactNode };

/** So many files are drawn. Each photo among them starts a process that makes it small. */
const DRAWN = 20;
/** So many names of files that were left out are told. */
const NAMED = 3;
/** Two files with the same content have the same id. */
const keyOf = ({ id, name }: FileRef) => `${id} ${name}`;

/** The files for one node. Go opens the dialog and keeps a copy, so nothing here knows a path. */
export function FileField({ workflow, field: { node, name, hint, required, endings, many, folder, max_size }, value, error, onChange, children }: Props) {
  const byFiles = useAction();
  const byFolder = useAction();
  const busy = byFiles.busy || byFolder.busy;
  const files = filesIn(value);
  /** What the last pick gave. */
  const [last, setLast] = useState<PickedFolder | null>(null);
  const [copying, setCopying] = useState<WorkflowCopying | null>(null);
  useAppEvent('workflow.copying', useCallback((event: WorkflowCopying) => { if (event.workflow === workflow && event.node === node) setCopying(event); }, [workflow, node]));
  // Copying takes a while, and the list may have changed meanwhile: it is always made from what stands there now.
  const keep = (how: (files: FileRef[]) => FileRef[]) => {
    let gone: string[] = [];
    onChange((now) => {
      const files = filesIn(now);
      const left = how(files);
      gone = files.map(({ id }) => id).filter((id) => !left.some((one) => one.id === id));
      return many ? left : left[0];
    });
    // Go also forgets what no run needs by itself, so nobody has to hear when this fails.
    new Set(gone).forEach((id) => void unwrap(WorkflowService.ForgetFile(id), false).catch(() => {}));
  };
  const add = (picked: FileRef[]) => keep((files) => (many ? [...new Map([...files, ...picked].map((file) => [keyOf(file), file])).values()] : picked.slice(0, 1)));
  /** ask gives null when the person cancelled. */
  const pick = async ({ run }: typeof byFiles, ask: () => Promise<PickedFolder | null>) => {
    setCopying(null);
    const worked = await run(async () => {
      const picked = await ask();
      if (!picked) return;
      setLast(picked);
      if (picked.files.length > 0) add(picked.files);
    });
    if (!worked) setLast(null);
  };
  const pickFiles = () =>
    void pick(byFiles, async () => {
      const picked = await unwrap(WorkflowService.PickFiles(workflow, node), []);
      return picked.length > 0 ? { files: picked, skipped: [] } : null;
    });
  const pickFolder = () => void pick(byFolder, () => unwrap(WorkflowService.PickFolderFiles(workflow, node), null));
  const dropAll = () => {
    setLast(null);
    keep(() => []);
  };
  const kinds = [...new Set(endings.map((ending) => ending.replace('.', '').toUpperCase()))];
  const about = [kinds.slice(0, 6).join(', ') + (kinds.length > 6 ? '…' : ''), t('flow.up_to', { size: formatBytes(max_size) })].filter(Boolean).join(' · ');
  return (
    <Card title={required ? name : t('flow.not_required', { name })}>
      {hint && <p className="-mt-1.5 mb-2.5 text-caption text-text-muted">{hint}</p>}
      <div className="flex flex-col gap-2">
        {files.length > 1 && (
          <div className="flex items-center gap-3">
            <span className="min-w-0 flex-1 text-[13px] tabular-nums text-text-secondary">{t('flow.files_total', { n: formatCount(files.length), size: formatBytes(files.reduce((sum, { size }) => sum + size, 0)) })}</span>
            <Button size="sm" variant="ghost" disabled={busy} onClick={dropAll}>{t('flow.drop_all')}</Button>
          </div>
        )}
        {last && (last.files.length === 0 || last.skipped.length > 0) && (
          <div role="status" className="text-caption text-text-secondary [overflow-wrap:anywhere]">
            {last.files.length === 0 && <p>{t('flow.folder_empty')}</p>}
            {last.skipped.length > 0 && <p>{t('flow.skipped', { n: formatCount(last.skipped.length), names: last.skipped.slice(0, NAMED).join(', ') + (last.skipped.length > NAMED ? ', …' : '') })}</p>}
          </div>
        )}
        {files.length > 0 && <div className={cn(LONG_LIST, 'flex flex-col gap-2')}>
          {files.slice(0, DRAWN).map((file) => (
            <div key={keyOf(file)} className="flex min-w-0 shrink-0 items-center gap-3 rounded-xl border border-border px-3 py-2.5">
              <FileThumb file={file} />
              <b className="min-w-0 font-semibold [overflow-wrap:anywhere]">{file.name}</b>
              <span className="flex-1"><Pill>{formatBytes(file.size)}</Pill></span>
              <IconButton size="sm" icon={X} label={t('flow.drop_file', { name: file.name })} disabled={busy} onClick={() => keep((all) => all.filter((one) => keyOf(one) !== keyOf(file)))} />
            </div>
          ))}
          {files.length > DRAWN && <p className="px-3 text-caption text-text-muted">{t('flow.files_more', { n: formatCount(files.length - DRAWN) })}</p>}
        </div>}
        {(files.length === 0 || many) && (
          <div className={cn('flex flex-wrap items-center gap-3 rounded-xl border-[1.5px] border-dashed px-4', files.length ? 'py-2.5' : 'py-5', error ? 'border-error' : 'border-text-muted/60')}>
            {folder && <Button icon={FolderOpen} loading={byFolder.busy} disabled={busy} onClick={pickFolder}>{t('flow.pick_folder')}</Button>}
            <Button icon={folder ? Files : FolderOpen} loading={byFiles.busy} disabled={busy} onClick={pickFiles}>{t(many ? 'flow.pick_files' : 'flow.pick_file')}</Button>
            <span className="min-w-0 text-caption text-text-muted" title={kinds.join(', ')}>{about}</span>
          </div>
        )}
        {busy && copying && (
          <div className="flex flex-col gap-1.5">
            <p className="flex items-baseline gap-2 text-caption text-text-secondary">
              <span className="min-w-0 flex-1 truncate" title={copying.name}>{t('flow.copying', { name: copying.name })}</span>
              {copying.files > 1 && <span className="shrink-0 tabular-nums">{copying.file}/{copying.files}</span>}
              <span className="shrink-0 tabular-nums">{formatBytes(copying.done)}/{formatBytes(copying.size)}</span>
            </p>
            <ProgressBar label={t('flow.copying', { name: copying.name })} percent={copying.size ? Math.min(100, Math.round((copying.done / copying.size) * 100)) : null} />
          </div>
        )}
        {children}
        {error && <p role="alert" className="text-caption text-error">{error}</p>}
      </div>
    </Card>
  );
}
