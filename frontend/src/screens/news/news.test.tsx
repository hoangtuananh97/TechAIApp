import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { NewsView, SettingsService } from '../../api/localai/internal/api';
import * as Service from '../../api/localai/internal/api/newsservice';
import { Also, Filter, Grade, Item, Level, Paper, Period, Reviewed, Site, Summary, Topic } from '../../api/localai/internal/news';
import { ConfirmProvider } from '../../components/confirm-dialog';
import { ToastProvider } from '../../components/toast';
import { OpenModels } from '../../lib/open-models';
import { SettingsProvider } from '../../lib/settings-context';
import { howLongAgo } from './how-long-ago';
import { NewsProvider, useNews } from './news-context';
import { isFetching } from './news-store';
import { NewsScreen } from './news-screen';

vi.mock('../../api/localai/internal/api/newsservice');
vi.mock('../../api/localai/internal/api/settingsservice');

const answer = (data: unknown) => Promise.resolve({ ok: true, data, error: null }) as never;
const refusal = (code: string, message_vi: string) => Promise.resolve({ ok: false, data: null, error: { code, message_vi } }) as never;
const site = new Site({ id: 1, name: 'VnExpress', host: 'vnexpress.net', unseen: 1 });
const topic = new Topic({ id: 7, name: 'Lãi suất' });
const article = new Item({ id: 5, title: 'Lãi suất <b>giảm</b>', about: 'Giới thiệu', host: 'vnexpress.net', at: new Date().toISOString(), readable: true, sites: ['VnExpress'], topics: ['Lãi suất'] });
let view: NewsView;
let pictures = true;
const openModels = vi.fn();
/** Everything that is watched comes into view when the test says so. */
let look = () => {};

const Online = () => <i data-testid="online">{String(useNews(isFetching))}</i>;
const show = async () => {
  render(<ToastProvider><SettingsProvider><ConfirmProvider><OpenModels value={openModels}><NewsProvider><NewsScreen /><Online /></NewsProvider></OpenModels></ConfirmProvider></SettingsProvider></ToastProvider>);
  await screen.findByRole('heading', { level: 1 });
};
const press = async (name: string | RegExp) => fireEvent.click(await screen.findByRole('button', { name }));

beforeEach(() => {
  vi.resetAllMocks();
  const watched = new Set<() => void>();
  look = () => watched.forEach((tell) => tell());
  vi.stubGlobal('IntersectionObserver', class {
    tell = () => this.said([{ isIntersecting: true }]);
    constructor(private said: (seen: { isIntersecting: boolean }[]) => void) {}
    observe = () => void watched.add(this.tell);
    disconnect = () => void watched.delete(this.tell);
  });
  view = new NewsView({ sites: [site], topics: [topic], items: [article], unseen: 1, updated_at: new Date().toISOString() });
  vi.mocked(SettingsService.GetAll).mockImplementation(() => answer({ 'news.every_hours': 3, 'news.keep_days': 31, 'news.pictures': pictures }));
  vi.mocked(SettingsService.Set).mockImplementation(() => answer(true));
  vi.mocked(Service.View).mockImplementation(() => answer(view));
  vi.mocked(Service.Papers).mockImplementation(() => Promise.resolve([new Paper({ name: 'VnExpress', host: 'vnexpress.net' }), new Paper({ name: 'Tuổi Trẻ', host: 'tuoitre.vn' })]) as never);
  for (const call of [Service.Open, Service.SeenAll, Service.SaveTopic, Service.DropTopic, Service.Unfollow, Service.Update, Service.AllowMoved]) vi.mocked(call).mockImplementation(() => answer(true));
});

describe('the list', () => {
  it('opens the article on its website from the title, and shows markup only as text', async () => {
    await show();
    await press('Lãi suất <b>giảm</b>');
    expect(Service.Open).toHaveBeenCalledWith(5);
    expect(screen.getByRole('list', { name: 'Tin mới' }).querySelector('b')).toBeNull();
  });

  it('asks for the articles of a topic, and leaves a topic that is gone', async () => {
    await show();
    await press(/^Lãi suất$/);
    expect(vi.mocked(Service.View).mock.lastCall?.[0]).toEqual(new Filter({ topic: 7 }));
    view = new NewsView({ ...view, topics: [] });
    await press('Đánh dấu đã xem hết');
    expect(Service.SeenAll).toHaveBeenCalledWith(new Filter({ topic: 7 }));
    await waitFor(() => expect(vi.mocked(Service.View).mock.lastCall?.[0]).toEqual(new Filter()));
  });

  it('has a group for technology as long as a website of it is followed', async () => {
    view = new NewsView({ ...view, sites: [site, new Site({ id: 2, name: 'TechCrunch', tech: true, unseen: 2 }), new Site({ id: 3, name: 'The Verge', tech: true, unseen: 1 })] });
    await show();
    await press(/^Công nghệ\s*3/);
    expect(vi.mocked(Service.View).mock.lastCall?.[0]).toEqual(new Filter({ tech: true }));
    view = new NewsView({ ...view, sites: [site] });
    await press('Đánh dấu đã xem hết');
    await waitFor(() => expect(vi.mocked(Service.View).mock.lastCall?.[0]).toEqual(new Filter()));
    expect(screen.queryByRole('button', { name: /^Công nghệ/ })).toBeNull();
  });
});

describe('the most important news', () => {
  it('are those of the day at first, and of the week or month when the person wants them', async () => {
    await show();
    await screen.findByRole('list', { name: 'Tin mới' });
    expect(vi.mocked(Service.View).mock.lastCall?.[1]).toBe(Period.Day);
    fireEvent.click(screen.getByRole('radio', { name: 'Tuần' }));
    expect(await screen.findByText('Chọn từ tin hàng đầu của từng ngày trong 7 ngày qua')).toBeTruthy();
    expect(vi.mocked(Service.View).mock.lastCall?.[1]).toBe(Period.Week);
    view = new NewsView({ ...view, items: [] });
    fireEvent.click(screen.getByRole('radio', { name: 'Ngày' }));
    await press('Xem tháng');
    expect(vi.mocked(Service.View).mock.lastCall?.[1]).toBe(Period.Month);
    expect(await screen.findByText('Chưa có tin nào')).toBeTruthy();
  });

  it.each([
    [new Grade({ level: Level.Critical, score: 9.8 }), 'Nghiêm trọng', 'Theo điểm nguy hiểm 9,8/10 (CVSS) ghi trong bài'],
    [new Grade({ level: Level.High, words: 'stole' }), 'Cao', 'App ước tính mức nguy hiểm vì bài có chữ “stole”'],
    [new Grade({ level: Level.Medium, words: 'malware', by_ai: true }), 'Trung bình', 'AI trên máy ước tính mức nguy hiểm vì bài có chữ “malware”'],
  ])('say how serious they are, and why: %#', async (grade, label, why) => {
    view = new NewsView({ ...view, items: [new Item({ ...article, grade })] });
    await show();
    expect((await screen.findByText(label)).closest('[data-tip]')?.getAttribute('data-tip')).toBe(why);
  });

  it('name the other websites that tell the same, and open their articles', async () => {
    view = new NewsView({ ...view, items: [new Item({ ...article, also: [new Also({ id: 8, site: 'Tuổi Trẻ' }), new Also({ id: 9, site: 'Thanh Niên' })] })] });
    await show();
    expect(await screen.findByText('Hot · 3 trang cùng đưa')).toBeTruthy();
    await press('Mở bài trên Thanh Niên');
    expect(Service.Open).toHaveBeenCalledWith(9);
  });
});

describe('a label', () => {
  it('says hot only for news that several websites tell and that has no level', async () => {
    const also = [new Also({ id: 8, site: 'Tuổi Trẻ' })];
    view = new NewsView({ ...view, items: [new Item({ ...article, also, grade: new Grade({ level: Level.High, words: 'stole' }) }), new Item({ ...article, id: 6, title: 'Một trang' })] });
    await show();
    expect(await screen.findByText('2 trang cùng đưa')).toBeTruthy();
    expect(screen.queryByText(/^Hot/)).toBeNull();
  });
});

describe('the model looks at the news', () => {
  it('of the list that is shown, and says what came out', async () => {
    vi.mocked(Service.Review).mockImplementation(() => answer(new Reviewed({ read: 20, changed: 4 })));
    await show();
    await press(/^Lãi suất$/);
    await press('Nhờ AI xem lại');
    expect(Service.Review).toHaveBeenCalledWith(new Filter({ topic: 7 }), Period.Day);
    expect(await screen.findByText('AI đã xem 20 tin, 4 tin đổi nhãn hoặc thứ tự')).toBeTruthy();
    vi.mocked(Service.Review).mockImplementation(() => answer(new Reviewed()));
    await press('Nhờ AI xem lại');
    expect(await screen.findByText('AI đã xem hết các tin này rồi')).toBeTruthy();
  });

  it('can be stopped, and no summary is asked for meanwhile', async () => {
    const cancel = vi.fn();
    vi.mocked(Service.Review).mockImplementation(() => Object.assign(new Promise(() => {}), { cancel }) as never);
    await show();
    await press('Nhờ AI xem lại');
    expect(((await screen.findByRole('button', { name: 'Tóm tắt' })) as HTMLButtonElement).disabled).toBe(true);
    await press('Dừng');
    expect(cancel).toHaveBeenCalled();
    expect(await screen.findByRole('button', { name: 'Nhờ AI xem lại' })).toBeTruthy();
    expect(screen.queryByRole('alert')).toBeNull();
  });

  it('leads to the models when there is none', async () => {
    vi.mocked(Service.Review).mockImplementation(() => refusal('no_model', 'Bạn chưa có mô hình.'));
    await show();
    await press('Nhờ AI xem lại');
    expect(await screen.findByText('Bạn chưa có mô hình.')).toBeTruthy();
    await press('Mở trang Mô hình');
    expect(openModels).toHaveBeenCalled();
  });
});

describe('a picture', () => {
  const images = () => [...document.querySelectorAll('img')].map((one) => one.src);
  beforeEach(() => {
    pictures = true;
    view = new NewsView({ ...view, items: [new Item({ ...article, picture: true }), new Item({ ...article, id: 6, title: 'Không ảnh' })] });
    vi.mocked(Service.Picture).mockImplementation(() => answer('data:image/jpeg;base64,AAAA'));
  });

  it('is only asked for when its article comes into view, and only once', async () => {
    await show();
    await screen.findByText('Không ảnh');
    expect(Service.Picture).not.toHaveBeenCalled();
    await act(async () => { look(); look(); });
    expect(images()).toEqual(['data:image/jpeg;base64,AAAA']);
    expect(vi.mocked(Service.Picture).mock.calls).toEqual([[5]]);
  });

  it.each([[true, false], [false, true]])('that is kept: %s, so the app says that it is online: %s', async (kept, online) => {
    view = new NewsView({ ...view, items: [new Item({ ...article, picture: true, kept })] });
    vi.mocked(Service.Picture).mockImplementation(() => new Promise(() => {}) as never);
    await show();
    await screen.findByRole('list', { name: 'Tin mới' });
    await act(async () => look());
    expect(Service.Picture).toHaveBeenCalled();
    expect(screen.getByTestId('online').textContent).toBe(String(online));
  });

  it('leaves no hole when it cannot be shown, and says nothing about it', async () => {
    vi.mocked(Service.Picture).mockImplementation(() => refusal('page_refused', 'Không được.'));
    await show();
    await screen.findByText('Không ảnh');
    await act(async () => look());
    expect(images()).toEqual([]);
    expect(screen.queryByText('Không được.')).toBeNull();
  });

  it('is never asked for when the person does not want pictures', async () => {
    pictures = false;
    await show();
    await screen.findByText('Không ảnh');
    await act(async () => look());
    expect(Service.Picture).not.toHaveBeenCalled();
  });
});

describe('a summary', () => {
  it('is shown under its article when it is done', async () => {
    const summary = new Summary({ points: ['Lãi suất còn 5,2%.'], cut: true });
    vi.mocked(Service.Summarize).mockImplementation(() => {
      view = new NewsView({ ...view, items: [new Item({ ...article, summary })] });
      return answer(summary);
    });
    await show();
    await press('Tóm tắt');
    expect(await screen.findByText('Lãi suất còn 5,2%.')).toBeTruthy();
    expect(screen.getByText(/chỉ tóm tắt phần đầu/)).toBeTruthy();
  });

  it('can be stopped, and then nothing is said to be wrong', async () => {
    let end = (_: unknown) => {};
    const cancel = vi.fn();
    vi.mocked(Service.Summarize).mockReturnValue(Object.assign(new Promise((resolve) => (end = resolve)), { cancel }) as never);
    await show();
    await press('Tóm tắt');
    await press('Dừng');
    expect(cancel).toHaveBeenCalled();
    await act(async () => end({ ok: false, data: null, error: { code: 'stopped', message_vi: 'Đã dừng' } }));
    expect(screen.queryByRole('alert')).toBeNull();
    expect(screen.getByRole('button', { name: 'Tóm tắt' })).toBeTruthy();
  });

  it('leads to the models when there is none', async () => {
    vi.mocked(Service.Summarize).mockImplementation(() => refusal('no_model', 'Chưa có mô hình.'));
    await show();
    await press('Tóm tắt');
    expect((await screen.findByRole('alert')).textContent).toContain('Chưa có mô hình.');
    await press('Mở trang Mô hình');
    expect(openModels).toHaveBeenCalled();
  });
});

describe('the first time', () => {
  beforeEach(() => {
    view = new NewsView();
  });

  it('has nothing chosen, and follows only what the person chose', async () => {
    vi.mocked(Service.Follow).mockImplementation(() => answer({ site: 1, ask: '' }));
    await show();
    await screen.findByRole('checkbox', { name: /VnExpress/ });
    const boxes = screen.getAllByRole('checkbox');
    expect(boxes.map((box) => box.getAttribute('aria-checked') ?? String((box as HTMLInputElement).checked))).toEqual(['false', 'false', 'false', 'false']);
    expect((screen.getByRole('button', { name: 'Bắt đầu theo dõi' }) as HTMLButtonElement).disabled).toBe(true);
    fireEvent.click(boxes[1]!);
    await press('Bắt đầu theo dõi');
    await waitFor(() => expect(vi.mocked(Service.Follow).mock.calls).toEqual([['tuoitre.vn', false, []]]));
    expect(Service.SaveTopic).not.toHaveBeenCalled();
  });

  it('adds a suggested topic once, with words in both languages, also when a website cannot be followed', async () => {
    vi.mocked(Service.Follow).mockImplementation(() => refusal('page_no_answer', 'Trang này chưa trả lời.'));
    await show();
    fireEvent.click(await screen.findByRole('checkbox', { name: /VnExpress/ }));
    fireEvent.click(screen.getByRole('checkbox', { name: 'Bảo mật' }));
    await press('Bắt đầu theo dõi');
    await screen.findByText('Trang này chưa trả lời.');
    await press('Bắt đầu theo dõi');
    await waitFor(() => expect(Service.Follow).toHaveBeenCalledTimes(2));
    expect(vi.mocked(Service.SaveTopic).mock.calls).toEqual([[0, 'Bảo mật', expect.stringMatching(/an ninh mạng.*ransomware/)]]);
  });

  it.each([['Cho phép', 2], ['Huỷ', 1]])('asks before it opens another website: %s', async (choice, calls) => {
    vi.mocked(Service.Follow).mockImplementation((_address, _subdomains, also) => answer(also.length ? { site: 1, ask: '' } : { site: 0, ask: 'tin.example.vn' }));
    await show();
    fireEvent.click(await screen.findByRole('checkbox', { name: /VnExpress/ }));
    await press('Bắt đầu theo dõi');
    const dialog = await screen.findByRole('dialog');
    expect(dialog.textContent).toContain('tin.example.vn');
    await act(async () => fireEvent.click(within(dialog).getByRole('button', { name: choice })));
    expect(Service.Follow).toHaveBeenCalledTimes(calls);
    if (calls === 2) expect(Service.Follow).toHaveBeenLastCalledWith('vnexpress.net', false, ['tin.example.vn']);
  });
});

describe('what is followed', () => {
  it('offers the suggested topics that are not there yet', async () => {
    view = new NewsView({ ...view, topics: [new Topic({ id: 8, name: 'Bảo mật' })] });
    await show();
    await press('Cài đặt tin');
    expect(screen.queryByRole('button', { name: 'Bảo mật' })).toBeNull();
    await press('AI');
    await waitFor(() => expect(Service.SaveTopic).toHaveBeenCalledWith(0, 'AI', expect.stringContaining('trí tuệ nhân tạo')));
  });

  it('asks before it goes on at the new place of a website', async () => {
    view = new NewsView({ ...view, sites: [new Site({ ...site, error: 'news_outside', moved: 'moi.example.vn', reason_vi: 'Trang này đã chuyển.' })] });
    await show();
    await press('Cài đặt tin');
    expect(screen.getByText('Trang này đã chuyển.')).toBeTruthy();
    await press('Xem và cho phép');
    expect(Service.AllowMoved).not.toHaveBeenCalled();
    await press('Cho phép');
    await waitFor(() => expect(Service.AllowMoved).toHaveBeenCalledWith(1, 'moi.example.vn'));
  });

  it('keeps an address that cannot be followed in its field, and says why', async () => {
    vi.mocked(Service.Follow).mockImplementation(() => refusal('news_no_source', 'Trang này không có tin.'));
    await show();
    await press('Cài đặt tin');
    await press('Thêm trang');
    fireEvent.change(screen.getByRole('textbox', { name: 'Địa chỉ trang' }), { target: { value: 'example.vn' } });
    fireEvent.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Theo dõi' }));
    expect((await screen.findByRole('alert')).textContent).toBe('Trang này không có tin.');
    expect((screen.getByRole('textbox', { name: 'Địa chỉ trang' }) as HTMLInputElement).value).toBe('example.vn');
  });

  it('saves only a number of hours that fits', async () => {
    await show();
    await press('Cài đặt tin');
    fireEvent.click(screen.getByText('Nâng cao'));
    const field = screen.getByRole('textbox', { name: /Tự cập nhật sau mỗi/ });
    fireEvent.change(field, { target: { value: '90' } });
    fireEvent.change(field, { target: { value: '6' } });
    await waitFor(() => expect(vi.mocked(SettingsService.Set).mock.calls).toEqual([['news.every_hours', 6]]));
  });
});

it('says how long ago something was', () => {
  const now = new Date('2026-12-31T10:00:00Z');
  expect(['2026-12-31T09:59:40Z', '2026-12-31T09:35:00Z', '2026-12-31T07:00:00Z'].map((at) => howLongAgo(at, now))).toEqual(['Vừa xong', '25 phút trước', '3 giờ trước']);
  expect(howLongAgo('2026-12-31T10:05:00Z', now)).toBe('Vừa xong'); // a clock that runs ahead
});
