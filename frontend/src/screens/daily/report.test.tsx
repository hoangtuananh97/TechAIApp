import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { useState } from 'react';
import { beforeEach, expect, it, vi } from 'vitest';
import { Clipboard, Events } from '@wailsio/runtime';
import * as Service from '../../api/localai/internal/api/dailyservice';
import * as Settings from '../../api/localai/internal/api/settingsservice';
import { Line, Report, View } from '../../api/localai/internal/daily';
import { ConfirmProvider } from '../../components/confirm-dialog';
import { ToastProvider } from '../../components/toast';
import { SettingsProvider } from '../../lib/settings-context';
import { placeTime } from '../../lib/time-zone';
import { DailyProvider, useDailyStore } from './daily-context';
import { DailyScreen } from './daily-screen';
import type { DailyStore } from './daily-store';

vi.mock('../../api/localai/internal/api/dailyservice');
vi.mock('../../api/localai/internal/api/settingsservice');
vi.mock('@wailsio/runtime', async (original) => ({ ...(await original<object>()), Clipboard: { SetText: vi.fn() }, Events: { On: vi.fn() } }));

const today = placeTime(new Date()).day;
const PAST = '2026-12-30';
const answer = (data: unknown) => Promise.resolve({ ok: true, data, error: null }) as never;
const line = (title: string, more: Partial<Line> = {}) => new Line({ title, kind: 'other', level: 'normal', ...more });

const heard = new Set<(event: { data: unknown }) => void>();
/** Go tells that the tasks or reports changed. */
const changed = () => act(async () => heard.forEach((handle) => handle({ data: null })));

let reports: Record<string, Report>;
let settings: Record<string, unknown>;
let store: DailyStore;
const Peek = () => ((store = useDailyStore()), null);
function Page({ first }: { first?: string }) {
  const [report, setReport] = useState(first);
  return <DailyScreen report={report} onReport={setReport} />;
}
const show = async (first: string | undefined = today) => {
  render(<ToastProvider><SettingsProvider><ConfirmProvider><DailyProvider><Page first={first} /><Peek /></DailyProvider></ConfirmProvider></SettingsProvider></ToastProvider>);
  await screen.findByRole('button', { name: first ? /^Ngày: / : 'Báo cáo công việc' });
};
const press = async (name: string | RegExp) => fireEvent.click(await screen.findByRole('button', { name }));
const part = (name: string) => screen.getByRole('region', { name });
const field = (name: string | RegExp) => screen.getByRole<HTMLInputElement>('textbox', { name });
const type = (name: string | RegExp, value: string) => fireEvent.change(field(name), { target: { value } });

beforeEach(() => {
  vi.resetAllMocks();
  heard.clear();
  vi.mocked(Events.On).mockImplementation(((_: string, handle: (event: { data: unknown }) => void) => {
    heard.add(handle);
    return () => heard.delete(handle);
  }) as never);
  reports = {
    [today]: new Report({ day: today, overview: 'Hôm nay bạn đã gọi kho.', done: [line('Gọi kho', { reason: 'Xong lúc 10:20' })], late: [line('Nộp thuế', { level: 'urgent', reason: 'Quá hạn 2 ngày' })], open: [], doing: [], tomorrow: [line('Nộp thuế')], made_at: new Date().toISOString() }),
    [PAST]: new Report({ day: PAST, done: [line('Đón con')], doing: [], late: [], open: [], tomorrow: [], made_at: new Date().toISOString() }),
  };
  settings = { 'daily.auto_report': true, 'daily.report_at': '17:30', 'daily.keep_days': 365 };
  vi.mocked(Settings.GetAll).mockImplementation(() => answer(settings));
  vi.mocked(Settings.Set).mockImplementation(() => answer(true));
  vi.mocked(Service.View).mockImplementation(() => answer(new View({ tasks: [], notes: [] })));
  vi.mocked(Service.Days).mockImplementation(() => answer(Object.keys(reports).sort().reverse()));
  vi.mocked(Service.Report).mockImplementation((day) => answer(reports[day]));
  vi.mocked(Service.NoticeState).mockImplementation(() => answer('off'));
  vi.mocked(Service.Text).mockImplementation((day) => answer(`Báo cáo ${day}`));
  vi.mocked(Service.Write).mockImplementation((day) => ((reports[day] = new Report({ ...(reports[day] ?? reports[PAST]), day, stale: false })), answer(true)));
});

it('has the parts that are not empty, and says how much is in them', async () => {
  await show();
  expect(await screen.findByText('Hôm nay bạn đã gọi kho.')).toBeTruthy();
  expect(within(part('Đã xong (1)')).getByText('Gọi kho')).toBeTruthy();
  expect(within(part('Quá hạn (1)')).getByText('Quá hạn 2 ngày')).toBeTruthy();
  expect(within(part('Quá hạn (1)')).getByText('Gấp')).toBeTruthy();
  expect(within(part('Nên làm ngày mai')).getByText('Nộp thuế')).toBeTruthy();
  expect(screen.queryByRole('region', { name: /^Chưa làm|^Đang làm/ })).toBeNull();
});

it('copies the report as the app writes it', async () => {
  await show();
  await press('Chép báo cáo');
  await waitFor(() => expect(Clipboard.SetText).toHaveBeenCalledWith(`Báo cáo ${today}`));
});

it('is offered to be written again only when something changed', async () => {
  await show();
  await screen.findByText('Gọi kho');
  expect(screen.queryByRole('button', { name: 'Viết lại' })).toBeNull();
  reports[today] = new Report({ ...reports[today], stale: true });
  await changed();
  await press('Viết lại');
  await waitFor(() => expect(screen.queryByRole('button', { name: 'Viết lại' })).toBeNull());
  expect(vi.mocked(Service.Write).mock.calls).toEqual([[today]]);
});

it('shows an earlier day', async () => {
  await show();
  await press(/^Ngày: Hôm nay/);
  fireEvent.click(screen.getByRole('menuitemradio', { name: 'Thứ Tư, 30/12/2026' }));
  expect(await screen.findByText('Đón con')).toBeTruthy();
});

it('says when the report of today comes, and writes it at once when asked', async () => {
  delete reports[today];
  await show();
  expect(await screen.findByText(/17:30/)).toBeTruthy();
  expect(screen.queryByRole('button', { name: 'Chép báo cáo' })).toBeNull();
  await press('Viết ngay');
  expect(await screen.findByText('Đón con')).toBeTruthy();
});

it('does not promise a report when it is switched off', async () => {
  delete reports[today];
  settings['daily.auto_report'] = false;
  await show();
  expect(await screen.findByText('Chưa có báo cáo hôm nay')).toBeTruthy();
  expect(screen.queryByText(/17:30/)).toBeNull();
  expect(screen.queryByRole('textbox', { name: 'Giờ viết báo cáo' })).toBeNull();
});

it('takes the hour when it is finished, never half of it', async () => {
  await show();
  type('Giờ viết báo cáo', '1');
  type('Giờ viết báo cáo', '16h');
  expect(Settings.Set).not.toHaveBeenCalled();
  fireEvent.keyDown(field('Giờ viết báo cáo'), { key: 'Enter' });
  await waitFor(() => expect(vi.mocked(Settings.Set).mock.calls).toEqual([['daily.report_at', '16:00']]));
  type('Giờ viết báo cáo', '25');
  fireEvent.blur(field('Giờ viết báo cáo'));
  expect(await screen.findByText('Giờ này chưa đúng. Ví dụ: 15:00')).toBeTruthy();
  expect(Settings.Set).toHaveBeenCalledTimes(1);
});

it('keeps old work until the number of days is finished', async () => {
  await show();
  await press('Nâng cao');
  type(/^Giữ việc đã xong/, '9'); // on the way to 90; with 9 stored the app would delete what is older
  type(/^Giữ việc đã xong/, '90');
  expect(Settings.Set).not.toHaveBeenCalled();
  fireEvent.blur(field(/^Giữ việc đã xong/));
  await waitFor(() => expect(vi.mocked(Settings.Set).mock.calls).toEqual([['daily.keep_days', 90]]));
  type(/^Giữ việc đã xong/, '3');
  fireEvent.blur(field(/^Giữ việc đã xong/));
  expect(await screen.findByText('Từ 7 đến 3650')).toBeTruthy();
  expect(Settings.Set).toHaveBeenCalledTimes(1);
});

it('opens from the board and leads back to it', async () => {
  await show('');
  await press('Báo cáo công việc');
  expect(await screen.findByText('Gọi kho')).toBeTruthy();
  await press('Quay lại');
  expect(await screen.findByRole('region', { name: /^Cần làm/ })).toBeTruthy();
});

/** unread: today's report, until the page says that the person saw it. */
const unread = () => {
  let seen = false;
  vi.mocked(Service.View).mockImplementation(() => answer(new View({ tasks: [], notes: [], report_day: seen ? '' : today })));
  vi.mocked(Service.See).mockImplementation(() => ((seen = true), heard.forEach((handle) => handle({ data: null })), answer(true)));
};

it('tells the start page that the report was read', async () => {
  vi.spyOn(document, 'hasFocus').mockReturnValue(true);
  unread();
  await show();
  await screen.findByText('Gọi kho');
  await waitFor(() => expect(store.state.view).toMatchObject({ data: { report_day: '' } }));
  expect(vi.mocked(Service.See).mock.calls).toEqual([[today]]);
});

it('does not count as read in a window nobody looks at', async () => {
  const focus = vi.spyOn(document, 'hasFocus').mockReturnValue(false);
  unread();
  await show();
  await screen.findByText('Gọi kho');
  await changed();
  expect(Service.See).not.toHaveBeenCalled();
  focus.mockReturnValue(true);
  fireEvent.focus(window);
  await waitFor(() => expect(store.state.view).toMatchObject({ data: { report_day: '' } }));
});
