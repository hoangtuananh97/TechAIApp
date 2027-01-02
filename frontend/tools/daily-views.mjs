// The states of the page for the work of the day, for check-screens.mjs: name, what differs on the Go side, how to get there.
import { fakeDaily, LONG_TASKS, MANY, TASKS, withReport } from './fake-daily.mjs';

const daily = (more) => ({ daily: fakeDaily(more) });
const button = (page, name) => page.getByRole('button', { name, exact: typeof name === 'string' });
const open = (page) => page.getByRole('navigation').first().getByRole('button', { name: /^Hôm nay/ }).click();
const then = (first, next) => async (page, state) => {
  await first(page, state);
  await next(page, state);
};
const openReport = then(open, (page) => button(page, 'Báo cáo công việc').click());
const box = (page) => page.getByRole('textbox', { name: 'Hôm nay bạn cần làm gì?' });
const column = (page, name) => page.getByRole('region', { name });
const card = (page, name) => page.getByRole('listitem').filter({ has: button(page, name) });
/** Holds a card over another column with a real mouse. */
const hold = async (page, name, to) => {
  // Nothing may scroll meanwhile, or another card lies under the mouse.
  await card(page, name).getByText(/^Hạn|^Quá hạn/).hover();
  await page.mouse.down();
  for (let i = 0; i < 2; i++) await column(page, to).getByRole('heading').first().hover(); // the browser tells of a drag only from the second move on
};

export const DAILY_VIEWS = [
  ['daily-none', daily({ tasks: [] }), open],
  ['daily-board', daily(), open],
  ['daily-board-failed', { refuse: { 'DailyService.View': 'Có lỗi ngoài dự kiến. Bạn thử lại giúp nhé.' } }, open],
  ['daily-typed', daily(), then(open, (page) => box(page).fill('Gọi kho\nSửa slide\nMai họp với phòng kế toán lúc 9 giờ'))],
  ['daily-voice-opening', daily(), then(open, async (page) => {
    await page.evaluate(() => (navigator.mediaDevices.getUserMedia = () => new Promise(() => {})));
    await button(page, 'Nói thay cho gõ').click();
    await page.getByRole('timer').getByText('3').waitFor();
  })],
  ['daily-voice-waiting', daily(), then(open, async (page) => {
    await page.evaluate(() => (navigator.mediaDevices.getUserMedia = () => new Promise(() => {})));
    await button(page, 'Nói thay cho gõ').click();
    await page.getByText('Micro sắp xong').waitFor();
  })],
  ['daily-sorting', daily({ notes: [{ id: 1, text: 'Mai gửi báo giá cho anh Nam lúc 3 giờ chiều, thứ sáu họp team, sửa slide', state: 'waiting' }] }), open],
  ['daily-plain', daily({ notes: [{ id: 1, text: 'gọi kho', state: 'plain' }] }), open],
  ['daily-long', daily({ tasks: LONG_TASKS }), open],
  ['daily-many', daily({ tasks: MANY }), open],
  ['daily-dragging', daily(), then(open, (page) => hold(page, 'Gửi báo giá cho anh Nam', /^Đang làm/))],
  ['daily-dropped', daily(), then(open, async (page) => {
    await hold(page, 'Gửi báo giá cho anh Nam', /^Đang làm/);
    await page.mouse.up();
    await column(page, /^Đang làm/).getByRole('button', { name: 'Gửi báo giá cho anh Nam', exact: true }).waitFor();
  })],
  ['daily-menu', daily(), then(open, (page) => button(page, 'Thêm lựa chọn cho Gửi báo giá cho anh Nam').click())],
  ['daily-level', daily(), then(open, (page) => button(page, 'Ưu tiên: Cao').first().click())],
  ['daily-new', daily(), then(open, (page) => button(page, 'Thêm một việc').click())],
  ['daily-edit', daily(), then(open, (page) => button(page, 'Gửi báo giá cho anh Nam').click())],
  ['daily-edit-wrong', daily(), then(open, async (page) => {
    await button(page, 'Thêm một việc').click();
    await page.getByRole('textbox', { name: 'Ngày', exact: true }).fill('31/2/2027');
    await page.getByRole('textbox', { name: 'Giờ', exact: true }).fill('25');
  })],
  ['daily-drop', daily(), then(open, async (page) => {
    await button(page, 'Thêm lựa chọn cho Gửi báo giá cho anh Nam').click();
    await page.getByRole('menuitem', { name: 'Xoá việc' }).click();
  })],
  ['daily-report', daily(withReport(TASKS)), openReport],
  ['daily-report-stale', daily(withReport(TASKS, { stale: true })), openReport],
  ['daily-report-long', daily(withReport(LONG_TASKS)), openReport],
  ['daily-report-none', daily(), openReport],
  ['daily-report-empty', daily(withReport([], { overview: '' })), openReport],
  ['daily-report-days', daily(withReport(TASKS)), then(openReport, (page) => button(page, /^Ngày: /).click())],
  ['daily-report-settings', daily(withReport([], { overview: '' })), then(openReport, async (page) => {
    await button(page, 'Nâng cao').click();
    await page.getByRole('textbox', { name: 'Giờ viết báo cáo' }).fill('25');
    await page.getByRole('textbox', { name: /^Giữ việc đã xong/ }).fill('3');
    await page.getByRole('heading', { level: 1 }).click();
  })],
  ['daily-notice-offer', { ...daily(), settings: { 'daily.notify_asked': false } }, open],
  ...['on', 'refused', 'unavailable'].map((notices) => [`daily-notice-${notices}`, daily({ ...withReport([], { overview: '' }), notices }), then(openReport, (page) => button(page, 'Nâng cao').click())]),
  ['daily-start-none', daily({ tasks: [] }), async () => {}],
  ['daily-start-report', daily({ report_day: '2027-01-04' }), async () => {}],
];
