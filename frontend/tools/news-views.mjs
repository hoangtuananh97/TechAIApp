// The states of the news for check-screens.mjs: name, what differs on the Go side, how to get there.
import { sendEvent } from './fake-chats.mjs';
import { fakeNews, TECHNOLOGY, TROUBLE } from './fake-news.mjs';

const news = (more) => ({ news: fakeNews(more) });
const button = (page, name) => page.getByRole('button', { name, exact: typeof name === 'string' });
const open = (page) => page.getByRole('navigation').first().getByRole('button', { name: 'Tin mới' }).click();
const then = (first, next) => async (page, state) => {
  await first(page, state);
  await next(page, state);
};
const follow = then(open, async (page) => {
  await button(page, 'Cài đặt tin').click();
  await page.getByRole('heading', { level: 1, name: 'Cài đặt tin' }).waitFor();
});
const none = news({ sites: [], topics: [], items: [], more: false });
const refused = (code, message_vi) => ({ ...news(), refuse: { 'NewsService.Summarize': { code, message_vi } } });
const review = then(open, (page) => button(page, 'Nhờ AI xem lại').click());
const summarize = then(open, (page) => button(page, 'Tóm tắt').first().click());

export const NEWS_VIEWS = [
  ['news-first', none, open],
  ['news-first-chosen', none, then(open, async (page) => {
    await page.getByRole('checkbox', { name: /VnExpress/ }).click();
    await page.getByRole('textbox', { name: 'Chủ đề quan tâm (không bắt buộc)' }).fill('Lãi suất');
  })],
  ['news-first-ask', news({ sites: [], topics: [], items: [], ask: 'tin.example.vn' }), then(open, async (page) => {
    await page.getByRole('checkbox', { name: /VnExpress/ }).click();
    await button(page, 'Bắt đầu theo dõi').click();
    await page.getByRole('dialog').waitFor();
  })],
  ['news-list', news(), open],
  ['news-list-failed', { refuse: { 'NewsService.View': 'Có lỗi ngoài dự kiến. Bạn thử lại giúp nhé.' } }, open],
  ['news-topic', news(), then(open, (page) => button(page, /^Lãi suất/).click())],
  ['news-topic-none', news({ topics: [{ id: 3, name: 'Bóng đá nữ', words: '', unseen: 0 }] }), then(open, (page) => button(page, /^Bóng đá nữ/).click())],
  ['news-technology', { news: TECHNOLOGY }, then(open, (page) => button(page, /^Công nghệ/).click())],
  ['news-week', news(), then(open, (page) => page.getByRole('radio', { name: 'Tuần' }).click())],
  ['news-none', news({ items: [], more: false }), open],
  ['news-none-month', news({ items: [], more: false }), then(open, (page) => button(page, 'Xem tháng').click())],
  ['news-review-working', { ...news(), never: ['NewsService.Review'] }, then(review, (page) => sendEvent(page, 'news.review', { done: 5, of: 20 }))],
  ['news-review-done', news(), then(review, (page) => page.getByText('AI đã xem 20 tin, 4 tin đổi nhãn hoặc thứ tự').waitFor())],
  ['news-review-no-model', { ...news(), refuse: { 'NewsService.Review': { code: 'no_model', message_vi: 'Bạn chưa có mô hình để trò chuyện. Mở trang Mô hình để tải một mô hình.' } } }, review],
  ['news-working', news(), then(open, (page) => sendEvent(page, 'news.state', { working: true }))],
  ['news-trouble', { news: TROUBLE }, open],
  ['news-summary', news(), then(summarize, (page) => page.getByText('Lãi suất cho vay mua nhà chưa thay đổi.').waitFor())],
  ['news-summary-cut', news(), then(open, (page) => button(page, 'Xem tóm tắt').click())],
  ['news-summary-working', { ...news(), never: ['NewsService.Summarize'] }, summarize],
  ['news-summary-no-model', refused('no_model', 'Bạn chưa có mô hình để trò chuyện. Mở trang Mô hình để tải một mô hình.'), summarize],
  ['news-summary-failed', refused('page_refused', 'Trang này không cho app đọc.'), summarize],
  ['news-follow', news(), follow],
  ['news-follow-trouble', { news: TROUBLE }, follow],
  ['news-follow-none', news({ sites: fakeNews().sites.slice(0, 1), topics: [] }), follow],
  ['news-follow-advanced', news(), then(follow, async (page) => {
    await page.getByText('Nâng cao', { exact: true }).click();
    await page.getByRole('textbox', { name: /Giữ tin trong/ }).scrollIntoViewIfNeeded();
  })],
  ['news-topic-dialog', news(), then(follow, (page) => button(page, 'Sửa Lãi suất').click())],
  ['news-site-dialog', news(), then(follow, (page) => button(page, 'Thêm trang').click())],
  ['news-site-ask', news({ ask: 'tin.example.vn' }), then(follow, async (page) => {
    await button(page, 'Thêm trang').click();
    await page.keyboard.type('example.vn');
    await page.keyboard.press('Enter');
    await page.getByText('tin.example.vn').waitFor();
  })],
  ['news-site-drop', news(), then(follow, (page) => button(page, 'Bỏ theo dõi VnExpress').click())],
  ['news-moved', { news: TROUBLE }, then(follow, (page) => button(page, 'Xem và cho phép').click())],
  ['news-in-settings', news(), async (page) => {
    await page.getByRole('button', { name: 'Cài đặt', exact: true }).click();
    await page.getByRole('navigation', { name: 'Mục cài đặt' }).getByRole('button', { name: 'Tin mới' }).click();
    await button(page, 'Thêm trang').waitFor();
  }],
  ['news-network-log', news(), async (page) => {
    await page.getByRole('contentinfo').getByRole('button').first().click();
    await page.getByText('vnexpress.net (6 lần)').waitFor();
  }],
];
