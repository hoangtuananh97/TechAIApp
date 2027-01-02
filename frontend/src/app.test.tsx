// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
import { Events } from '@wailsio/runtime';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { Task, View as DailyView } from './api/localai/internal/daily';
import { beforeEach, expect, test, vi } from 'vitest';
import { AppInfo, ChatService, DailyService, Failure, ModelsService, SettingsService, SystemService, TranslateService, WorkflowService } from './api/localai/internal/api';
import { Info } from './api/localai/internal/flow';
import { View } from './api/localai/internal/models';
import { App } from './app';

vi.mock('./api/localai/internal/api/systemservice');
vi.mock('./api/localai/internal/api/chatservice');
vi.mock('./api/localai/internal/api/dailyservice');
vi.mock('./api/localai/internal/api/botsservice');
vi.mock('./api/localai/internal/api/modelsservice');
vi.mock('./api/localai/internal/api/settingsservice');
vi.mock('./api/localai/internal/api/translateservice');
vi.mock('./api/localai/internal/api/workflowservice');

// The bindings return a cancellable promise; the app only awaits it.
const answer = (data: unknown) => Promise.resolve({ ok: true, data, error: null }) as never;
const refusal = (message: string) => Promise.resolve({ ok: false, error: new Failure({ code: 'x', message_vi: message }) }) as never;
const info = (problem: Failure | null = null) => answer(new AppInfo({ name: 'App thử', version: '1', os: 'windows', problem }));

beforeEach(() => {
  vi.mocked(DailyService.View).mockImplementation(() => answer(new DailyView()));
  vi.mocked(ChatService.ListSessions).mockImplementation(() => answer([]));
  vi.mocked(TranslateService.ListDocuments).mockImplementation(() => answer([]));
  vi.mocked(ModelsService.GetModels).mockImplementation(() => answer(new View()));
  vi.mocked(SystemService.GetAppInfo).mockImplementation(() => info());
  vi.mocked(WorkflowService.List).mockImplementation(() => answer([]));
  vi.mocked(WorkflowService.ListNodes).mockImplementation(() => answer([]));
  vi.mocked(SystemService.GetStartAtLogin).mockImplementation(() => answer(false));
  vi.mocked(SettingsService.GetAll).mockImplementation(() => answer({ 'app.welcomed': true, 'ui.theme': 'light', 'network.offline_mode': false }));
});

test('a refused setting goes back and says why', async () => {
  let refuse = (_: never) => {};
  vi.mocked(SettingsService.Set).mockReturnValue(new Promise((resolve) => (refuse = resolve)) as never);
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Cài đặt' }));
  const dark = await screen.findByRole('radio', { name: 'Tối' });
  fireEvent.click(dark);
  expect(dark.getAttribute('aria-checked')).toBe('true');
  expect(document.documentElement.classList.contains('dark')).toBe(true);

  refuse(await refusal('Giá trị này không dùng được.'));
  expect((await screen.findByRole('alert')).textContent).toBe('Giá trị này không dùng được.');
  await waitFor(() => expect(dark.getAttribute('aria-checked')).toBe('false'));
  expect(document.documentElement.classList.contains('dark')).toBe(false);
});

test('a problem with the data takes the whole window', async () => {
  vi.mocked(SystemService.GetAppInfo).mockImplementation(() => info(new Failure({ code: 'data_missing', message_vi: 'Hãy cắm lại ổ.' })));
  render(<App />);
  expect(await screen.findByText('Hãy cắm lại ổ.')).toBeTruthy();
  expect(screen.queryByRole('navigation')).toBeNull();
  expect(SettingsService.GetAll).not.toHaveBeenCalled();
});

const workflow = (id: string, name: string, about: string) => Info.createFrom({ id, name, about, icon: '', source: 'builtin', group: 'Văn phòng', nodes: 2, types: [] });
const search = async (words: string) => fireEvent.change(await screen.findByRole('textbox', { name: 'Tìm tính năng hoặc quy trình' }), { target: { value: words } });

test('the first page finds a feature or a workflow, also when it is typed without marks', async () => {
  vi.mocked(WorkflowService.List).mockImplementation(() => answer([workflow('id-cards-to-table', 'Ảnh căn cước thành bảng Excel', ''), workflow('debt-report', 'Báo cáo công nợ', 'Ai còn nợ bao nhiêu')]));
  render(<App />);
  expect(await screen.findByRole('button', { name: 'Home' })).toBeTruthy();
  expect(await screen.findByRole('button', { name: /Ảnh căn cước thành bảng Excel/ })).toBeTruthy();
  await search('cccd');
  expect(screen.getAllByRole('button', { name: /Ảnh căn cước/ })).toHaveLength(1); // the job, not its workflow once more
  expect(screen.queryByRole('button', { name: /Dịch tài liệu/ })).toBeNull();
  await search('no cong');
  expect(screen.getByRole('listitem', { name: 'Báo cáo công nợ' })).toBeTruthy();
  await search('xyz');
  expect(screen.getByRole('status').textContent).toContain('xyz');
  fireEvent.click(screen.getByRole('button', { name: 'Xoá chữ đang tìm' }));
  expect(screen.getByRole('button', { name: /Dịch tài liệu/ })).toBeTruthy();
});

test('a computer that cannot read ID cards does not offer it', async () => {
  vi.mocked(WorkflowService.List).mockImplementation(() => answer([workflow('debt-report', 'Báo cáo công nợ', '')]));
  render(<App />);
  await search('cccd');
  expect(screen.getByRole('status').textContent).toContain('cccd');
});

test('the list of workflows can be searched', async () => {
  vi.mocked(WorkflowService.List).mockImplementation(() => answer([workflow('a', 'Báo cáo công nợ', ''), workflow('b', 'Gộp tệp thành PDF', '')]));
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Quy trình' }));
  fireEvent.change(await screen.findByRole('textbox', { name: 'Tìm quy trình' }), { target: { value: 'bao cao' } });
  expect(screen.getByRole('listitem', { name: 'Báo cáo công nợ' })).toBeTruthy();
  expect(screen.queryByRole('listitem', { name: 'Gộp tệp thành PDF' })).toBeNull();
});

test('says in the sidebar how much comes first today', async () => {
  const task = (id: number, group: string) => new Task({ id, title: `Việc ${id}`, state: 'todo', level: 'normal', group });
  vi.mocked(DailyService.View).mockImplementation(() => answer(new DailyView({ tasks: [task(1, 'now'), task(2, 'now'), task(3, 'later')] })));
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Hôm nay. 2 việc cần làm trước' }));
  expect(await screen.findByRole('heading', { level: 1, name: 'Hôm nay' })).toBeTruthy();
});

test('a click on a notification opens the report it is about', async () => {
  const handlers = new Map<string, (event: { data: unknown }) => void>();
  const on = vi.spyOn(Events, 'On').mockImplementation(((name: string, handle: never) => (handlers.set(name, handle), () => {})) as never);
  vi.mocked(DailyService.View).mockImplementation(() => answer(new DailyView({ tasks: [] })));
  vi.mocked(DailyService.Days).mockImplementation(() => answer([]));
  vi.mocked(DailyService.NoticeState).mockImplementation(() => answer('on'));
  render(<App />);
  await screen.findByRole('button', { name: 'Hôm nay' });
  act(() => handlers.get('daily.open')?.({ data: { report: '2026-12-30' } }));
  expect(await screen.findByRole('button', { name: 'Ngày: Thứ Tư, 30/12/2026' })).toBeTruthy();
  act(() => handlers.get('daily.open')?.({ data: { report: '' } }));
  expect(await screen.findByRole('heading', { level: 1, name: 'Hôm nay' })).toBeTruthy();
  on.mockRestore();
});
