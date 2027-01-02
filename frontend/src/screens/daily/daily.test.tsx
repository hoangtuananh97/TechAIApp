import { act, createEvent, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import * as Service from '../../api/localai/internal/api/dailyservice';
import * as Settings from '../../api/localai/internal/api/settingsservice';
import { Edit, Note, Task, View } from '../../api/localai/internal/daily';
import { ConfirmProvider } from '../../components/confirm-dialog';
import { ToastProvider } from '../../components/toast';
import { SettingsProvider } from '../../lib/settings-context';
import { DailyProvider, useDailyStore } from './daily-context';
import { DailyScreen } from './daily-screen';
import { readHour } from '../../lib/read-hour';
import { TodayCard } from '../start/today-card';
import type { DailyStore } from './daily-store';

vi.mock('../../api/localai/internal/api/dailyservice');
vi.mock('../../api/localai/internal/api/settingsservice');

type Ears = { onWords: (words: string, send: boolean) => void };
let ears: Ears;
const listen = vi.fn();
vi.mock('../../voice/use-dictation', () => ({ useDictation: (options: Ears) => ((ears = options), { state: 'off', count: null, loading: false, meter: { current: null }, start: listen, end: vi.fn() }) }));

const answer = (data: unknown) => Promise.resolve({ ok: true, data, error: null }) as never;
const refusal = (message_vi: string) => Promise.resolve({ ok: false, data: null, error: { code: 'daily_gone', message_vi } }) as never;
const task = (id: number, title: string, more: Partial<Task> = {}) => new Task({ id, title, kind: 'other', level: 'normal', state: 'todo', group: 'later', ...more });

let view: View;
let store: DailyStore;
const Peek = () => ((store = useDailyStore()), null);
const show = async () => {
  render(<ToastProvider><SettingsProvider><ConfirmProvider><DailyProvider><DailyScreen onReport={vi.fn()} /><Peek /></DailyProvider></ConfirmProvider></SettingsProvider></ToastProvider>);
  await screen.findByRole('region', { name: /^Cần làm/ });
};
const column = (name: string) => screen.getByRole('region', { name: new RegExp(`^${name}`) });
const card = (title: string) => screen.getByRole('button', { name: title }).closest('li') as HTMLElement;
const titles = (name: string) => within(column(name)).queryAllByRole('listitem').map((one) => one.querySelector('button')?.textContent);
const box = () => screen.getByRole<HTMLTextAreaElement>('textbox', { name: 'Hôm nay bạn cần làm gì?' });
const press = async (name: string | RegExp) => fireEvent.click(await screen.findByRole('button', { name }));
const settle = () => act(async () => void (await new Promise((done) => setTimeout(done))));

/** What the browser hands from one place to another. */
const carried = (types: string[] = []) => ({ types, effectAllowed: '', dropEffect: '', setData(type: string) { types.push(type); }, getData: () => '' });
const drag = (title: string, to: HTMLElement) => {
  const dataTransfer = carried();
  fireEvent.dragStart(card(title), { dataTransfer });
  fireEvent.dragEnter(to, { dataTransfer });
  fireEvent.dragOver(to, { dataTransfer });
  fireEvent.drop(to, { dataTransfer });
  const from = screen.queryByRole('button', { name: title })?.closest('li');
  if (from) fireEvent.dragEnd(from, { dataTransfer });
};

beforeEach(() => {
  vi.resetAllMocks();
  view = new View({ tasks: [task(1, 'Gửi báo giá', { group: 'now', reason: 'Hạn hôm nay 15:00', due_by: 'said', day: '2027-01-04', time: '15:00', said: 'chiều nay gửi báo giá' }), task(2, 'Gọi kho'), task(3, 'Sửa slide', { state: 'doing', group: 'now' }), task(4, 'In tài liệu', { state: 'done', group: '', reason: 'Xong lúc 10:20' })], notes: [] });
  vi.mocked(Service.View).mockImplementation(() => answer(view));
  vi.mocked(Service.NoticeState).mockImplementation(() => answer('unavailable'));
  vi.mocked(Settings.GetAll).mockImplementation(() => answer({}));
  for (const call of [Service.Add, Service.Create]) vi.mocked(call).mockImplementation(() => answer(9));
  for (const call of [Service.Save, Service.Accept, Service.Move, Service.Rank, Service.Drop, Service.Again]) vi.mocked(call).mockImplementation(() => answer(true));
});

describe('adding work', () => {
  it('sends all lines at once with Enter, and empties the box', async () => {
    await show();
    fireEvent.change(box(), { target: { value: 'gọi kho\nsửa slide' } });
    fireEvent.keyDown(box(), { key: 'Enter', shiftKey: true });
    fireEvent.keyDown(box(), { key: 'Enter', isComposing: true }); // Vietnamese is still being typed
    expect(Service.Add).not.toHaveBeenCalled();
    fireEvent.keyDown(box(), { key: 'Enter' });
    await waitFor(() => expect(box().value).toBe(''));
    expect(vi.mocked(Service.Add).mock.calls).toEqual([['gọi kho\nsửa slide']]);
  });

  it('keeps the words when they could not be stored', async () => {
    vi.mocked(Service.Add).mockImplementation(() => refusal('Đoạn này dài quá.'));
    await show();
    fireEvent.change(box(), { target: { value: 'gọi kho' } });
    await press('Thêm');
    expect(await screen.findByText('Đoạn này dài quá.')).toBeTruthy();
    expect(box().value).toBe('gọi kho');
  });

  it('sends spoken words, or leaves them in the box to be changed', async () => {
    await show();
    await press('Nói thay cho gõ');
    expect(listen).toHaveBeenCalledOnce();
    act(() => ears.onWords('mai gọi kho', false));
    expect(box().value).toBe('mai gọi kho');
    expect(Service.Add).not.toHaveBeenCalled();
    act(() => ears.onWords('sửa slide', true));
    await settle();
    expect(vi.mocked(Service.Add).mock.calls).toEqual([['mai gọi kho\nsửa slide']]);
    expect(box().value).toBe('');
  });

  it('takes one task as it was filled in, without the model', async () => {
    await show();
    await press('Thêm một việc');
    const form = within(screen.getByRole('dialog'));
    fireEvent.change(form.getByRole('textbox', { name: 'Tên việc' }), { target: { value: 'Ký hợp đồng' } });
    fireEvent.change(form.getByRole('textbox', { name: 'Ngày' }), { target: { value: '5/1/2027' } });
    fireEvent.change(form.getByRole('textbox', { name: 'Giờ' }), { target: { value: '9h30' } });
    fireEvent.click(form.getByRole('button', { name: 'Lưu' }));
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
    expect(vi.mocked(Service.Create).mock.calls).toEqual([[new Edit({ title: 'Ký hợp đồng', kind: 'other', level: 'normal', day: '2027-01-05', time: '09:30' })]]);
    expect(Service.Add).not.toHaveBeenCalled();
  });

  it('shows what waits for the model, and lets it try again what it could not read', async () => {
    view = new View({ ...view, notes: [new Note({ id: 5, text: 'mai họp', state: 'waiting' }), new Note({ id: 6, text: 'gọi kho', state: 'plain' })] });
    await show();
    expect(screen.getByText('Đang sắp xếp…')).toBeTruthy();
    expect(screen.getByText('mai họp')).toBeTruthy();
    await press('Sắp xếp lại');
    expect(vi.mocked(Service.Again).mock.calls).toEqual([[6]]);
  });
});

it.each([['9', '09:00'], ['9h', '09:00'], ['9:05', '09:05'], ['21h30', '21:30'], ['24:00', ''], ['9:75', ''], ['chín', '']])('reads the hour %s as %s', (typed, hour) => expect(readHour(typed)).toBe(hour));

describe('moving a task', () => {
  it('by dragging it into another column', async () => {
    await show();
    drag('Gọi kho', column('Đang làm'));
    expect(titles('Đang làm')).toContain('Gọi kho'); // at once
    await settle();
    expect(vi.mocked(Service.Move).mock.calls).toEqual([[2, 'doing']]);
  });

  it('asks for nothing when it is dropped where it was, outside, or when something else is dropped', async () => {
    await show();
    drag('Gọi kho', column('Cần làm'));
    fireEvent.dragStart(card('Gọi kho'), { dataTransfer: carried() });
    fireEvent.dragEnd(card('Gọi kho'), { dataTransfer: carried() });
    const over = createEvent.dragOver(column('Đang làm'), { dataTransfer: carried(['text/plain']) });
    fireEvent(column('Đang làm'), over);
    fireEvent.drop(column('Đang làm'), { dataTransfer: carried(['text/plain']) });
    await settle();
    expect(over.defaultPrevented).toBe(false);
    expect(Service.Move).not.toHaveBeenCalled();
  });

  it('puts it back and says why when that could not be stored', async () => {
    vi.mocked(Service.Move).mockImplementation(() => refusal('Việc này không còn nữa.'));
    await show();
    drag('Gọi kho', column('Đã xong'));
    expect(titles('Đã xong')).toContain('Gọi kho');
    expect(await screen.findByText('Việc này không còn nữa.')).toBeTruthy();
    expect(titles('Cần làm')).toContain('Gọi kho');
    expect(titles('Đã xong')).not.toContain('Gọi kho');
  });

  it('leaves the cards alone while one is dragged, and shows what is new afterwards', async () => {
    await show();
    const held = card('Gọi kho');
    fireEvent.dragStart(held, { dataTransfer: carried() });
    view = new View({ tasks: [task(7, 'Việc mới')] });
    act(() => store.onChanged());
    await settle();
    expect(card('Gọi kho')).toBe(held);
    fireEvent.dragEnd(held, { dataTransfer: carried() });
    expect(await screen.findByRole('button', { name: 'Việc mới' })).toBeTruthy();
  });

  it('with the keys keeps the focus and tells where it went', async () => {
    vi.mocked(Service.Move).mockImplementation((id, state) => {
      view = new View({ tasks: view.tasks.map((one) => (one.id === id ? new Task({ ...one, state, group: 'now' }) : one)) });
      return answer(true);
    });
    await show();
    const title = screen.getByRole('button', { name: 'Gọi kho' });
    title.focus();
    fireEvent.keyDown(title, { key: 'ArrowLeft', altKey: true }); // there is nothing to the left
    fireEvent.keyDown(title, { key: 'ArrowRight' });
    expect(Service.Move).not.toHaveBeenCalled();
    fireEvent.keyDown(title, { key: 'ArrowRight', altKey: true });
    await settle();
    expect(vi.mocked(Service.Move).mock.calls).toEqual([[2, 'doing']]);
    expect(document.activeElement).toBe(screen.getByRole('button', { name: 'Gọi kho' }));
    expect(screen.getByText('Đã chuyển “Gọi kho” sang cột Đang làm')).toBeTruthy();
  });

  it('with its menu', async () => {
    await show();
    await press('Thêm lựa chọn cho Gọi kho');
    expect(document.activeElement).toBe(screen.getByRole('menuitem', { name: 'Sửa việc' }));
    fireEvent.click(screen.getByRole('menuitem', { name: 'Chuyển sang Đã xong' }));
    await settle();
    expect(vi.mocked(Service.Move).mock.calls).toEqual([[2, 'done']]);
  });

  it('in the order in which the person did it', async () => {
    const answers: (() => void)[] = [];
    vi.mocked(Service.Move).mockImplementation(() => new Promise((done) => answers.push(() => done({ ok: true, data: true, error: null } as never))) as never);
    await show();
    void store.move(2, 'doing');
    void store.move(2, 'done');
    await settle();
    expect(Service.Move).toHaveBeenCalledTimes(1);
    expect(titles('Đã xong')).toContain('Gọi kho');
    await act(async () => answers[0]?.());
    await settle();
    expect(titles('Đã xong')).toContain('Gọi kho'); // the first answer does not take the second move back
    expect(vi.mocked(Service.Move).mock.calls).toEqual([[2, 'doing'], [2, 'done']]);
  });
});

describe('the priority', () => {
  it('is changed from its label, and back when that could not be stored', async () => {
    view = new View({ tasks: [task(1, 'Gọi kho', { level: 'high' })] });
    vi.mocked(Service.Rank).mockImplementation(() => refusal('Không được.'));
    await show();
    await press('Ưu tiên: Cao');
    expect(screen.getAllByRole('menuitemradio').map((one) => `${one.textContent} ${one.getAttribute('aria-checked')}`)).toEqual(['Gấp false', 'Cao true', 'Vừa false', 'Thấp false']);
    fireEvent.click(screen.getByRole('menuitemradio', { name: 'Gấp' }));
    expect(screen.getByRole('button', { name: 'Ưu tiên: Gấp' })).toBeTruthy();
    expect(await screen.findByText('Không được.')).toBeTruthy();
    expect(screen.getByRole('button', { name: 'Ưu tiên: Cao' })).toBeTruthy();
    expect(vi.mocked(Service.Rank).mock.calls).toEqual([[1, 'urgent']]);
  });

  it('moves the task up at once, from the menu too', async () => {
    vi.mocked(Service.Rank).mockImplementation(() => {
      view = new View({ tasks: [task(2, 'Gọi kho', { level: 'urgent', group: 'now' }), ...view.tasks.filter(({ id }) => id !== 2)] });
      return answer(true);
    });
    await show();
    expect(titles('Cần làm')).toEqual(['Gửi báo giá', 'Gọi kho']);
    await press('Thêm lựa chọn cho Gọi kho');
    fireEvent.click(screen.getByRole('menuitemradio', { name: 'Gấp' }));
    await waitFor(() => expect(titles('Cần làm')).toEqual(['Gọi kho', 'Gửi báo giá']));
  });

  it('is said in words, also when it has no label', async () => {
    view = new View({ tasks: ['urgent', 'high', 'normal', 'low'].map((level, i) => task(i + 1, `Việc ${level}`, { level })) });
    await show();
    for (const [level, word] of [['urgent', 'Gấp'], ['high', 'Cao'], ['normal', 'Vừa'], ['low', 'Thấp']]) {
      const told = card(`Việc ${level}`);
      expect(told.textContent + [...told.querySelectorAll('[aria-label]')].map((one) => one.getAttribute('aria-label')).join()).toContain(`Ưu tiên: ${word}`);
    }
    expect(within(card('Việc normal')).queryByRole('button', { name: /^Ưu tiên/ })).toBeNull();
  });
});

describe('a day the model had an idea of', () => {
  it('can be accepted or changed, and is not offered for other tasks', async () => {
    view = new View({ tasks: [task(1, 'Sửa slide', { due_by: 'ai', day: '2027-01-08', reason: 'AI gợi ý: thứ Sáu 08/01', group: 'next' }), task(2, 'Gọi kho', { due_by: 'said', day: '2027-01-08', reason: 'Hạn thứ Sáu 08/01', group: 'next' })] });
    vi.mocked(Service.Accept).mockImplementation(() => {
      view = new View({ tasks: view.tasks.map((one) => new Task({ ...one, due_by: 'person', reason: 'Hạn thứ Sáu 08/01' })) });
      return answer(true);
    });
    await show();
    expect(screen.getAllByRole('button', { name: 'Đồng ý' })).toHaveLength(1);
    await press('Đồng ý');
    await waitFor(() => expect(screen.queryByText(/^AI gợi ý/)).toBeNull());
    expect(Service.Accept).toHaveBeenCalledWith(1);
  });
});

it('opens a task to change it, with the words it came from', async () => {
  await show();
  await press('Gửi báo giá');
  const form = within(screen.getByRole('dialog'));
  expect(form.getByText('“chiều nay gửi báo giá”')).toBeTruthy();
  fireEvent.click(form.getByRole('button', { name: 'Bỏ hạn' }));
  fireEvent.click(form.getByRole('button', { name: 'Lưu' }));
  await waitFor(() => expect(Service.Save).toHaveBeenCalledWith(new Edit({ id: 1, title: 'Gửi báo giá', kind: 'other', level: 'normal', day: '', time: '' })));
});

it('asks before it deletes a task', async () => {
  await show();
  await press('Thêm lựa chọn cho Gọi kho');
  fireEvent.click(screen.getByRole('menuitem', { name: 'Xoá việc' }));
  expect(Service.Drop).not.toHaveBeenCalled();
  fireEvent.click(within(await screen.findByRole('alertdialog')).getByRole('button', { name: 'Xoá việc' }));
  await waitFor(() => expect(Service.Drop).toHaveBeenCalledWith(2));
});

it('looks again when the person comes back to the window', async () => {
  await show();
  const before = vi.mocked(Service.View).mock.calls.length;
  fireEvent.focus(window);
  await waitFor(() => expect(vi.mocked(Service.View).mock.calls.length).toBe(before + 1));
});

describe('the card on the start page', () => {
  const start = async () => {
    const open = vi.fn();
    render(<ToastProvider><DailyProvider><TodayCard onOpen={open} /></DailyProvider></ToastProvider>);
    await settle();
    return open;
  };
  it('says how much comes first', async () => {
    const open = await start();
    expect(screen.getByText('2 việc cần làm trước')).toBeTruthy();
    await press('Mở việc hôm nay');
    expect(open.mock.calls).toEqual([[]]);
  });
  it('invites somebody without tasks', async () => {
    view = new View();
    await start();
    expect(screen.getByText('Hôm nay bạn cần làm gì?')).toBeTruthy();
  });
  it('has the report that nobody has read yet', async () => {
    view = new View({ ...view, report_day: '2027-01-04' });
    const open = await start();
    await press('Xem báo cáo');
    expect(open).toHaveBeenCalledWith('2027-01-04');
  });
});
