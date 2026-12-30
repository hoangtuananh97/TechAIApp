import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { useState } from 'react';
import { beforeEach, expect, it, vi } from 'vitest';
import * as Service from '../../api/localai/internal/api/knowledgeservice';
import * as Models from '../../api/localai/internal/api/modelsservice';
import * as Settings from '../../api/localai/internal/api/settingsservice';
import { Meaning } from '../../api/localai/internal/api';
import { Result, Status } from '../../api/localai/internal/fit';
import { Model, View } from '../../api/localai/internal/models';
import { Set as KnowledgeSet, Source } from '../../api/localai/internal/knowledge';
import { ConfirmProvider } from '../../components/confirm-dialog';
import { ToastProvider } from '../../components/toast';
import { SettingsProvider } from '../../lib/settings-context';
import { ModelsProvider } from '../models/models-context';
import { BotsProvider } from '../bots/bots-context';
import { KnowledgeProvider } from './knowledge-context';
import { KnowledgeScreen } from './knowledge-screen';
import type { KnowledgeView } from './knowledge-view';

vi.mock('../../api/localai/internal/api/knowledgeservice');
vi.mock('../../api/localai/internal/api/botsservice');
vi.mock('../../api/localai/internal/api/modelsservice');
vi.mock('../../api/localai/internal/api/settingsservice');
vi.mock('../chat/running-pills', () => ({ WaitingPill: ({ label }: { label: string }) => <p>{label}</p> }));

const answer = (data: unknown) => Promise.resolve({ ok: true, data, error: null }) as never;
const model = (id: string, more: Partial<Model> = {}) => new Model({ id, family: id, name: id.toUpperCase(), label: 'Nhanh', size: 3e8, roles: ['embed'], offered: true, fit: new Result({ status: Status.Ready }), ...more });

let meaning: Partial<Meaning>;
let models: Model[];
beforeEach(() => {
  vi.resetAllMocks();
  meaning = {};
  models = [model('e5'), model('gemma', { best_for: ['embed'] })];
  vi.mocked(Service.List).mockImplementation(() => answer([new KnowledgeSet({ id: 'kho', name: 'Vận hành kho', sources: 1 })]));
  vi.mocked(Service.Answers).mockImplementation(() => answer([]));
  vi.mocked(Service.Sources).mockImplementation(() => answer([new Source({ id: 's0', name: 'quy-trinh.docx', size: 10 })]));
  vi.mocked(Service.Meaning).mockImplementation(() => answer(new Meaning({ available: true, on: true, ...meaning })));
  vi.mocked(Models.GetModels).mockImplementation(() => answer(new View({ models })));
  vi.mocked(Models.Download).mockImplementation(() => answer(true));
  vi.mocked(Settings.GetAll).mockImplementation(() => answer({ 'knowledge.meaning': true }));
  vi.mocked(Settings.Set).mockImplementation(() => answer(true));
});

function Pages() {
  const [view, setView] = useState<KnowledgeView>({ name: 'list' });
  return <KnowledgeScreen view={view} onOpen={setView} />;
}

async function show() {
  render(<ToastProvider><ConfirmProvider><SettingsProvider><ModelsProvider><BotsProvider><KnowledgeProvider><Pages /></KnowledgeProvider></BotsProvider></ModelsProvider></SettingsProvider></ConfirmProvider></ToastProvider>);
  await act(async () => {});
}

it('fetches the suggested model only when the person asks for it', async () => {
  await show();
  fireEvent.click(await screen.findByRole('button', { name: 'Cách tìm' }));
  const dialog = await screen.findByRole('dialog');
  expect(within(dialog).getByRole('radio', { name: 'Tìm theo chữ' }).getAttribute('aria-checked')).toBe('true'); // it is on, but there is no model
  fireEvent.click(within(dialog).getByRole('radio', { name: 'Tìm theo chữ và ý nghĩa' }));
  await waitFor(() => expect(Settings.Set).toHaveBeenCalledWith('knowledge.meaning', true));
  expect(Models.Download).not.toHaveBeenCalled();
  within(dialog).getByText('GEMMA hợp với máy này');
  fireEvent.click(within(dialog).getByRole('button', { name: 'Tải về' }));
  await waitFor(() => expect(Models.Download).toHaveBeenCalledWith('gemma'));
});

it('goes back to words, and offers another model behind Advanced', async () => {
  meaning = { model: 'gemma', sets: [{ set: 'kho', pieces: 4, ready: 4 }] };
  models = [model('e5'), model('gemma', { best_for: ['embed'], installed: true, used_for: ['embed'] })];
  await show();
  fireEvent.click(await screen.findByRole('button', { name: 'Cách tìm' }));
  const dialog = await screen.findByRole('dialog');
  within(dialog).getByText('Mọi tài liệu đã sẵn sàng');
  fireEvent.click(within(dialog).getByRole('button', { name: 'Nâng cao' }));
  fireEvent.click(within(within(dialog).getByRole('listitem', { name: 'E5' })).getByRole('button', { name: 'Tải về' }));
  await waitFor(() => expect(Models.Download).toHaveBeenCalledWith('e5'));
  fireEvent.click(within(dialog).getByRole('radio', { name: 'Tìm theo chữ' }));
  await waitFor(() => expect(Settings.Set).toHaveBeenCalledWith('knowledge.meaning', false));
});

it('is not there in a build that cannot do it', async () => {
  meaning = { available: false };
  await show();
  await screen.findByRole('button', { name: 'Tạo bộ mới' });
  expect(screen.queryByRole('button', { name: 'Cách tìm' })).toBeNull();
});

it.each([
  [{ working: true }, 'Đang chuẩn bị tìm theo ý nghĩa'],
  [{ failed: true }, 'Chưa chuẩn bị xong phần tìm theo ý nghĩa'],
  [{ full: true }, 'Một phần tài liệu chỉ tìm được theo chữ'],
])('a set says what is missing: %o', async (state, text) => {
  meaning = { model: 'gemma', sets: [{ set: 'kho', pieces: 4, ready: 1 }], ...state };
  await show();
  fireEvent.click(await screen.findByRole('button', { name: /^Vận hành kho/ }));
  await screen.findByText(text);
});
