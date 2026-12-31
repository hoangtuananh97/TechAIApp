// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
// The states of the knowledge sets for check-screens.mjs: name, what differs on the Go side, how to get there.
import { sendEvent } from './fake-chats.mjs';
import { modelsView } from './fake-models.mjs';
import { ALIKE, ALIKE_SEVERAL, ASKED, fakeKnowledge, LONG_SET, REPLIES, UNREAD } from './fake-knowledge.mjs';

const know = (more) => ({ knowledge: fakeKnowledge(more) });
const button = (page, name) => page.getByRole('button', { name, exact: typeof name === 'string' });
const open = (page) => page.getByRole('navigation').first().getByRole('button', { name: 'Bộ tri thức' }).click();
const enter = (name = 'Vận hành kho') => async (page) => {
  await open(page);
  await button(page, new RegExp(`^${name}`)).click();
  await page.getByRole('heading', { level: 1, name }).waitFor();
};
const then = (first, next) => async (page, state) => {
  await first(page, state);
  await next(page, state);
};
const typeQuestion = async (page, text) => {
  await page.getByRole('textbox', { name: 'Câu hỏi cho bộ này' }).fill(text);
  await page.keyboard.press('Enter');
};
const ask = (text = 'Khi nào phải gọi khách xác nhận địa chỉ?') => then(enter(), async (page) => {
  await typeQuestion(page, text);
  await page.waitForTimeout(150);
});
const search = (text) => then(enter(), async (page) => {
  await button(page, 'Tìm chữ').click();
  await page.keyboard.type(text);
  await page.waitForTimeout(400);
});
const refused = (code, message_vi) => ({ refuse: { 'KnowledgeService.Ask': { code, message_vi } } });
const more = (item) => async (page) => {
  await button(page, 'Thêm lựa chọn cho Vận hành kho').click();
  if (item) await page.getByRole('menuitem', { name: item }).click();
};
const FINDER = 'embeddinggemma-300m-q8';
/** meaning: what differs in how documents are searched. finder: what differs about the suggested model. */
const finding = (meaning = {}, finder = { installed: true, used_for: ['embed'] }, view = {}) => ({
  ...know({ meaning: { ...fakeKnowledge().meaning, model: FINDER, sets: [{ set: 'kho', pieces: 420, ready: 420 }], ...meaning } }),
  models: modelsView({ changes: { [FINDER]: finder }, ...view }),
});
const part = (more) => ({ sets: [{ set: 'kho', pieces: 420, ready: 163 }], ...more });
const ways = then(open, (page) => button(page, 'Cách tìm').click());
const both = then(ways, (page) => page.getByRole('radio', { name: 'Tìm theo chữ và ý nghĩa' }).click());
const add = (page) => button(page, 'Thêm tài liệu').first().click();

export const KNOWLEDGE_VIEWS = [
  ['knowledge-list', know(), open],
  ['knowledge-empty', know({ sets: [] }), open],
  ['knowledge-list-failed', { refuse: { 'KnowledgeService.List': 'Có lỗi ngoài dự kiến. Bạn thử lại giúp nhé.' } }, open],
  ['knowledge-create', know(), then(open, (page) => button(page, 'Tạo bộ mới').click())],
  ['knowledge-created', know(), then(open, async (page) => {
    await button(page, 'Tạo bộ mới').click();
    await page.keyboard.type('Nhà cung cấp');
    await page.keyboard.press('Enter');
    await page.getByText('Bộ này chưa có tài liệu nào').waitFor();
  })],
  ['knowledge-set', know(), enter()],
  ['knowledge-set-long-name', know({ sources: { dai: [...UNREAD, ...fakeKnowledge().sources.kho] } }), enter(LONG_SET)],
  ['knowledge-bad-source', know({ sources: { kho: [...UNREAD, ...fakeKnowledge().sources.kho] } }), enter()],
  ['knowledge-only-bad', know({ sources: { kho: UNREAD } }), enter()],
  ['knowledge-adding', { ...know(), never: ['KnowledgeService.AddFiles'] }, then(enter(), async (page) => {
    await add(page);
    await sendEvent(page, 'knowledge.adding', { set: 'kho', name: 'Hội thảo khách hàng miền Nam quý bốn, bản quét đầy đủ cả hai buổi.pdf', file: 3, files: 5 });
  })],
  ['knowledge-adding-first', { ...know(), never: ['KnowledgeService.AddFiles'] }, then(enter('Dự án cửa hàng Quận 7'), async (page) => {
    await add(page);
    await sendEvent(page, 'knowledge.adding', { set: 'trong', name: 'mat-bang.pdf', file: 1, files: 1 });
  })],
  ['knowledge-added', know(), then(enter(), async (page) => {
    await add(page);
    await page.getByRole('status').filter({ hasText: 'Đã thêm' }).waitFor();
  })],
  ['knowledge-alike', know({ added: ALIKE }), then(enter(), (page) => add(page))],
  ['knowledge-alike-several', know({ added: ALIKE_SEVERAL }), then(enter(), (page) => add(page))],
  ['knowledge-alike-replaced', know({ added: ALIKE }), then(enter(), async (page) => {
    await add(page);
    await button(page, 'Thay bản cũ').click();
    await page.getByRole('status').filter({ hasText: 'Đã thay' }).waitFor();
  })],
  ['knowledge-many-sources', know({ sources: { kho: Array.from({ length: 6 }, (_, i) => fakeKnowledge().sources.kho.map((one) => ({ ...one, id: `${one.id}-${i}` }))).flat() } }), then(enter(), async (page) => {
    const last = button(page, /^Bỏ/).last();
    const list = page.locator('main .overflow-y-auto .overflow-y-auto');
    await list.hover();
    await page.mouse.wheel(0, 5000);
    await page.waitForFunction((e) => e.scrollTop > 0 && e.scrollTop + e.clientHeight >= e.scrollHeight - 1, await list.elementHandle());
    if (await page.locator('main > .overflow-y-auto').evaluate((e) => e.scrollHeight > e.clientHeight)) throw new Error('the page scrolls as well as the list');
    await last.waitFor();
  })],
  ['knowledge-old-source', know({ sources: { kho: fakeKnowledge().sources.kho.map((one, i) => ({ ...one, old: i < 2 })) } }), enter()],
  ['knowledge-asking', { ...know(), never: ['KnowledgeService.Ask'] }, ask()],
  ['knowledge-stopped', { ...know(), never: ['KnowledgeService.Ask'] }, then(ask(), (page) => button(page, 'Dừng trả lời').click())],
  ['knowledge-answer', know(), ask()],
  ['knowledge-citation-tooltip', know(), then(ask(), (page) => button(page, /^Nguồn 3/).hover())],
  ['knowledge-piece', know(), then(ask(), (page) => button(page, /^Nguồn 3/).click())],
  ['knowledge-several', know({ replies: [REPLIES.found, REPLIES.nothing, REPLIES.dropped] }), then(ask(), async (page) => {
    await typeQuestion(page, 'Giá thuê kho năm sau là bao nhiêu?');
    await page.getByText('Không thấy trong bộ này').waitFor();
    await typeQuestion(page, 'Ai phụ trách việc gọi khách, và nếu người đó nghỉ thì ai làm thay trong những ngày cuối năm khi đơn nhiều gấp đôi ngày thường?');
    await page.waitForTimeout(150);
  })],
  ['knowledge-not-found', know({ replies: [REPLIES.nothing] }), ask('Giá thuê kho năm sau là bao nhiêu?')],
  ['knowledge-no-model', { ...know(), ...refused('no_model', 'Trên máy chưa có mô hình nào để làm việc này. Bạn hãy tải một mô hình trước nhé.') }, ask()],
  ['knowledge-no-memory', { ...know(), ...refused('no_memory', 'Máy đang không đủ bộ nhớ trống. Bạn hãy đóng bớt chương trình khác rồi thử lại.') }, ask()],
  ['knowledge-ask-failed', { ...know(), ...refused('engine', 'Mô hình bị lỗi giữa chừng. Bạn thử lại giúp nhé.') }, ask()],
  ['knowledge-question-too-long', know(), then(enter(), (page) => page.getByRole('textbox', { name: 'Câu hỏi cho bộ này' }).fill('Khi nào phải gọi khách xác nhận địa chỉ? '.repeat(52)))],
  ['knowledge-asked', know({ answers: { kho: ASKED } }), then(enter(), (page) => button(page, 'Xem tất cả 4').click())],
  ['knowledge-forget', know({ answers: { kho: ASKED } }), then(enter(), (page) => button(page, /^Xoá câu hỏi/).first().click())],
  ['knowledge-answers-failed', { ...know(), refuse: { 'KnowledgeService.Answers': 'Có lỗi ngoài dự kiến. Bạn thử lại giúp nhé.' } }, enter()],
  ['knowledge-search-start', know(), search('')],
  ['knowledge-search', know(), search('xac nhan dia chi')],
  ['knowledge-search-piece', know(), then(search('xac nhan dia chi'), (page) => page.getByRole('main').getByRole('listitem').last().getByRole('button').click())],
  ['knowledge-search-none', know(), search('khong co chu nay')],
  ['knowledge-menu', know(), then(enter(), more())],
  ['knowledge-rename', know(), then(enter(), more('Đổi tên và mô tả'))],
  ['knowledge-ways', know(), ways],
  ['knowledge-ways-both', know(), both],
  ['knowledge-ways-getting', finding({ model: '' }, { download: { id: FINDER, state: 'running', bytes_done: 120_000_000, bytes_total: 333_590_944, speed: 9_000_000 } }), ways],
  ['knowledge-ways-none', finding({ model: '' }, {}, { best: [] }), both],
  ['knowledge-ways-used', finding(), then(ways, (page) => button(page, 'Nâng cao').click())],
  ['knowledge-ways-preparing', finding(part({ working: true })), then(enter(), more('Cách tìm trong tài liệu'))],
  ['knowledge-preparing', finding(part({ working: true })), enter()],
  ['knowledge-prepare-failed', finding(part({ failed: true })), enter()],
  ['knowledge-full', finding(part({ full: true })), enter()],
  ['knowledge-delete', know(), then(enter(), more('Xoá bộ này'))],
  ['knowledge-drop', know(), then(enter(), (page) => button(page, 'Bỏ bang-ke-kho-thang-12.xlsx khỏi bộ').click())],
];
