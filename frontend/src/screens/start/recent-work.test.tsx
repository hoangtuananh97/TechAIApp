import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, expect, test, vi } from 'vitest';
import { AppInfo, ChatService, ModelsService, KnowledgeService, PicturesService, PicturesView, ReportsService, SettingsService, SpeakService, SpeakView, SystemService, TranscriptService, TranslateService, WorkflowService } from '../../api/localai/internal/api';
import { Drawing } from '../../api/localai/internal/fashion';
import { Info, RunInfo, RunView } from '../../api/localai/internal/flow';
import { View } from '../../api/localai/internal/models';
import { App } from '../../app';

vi.mock('../../api/localai/internal/api/systemservice');
vi.mock('../../api/localai/internal/api/chatservice');
vi.mock('../../api/localai/internal/api/botsservice');
vi.mock('../../api/localai/internal/api/modelsservice');
vi.mock('../../api/localai/internal/api/settingsservice');
vi.mock('../../api/localai/internal/api/translateservice');
vi.mock('../../api/localai/internal/api/transcriptservice');
vi.mock('../../api/localai/internal/api/picturesservice');
vi.mock('../../api/localai/internal/api/workflowservice');
vi.mock('../../api/localai/internal/api/speakservice');
vi.mock('../../api/localai/internal/api/reportsservice');
vi.mock('../../api/localai/internal/api/knowledgeservice');

const answer = (data: unknown) => Promise.resolve({ ok: true, data, error: null }) as never;
const PHOTO = { id: 'a'.repeat(64), name: 'a.jpg', size: 9 };
const ran = (id: string, state: string, at: string) => ({ id, workflow: 'w', rev: 1, state, progress: 1, created_at: at, finished_at: at, files: 3, first: `${id}.jpg`, more: true });
const document = (id: string, state: string, at: string) => ({ id, name: `${id}.docx`, size: 9, source: 'en', target: 'vi', state, code: '', progress: 1, created_at: at });
const recording = { id: 'r', name: 'hop.mp3', state: 'done', code: '', language: 'vi', words: [], model: '', length_ms: 9000, done_ms: 9000, created_at: Date.parse('2026-12-03T00:00:00Z'), lines: 1, doubts: 0 };
const picture = new Drawing({ id: 'p', batch: 'b', kind: 'make', words: 'Ly cà phê', state: 'done', created_at: Date.parse('2026-12-02T00:00:00Z') * 1000 });
const text = { id: 't', source: 'vi', target: 'en', text: 'Chào bạn', state: 'done', created_at: '2026-11-20T00:00:00Z' };
const reading = (id: string, state: string, at: string) => ({ id, title: `Bài ${id}`, voice: 'Hải Đăng', state, code: '', saved: false, passing: false, lines: 2, read: 1, ms: 5000, created_at: at });
const report = { id: 's', template: 'Tồn kho', file: 'kho.xlsx', gone: false, seen_at: '2026-11-10T00:00:00Z' };
let runs: ReturnType<typeof ran>[] = [];

beforeEach(() => {
  vi.resetAllMocks();
  runs = [ran('moi', 'done', '2026-12-05T00:00:00Z'), ran('dang', 'running', '2026-12-06T00:00:00Z'), ran('cu', 'cancelled', '2026-12-01T00:00:00Z')];
  vi.mocked(ChatService.ListSessions).mockImplementation(() => answer([]));
  vi.mocked(ModelsService.GetModels).mockImplementation(() => answer(new View()));
  vi.mocked(SystemService.GetAppInfo).mockImplementation(() => answer(new AppInfo({ name: 'App thử', version: '1', os: 'darwin', problem: null })));
  vi.mocked(SystemService.GetStartAtLogin).mockImplementation(() => answer(false));
  vi.mocked(SettingsService.GetAll).mockImplementation(() => answer({ 'app.welcomed': true, 'ui.theme': 'light', 'network.offline_mode': false }));
  vi.mocked(TranslateService.ListDocuments).mockImplementation(() => answer([document('xong', 'done', '2026-12-04T00:00:00Z'), document('dung', 'paused', '2026-12-07T00:00:00Z')]));
  vi.mocked(TranscriptService.List).mockImplementation(() => answer([recording]));
  vi.mocked(TranslateService.ListTexts).mockImplementation(() => answer([text]));
  vi.mocked(KnowledgeService.List).mockImplementation(() => answer([{ id: 'k', name: 'Nội quy', about: '', asked: 2, asked_at: '2026-11-15T00:00:00Z' }]));
  vi.mocked(SpeakService.View).mockImplementation(() => answer(new SpeakView()));
  vi.mocked(SpeakService.List).mockImplementation(() => answer([reading('đang đọc', 'running', '2026-12-08T00:00:00Z'), reading('dở', 'stopped', '2026-11-12T00:00:00Z')]));
  vi.mocked(ReportsService.ListSeen).mockImplementation(() => answer([report]));
  vi.mocked(PicturesService.View).mockImplementation(() => answer(PicturesView.createFrom({ make: { drawings: [picture] }, edit: { drawings: [] } })));
  vi.mocked(WorkflowService.ListNodes).mockImplementation(() => answer([{ type: 'in.files', version: 1, title: 'Tệp', about: '', group: '', inputs: [], outputs: [], settings: [], can: { form: true } }]));
  vi.mocked(WorkflowService.List).mockImplementation(() => answer([Info.createFrom({ id: 'w', name: 'Quy trình ảnh', about: '', icon: '', source: 'builtin', group: '', nodes: 1, types: [] })]));
  vi.mocked(WorkflowService.Get).mockImplementation(() => answer({ graph: { format: 1, id: 'w', rev: 1, name: 'Quy trình ảnh', nodes: [{ id: 'f', type: 'in.files@1', params: {} }], edges: [] }, source: 'builtin', problems: [], models: [], form: [{ node: 'f', type: 'in.files@1', settings: {}, endings: ['.jpg'], many: true, max_size: 9 }] }));
  vi.mocked(WorkflowService.Questions).mockImplementation(() => answer([]));
  vi.mocked(WorkflowService.PictureNeeds).mockImplementation(() => answer([]));
  vi.mocked(WorkflowService.Thumb).mockImplementation(() => answer(''));
  vi.mocked(WorkflowService.ForgetFile).mockImplementation(() => answer(true));
  vi.mocked(WorkflowService.Runs).mockImplementation(() => answer(runs.map((one) => RunInfo.createFrom(one))));
  vi.mocked(WorkflowService.View).mockImplementation((id) => answer(RunView.createFrom({ ...runs.find((one) => one.id === id), options: { form: { f: [PHOTO] } }, nodes: [], errors: [] })));
  vi.mocked(WorkflowService.DeleteRun).mockImplementation((id) => {
    runs = runs.filter((one) => one.id !== id);
    return answer(true);
  });
});

const recent = async () => (await screen.findByText('Đã làm gần đây')).closest('section') as HTMLElement;
const names = (box: HTMLElement) => within(box).getAllByRole('listitem').map((row) => row.querySelector('b')?.textContent + ' ' + row.textContent).map((text) => ['Quy trình ảnh', 'xong.docx', 'dung.docx', 'hop.mp3', 'Ly cà phê', 'Chào bạn', 'Nội quy', 'Bài đang đọc', 'Bài dở', 'Tồn kho'].find((one) => text.includes(one)));
/** The page with the questions; while a run works the app shows that one instead. */
const openWorkflow = async () => {
  runs = runs.filter(({ state }) => state !== 'running');
  render(<App />);
  fireEvent.click(await screen.findByRole('button', { name: 'Quy trình' }));
  fireEvent.click(await screen.findByRole('button', { name: 'Dùng Quy trình ảnh' }));
  return (await screen.findByText('Lần chạy trước')).closest('section') as HTMLElement;
};

test('Home lists finished work of all features, the newest first, and nothing that stands under unfinished work', async () => {
  render(<App />);
  const box = await recent();
  await waitFor(() => expect(names(box)).toEqual(['Quy trình ảnh', 'xong.docx', 'hop.mp3']));
  fireEvent.click(within(box).getByRole('button', { name: 'Xem tất cả 9' }));
  expect(names(box)).toEqual(['Quy trình ảnh', 'xong.docx', 'hop.mp3', 'Ly cà phê', 'Quy trình ảnh', 'Chào bạn', 'Nội quy', 'Bài dở', 'Tồn kho']);
  expect(within(box).queryByText('dung.docx')).toBeNull();
  expect(screen.getByText('dung.docx')).toBeTruthy();
  expect(screen.getByText('Bài đang đọc')).toBeTruthy();
});

test('deleting all on Home takes the finished work of every feature and leaves the rest', async () => {
  for (const remove of [TranslateService.Delete, TranscriptService.Delete, PicturesService.Remove, TranslateService.DeleteText, KnowledgeService.ForgetAll, SpeakService.Delete, ReportsService.DeleteSeen]) vi.mocked(remove).mockImplementation(() => answer(true));
  render(<App />);
  const box = await recent();
  await waitFor(() => expect(names(box)).toEqual(['Quy trình ảnh', 'xong.docx', 'hop.mp3']));
  fireEvent.click(within(box).getByRole('button', { name: 'Xoá tất cả' }));
  const dialog = await screen.findByRole('alertdialog');
  expect(dialog.textContent).toContain('Xoá 9 việc');
  fireEvent.click(within(dialog).getByRole('button', { name: 'Xoá tất cả' }));
  await waitFor(() => expect(runs.map(({ id }) => id)).toEqual(['dang']));
  expect(vi.mocked(TranslateService.Delete).mock.calls.map(([id]) => id)).toEqual(['xong']);
  expect(vi.mocked(TranscriptService.Delete).mock.calls.map(([id]) => id)).toEqual(['r']);
  await waitFor(() => expect(vi.mocked(ReportsService.DeleteSeen).mock.calls.map(([id]) => id)).toEqual(['s']));
  expect(PicturesService.Remove).toHaveBeenCalledTimes(1);
  expect(vi.mocked(TranslateService.DeleteText).mock.calls.map(([id]) => id)).toEqual(['t']);
  expect(vi.mocked(KnowledgeService.ForgetAll).mock.calls.map(([id]) => id)).toEqual(['k']);
  expect(vi.mocked(SpeakService.Delete).mock.calls.map(([id]) => id)).toEqual(['dở']);
});

test('files are added to an earlier run, and files that were not run yet are only replaced after a yes', async () => {
  const box = await openWorkflow();
  expect(within(box).getByText('moi.jpg và 2 tệp nữa', { exact: false })).toBeTruthy();
  const [again] = within(box).getAllByRole('button', { name: /^Thêm tệp vào lần chạy/ });
  if (!again) throw new Error('no button');
  fireEvent.click(again);
  expect(await screen.findByRole('button', { name: 'Bỏ a.jpg' })).toBeTruthy();
  expect(screen.queryByRole('dialog')).toBeNull();

  vi.mocked(WorkflowService.PickFiles).mockImplementation(() => answer([{ ...PHOTO, id: 'b'.repeat(64), name: 'b.jpg' }]));
  fireEvent.click(screen.getByRole('button', { name: 'Chọn các tệp' }));
  expect(await screen.findByRole('button', { name: 'Bỏ b.jpg' })).toBeTruthy();
  fireEvent.click(again);
  const dialog = await screen.findByRole('dialog');
  fireEvent.click(within(dialog).getByRole('button', { name: 'Huỷ' }));
  expect(screen.getByRole('button', { name: 'Bỏ b.jpg' })).toBeTruthy();
  fireEvent.click(again);
  fireEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Thay' }));
  await waitFor(() => expect(screen.queryByRole('button', { name: 'Bỏ b.jpg' })).toBeNull());
  expect(screen.getByRole('button', { name: 'Bỏ a.jpg' })).toBeTruthy();
});

test('deleting all asks first and leaves the run that works', async () => {
  runs.push(ran('cu-hon', 'failed', '2026-11-30T00:00:00Z'));
  render(<App />);
  fireEvent.click((await within(await recent()).findAllByRole('button', { name: /^Mở lần chạy/ }))[0] as HTMLElement);
  const box = (await screen.findByText('Lần chạy trước')).closest('section') as HTMLElement;
  expect(within(box).queryByText('moi.jpg', { exact: false })).toBeNull(); // it is the one on the page
  fireEvent.click(within(box).getByRole('button', { name: 'Xoá tất cả' }));
  const dialog = await screen.findByRole('alertdialog');
  expect(dialog.textContent).toContain('Xoá 2 việc');
  expect(WorkflowService.DeleteRun).not.toHaveBeenCalled();
  fireEvent.click(within(dialog).getByRole('button', { name: 'Xoá tất cả' }));
  await waitFor(() => expect(vi.mocked(WorkflowService.DeleteRun).mock.calls.map(([id]) => id)).toEqual(['cu', 'cu-hon']));
  await waitFor(() => expect(within(box).getAllByRole('listitem')).toHaveLength(1));
});

test('files that went with a deleted run leave the form', async () => {
  const box = await openWorkflow();
  fireEvent.click(within(box).getAllByRole('button', { name: /^Thêm tệp vào lần chạy/ })[0] as HTMLElement);
  await screen.findByRole('button', { name: 'Bỏ a.jpg' });
  fireEvent.click(within(box).getAllByRole('button', { name: /^Xoá lần chạy/ })[0] as HTMLElement);
  fireEvent.click(within(await screen.findByRole('alertdialog')).getByRole('button', { name: 'Xoá' }));
  await waitFor(() => expect(screen.queryByRole('button', { name: 'Bỏ a.jpg' })).toBeNull());
});
