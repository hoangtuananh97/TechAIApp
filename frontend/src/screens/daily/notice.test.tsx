import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import * as Service from '../../api/localai/internal/api/dailyservice';
import * as Settings from '../../api/localai/internal/api/settingsservice';
import { Task, View } from '../../api/localai/internal/daily';
import { ConfirmProvider } from '../../components/confirm-dialog';
import { ToastProvider } from '../../components/toast';
import { SettingsProvider } from '../../lib/settings-context';
import { DailyProvider } from './daily-context';
import { DailyScreen } from './daily-screen';

vi.mock('../../api/localai/internal/api/dailyservice');
vi.mock('../../api/localai/internal/api/settingsservice');

const answer = (data: unknown) => Promise.resolve({ ok: true, data, error: null }) as never;
const task = (more: Partial<Task> = {}) => new Task({ id: 1, title: 'Gửi báo giá', kind: 'other', level: 'normal', state: 'todo', group: 'now', day: '2027-01-04', time: '15:00', due_by: 'said', ...more });
const ASK = 'Nhắc bạn khi tới giờ?';

let tasks: Task[];
let settings: Record<string, unknown>;
let state: string;
const show = async (report?: string) => {
  render(<ToastProvider><SettingsProvider><ConfirmProvider><DailyProvider><DailyScreen report={report} onReport={vi.fn()} /></DailyProvider></ConfirmProvider></SettingsProvider></ToastProvider>);
  await screen.findByRole(report ? 'switch' : 'region', { name: report ? 'Nhắc việc bằng thông báo của máy' : /^Cần làm/ });
  await waitFor(() => expect(Service.NoticeState).toHaveBeenCalled());
  await new Promise((done) => setTimeout(done));
};
const press = (name: string) => fireEvent.click(screen.getByRole('button', { name }));
const notices = () => screen.getByRole<HTMLButtonElement>('switch', { name: 'Nhắc việc bằng thông báo của máy' });

beforeEach(() => {
  vi.resetAllMocks();
  tasks = [task()];
  state = 'off';
  settings = { 'daily.auto_report': true, 'daily.report_at': '17:30', 'daily.keep_days': 365, 'daily.notify_asked': false, 'daily.morning_at': '08:30', 'daily.notify_before': 15 };
  vi.mocked(Settings.GetAll).mockImplementation(() => answer(settings));
  vi.mocked(Settings.Set).mockImplementation(() => answer(true));
  vi.mocked(Service.View).mockImplementation(() => answer(new View({ tasks, notes: [] })));
  vi.mocked(Service.Days).mockImplementation(() => answer([]));
  vi.mocked(Service.NoticeState).mockImplementation(() => answer(state));
  vi.mocked(Service.SwitchNotices).mockImplementation((on) => answer((state = on ? 'on' : 'off')));
});

describe('the offer to remind', () => {
  it('is made once there is a task with an hour, and not again after a no', async () => {
    await show();
    expect(await screen.findByText(ASK)).toBeTruthy();
    press('Không cần');
    await waitFor(() => expect(screen.queryByText(ASK)).toBeNull());
    expect(vi.mocked(Settings.Set).mock.calls).toEqual([['daily.notify_asked', true]]);
    expect(Service.SwitchNotices).not.toHaveBeenCalled();
  });

  it('turns the notices on', async () => {
    await show();
    await screen.findByText(ASK);
    press('Nhắc tôi');
    await waitFor(() => expect(screen.queryByText(ASK)).toBeNull());
    expect(vi.mocked(Service.SwitchNotices).mock.calls).toEqual([[true]]);
    expect(vi.mocked(Settings.Set).mock.calls).toEqual([['daily.notify_asked', true]]);
  });

  it('says so when the system does not let the app', async () => {
    vi.mocked(Service.SwitchNotices).mockImplementation(() => answer('refused'));
    await show();
    await screen.findByText(ASK);
    press('Nhắc tôi');
    expect(await screen.findByText(/Máy đang chặn thông báo/)).toBeTruthy();
  });

  it.each<[string, () => void]>([
    ['nothing has an hour', () => (tasks = [task({ time: '' })])],
    ['the hour is an idea of the AI', () => (tasks = [task({ due_by: 'ai' })])],
    ['it is done', () => (tasks = [task({ state: 'done' })])],
    ['it was answered before', () => (settings['daily.notify_asked'] = true)],
    ['it is on', () => (state = 'on')],
    ['it cannot work here', () => (state = 'unavailable')],
  ])('is not made when %s', async (_, set) => {
    set();
    await show();
    expect(screen.queryByText(ASK)).toBeNull();
  });
});

describe('the switch', () => {
  it('turns the notices on, and then offers the hours', async () => {
    await show('2027-01-04');
    expect(screen.queryByRole('textbox', { name: 'Nhắc việc buổi sáng lúc' })).toBeNull();
    fireEvent.click(notices());
    expect(await screen.findByRole('textbox', { name: 'Nhắc việc buổi sáng lúc' })).toBeTruthy();
    expect(notices().getAttribute('aria-checked')).toBe('true');
    press('Nâng cao');
    expect(screen.getByRole('textbox', { name: 'Nhắc trước giờ hẹn (phút)' })).toBeTruthy();
    fireEvent.click(notices());
    await waitFor(() => expect(notices().getAttribute('aria-checked')).toBe('false'));
  });

  it('tells where to allow them when the system refuses', async () => {
    state = 'refused';
    await show('2027-01-04');
    expect(screen.getByText(/Máy đang chặn thông báo/)).toBeTruthy();
    expect(notices().disabled).toBe(false);
  });

  it('is locked where they do not work, and says why', async () => {
    state = 'unavailable';
    await show('2027-01-04');
    expect(screen.getByText('Máy này không hiện được thông báo của app.')).toBeTruthy();
    expect(notices().disabled).toBe(true);
  });
});
