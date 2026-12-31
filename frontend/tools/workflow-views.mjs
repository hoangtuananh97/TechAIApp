// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
// The states of the workflow pages for check-screens.mjs: name, what differs on the Go side, how to get there.
import { assistViews } from './assist-views.mjs';
import { sendEvent } from './fake-chats.mjs';
import { modelsView } from './fake-models.mjs';
import { editPack, fakePictures } from './fake-pictures.mjs';
import { LACKS, opened, TWO_SUMS } from './fake-reports.mjs';
import { ALL_READY, CARDS, done, fakeWorkflows, firstOf, MEETING, mine, NEEDS, OUTFIT_OUTPUTS, OUTFITS, outfitRun, PICK, QUESTION, run, RUNS, SHOP, TO_TABLE } from './fake-workflows.mjs';

const models = modelsView({ changes: { 'gemma-4-e2b-q4': { installed: true, used_for: ['chat'] }, 'whisper-large-v3-q8': { installed: true, used_for: ['speech'] } } });
const READER = 'paddleocr-vl-1.8';
const PHOTOS = [{ id: 'a1', name: 'hoa-don-vai.jpg', size: 286_000 }, { id: 'a2', name: 'phieu-quan-ca-phe.jpg', size: 94_000 }, { id: 'a3', name: 'hoa-don-0121.pdf', size: 41_000 }];
const photos = (change, more) => ({ models: modelsView({ changes: { 'gemma-4-e2b-q4': { installed: true, used_for: ['chat'] }, [READER]: change } }), workflows: fakeWorkflows({ picked: PHOTOS, ...more }) });
const SIDES = Array.from({ length: 25 }, (_, i) => ({ id: `c${i}`, name: `can-cuoc-${String(Math.floor(i / 2) + 1).padStart(2, '0')}-mat-${i % 2 ? 'sau' : 'truoc'}.jpg`, size: 2_100_000 + i * 37_000 }));
const flows = (more) => ({ models, workflows: fakeWorkflows(more) });
const button = (page, name) => page.getByRole('button', { name, exact: typeof name === 'string' });
export const open = (page) => page.getByRole('navigation').first().getByRole('button', { name: /^Quy trình/ }).click();
const use = (name) => async (page) => {
  await open(page);
  await button(page, `Dùng ${name}`).click();
  await page.getByRole('heading', { level: 1, name }).waitFor();
};
export const edit = (name) => async (page) => {
  await open(page);
  await button(page, `Mở các ô của ${name}`).click();
  await page.locator('.react-flow__node').first().waitFor();
  await page.waitForTimeout(300);
};
const CLIPS = 'Phối đồ và quay clip';
const outfits = (more, now) => ({ ...flows({ graphs: ALL_READY, outputs: OUTFIT_OUTPUTS, ...more }), ...now && { pictures: fakePictures({ now: { id: 'flow-1', ...now }, preview: now.place === 'outfits/film' ? 'shop-live-clip-5.jpg' : 'shop-live-4.jpg' }) } });
const DRESSING = outfits({ runs: [outfitRun('running', { dress: { state: 'running', items: 3, done: 2 } })], outputs: firstOf('dress', 'o', 2) }, { stage: 'draw', step: 4, of: 6, shown: 4, place: 'outfits/dress' });
const FILMING = outfits({ runs: [outfitRun('running', { dress: { items: 3, done: 3 }, check: {}, pictures: {}, film: { state: 'running', items: 2, done: 1 } })], outputs: firstOf('film', 'v', 1) }, { stage: 'draw', step: 5, of: 8, shown: 5, place: 'outfits/film' });
const PICKING = outfits({ runs: [outfitRun('waiting_confirm', { dress: { items: 3, done: 3 }, check: { state: 'asking', done: 0 } }, { finished_at: undefined })], questions: [PICK] });
const without = (change) => outfits({ needs: NEEDS.map((one) => ({ ...one, ...change(one) })) });
const settle = (page) => page.waitForTimeout(500);
const cards = (more) => photos({ installed: true, used_for: ['ocr'] }, { graphs: [CARDS], ...more });
/** Made-up people: the numbers start with 000, which no place has. */
const PEOPLE = { kind: 'table', data: {
  columns: ['Số căn cước', 'Mã số thuế', 'Họ tên', 'Ngày sinh', 'Giới tính', 'Quốc tịch', 'Quê quán / Nơi đăng ký khai sinh', 'Nơi thường trú / Nơi cư trú', 'Ngày cấp', 'Ngày hết hạn', 'Độ tin cậy (%)', 'Đã đối chiếu', 'Cần xem lại', 'Tệp ảnh'],
  rows: [['NGUYỄN THỊ MẪU', 'Nữ', '0001900000'], ['TRẦN VĂN THỬ', 'Nam', '0000900000'], ['LÊ HOÀNG PHƯƠNG THẢO MẪU', 'Nữ', '0001950000']].flatMap(([name, sex, number], i) => [
    [`${number}18`, `${number}18`, name, '1990-01-15', sex, 'Việt Nam', 'Xã Mẫu, Huyện Thử, Hà Nội', `Số ${i + 1} Đường Mẫu, Phường Thử Nghiệm, Thành phố Hà Nội`, '2021-06-01', 'Không thời hạn', 95, 'số căn cước, họ tên (chưa đối chiếu dấu), ngày sinh, giới tính', null, `can-cuoc-0${i + 1}-mat-truoc.jpg, can-cuoc-0${i + 1}-mat-sau.jpg`],
    [`${number}25`, null, name, '1985-01-15', sex, 'Việt Nam', null, null, null, '2030-01-15', 61, null, 'Thiếu mặt sau; Năm sinh không khớp số căn cước', `can-cuoc-1${i}-mat-truoc.jpg`],
  ]),
} };
const CARDS_DONE = cards({ outputs: { table: { b: PEOPLE }, show: { result: { kind: 'file', data: { id: 'cards.xlsx', name: 'Căn cước.xlsx', size: 9_400 } } } }, runs: [run('cards-done', CARDS.id, 'done', { options: { form: { files: SIDES } }, nodes: done(CARDS, { read: { items: 25, done: 25 } }) })] });
const CARDS_MANY = cards({ ...CARDS_DONE.workflows, runs: [...CARDS_DONE.workflows.runs, ...['done', 'cancelled', 'failed', 'done'].map((state, i) => run(`cards-${i}`, CARDS.id, state, { created_at: `2026-12-1${8 - i}T15:0${i}:00+07:00`, finished_at: `2026-12-1${8 - i}T15:0${i + 1}:20+07:00`, options: { form: { files: SIDES.slice(i, i + 1 + (i % 3)) } } }))] });
const folder = async (page) => { await use(CARDS.name)(page); await button(page, 'Chọn thư mục').click(); await page.waitForTimeout(200); };
const MINE = 'Biên bản họp giao ban';
const READY = 'Biên bản cuộc họp';
const TABLE = 'Nhiều giấy tờ thành một bảng';
const node = (page, id) => page.locator(`.react-flow__node[data-id="${id}"]`);
const pick = (id, tab, graph = MINE) => async (page) => {
  await edit(graph)(page);
  await node(page, id).click({ position: { x: 60, y: 16 } });
  if (tab) await page.getByRole('tab', { name: tab }).click();
  await page.waitForTimeout(150);
};
const sheet = (picked) => ({ models, workflows: fakeWorkflows({ graphs: ALL_READY, picked: [{ id: 'a1', name: 'Bán hàng 2026.xlsx', size: 418_000 }] }), reports: { picked } });
const chosen = async (page) => { await use('Báo cáo kinh doanh')(page); await button(page, 'Chọn tệp').first().click(); await button(page, 'Bỏ Bán hàng 2026.xlsx').waitFor(); await page.waitForTimeout(200); };
const last = (name) => async (page) => {
  await use(name)(page);
  await button(page, /^Mở lần chạy/).first().click();
  await page.waitForTimeout(250);
};
const list = (arrive) => async (page) => {
  await open(page);
  await arrive(page);
};
const more = (page, name) => button(page, `Thêm lựa chọn cho ${name}`).click();
const wrong = [{ code: 'port_required', node: 'write', port: 'a', message_vi: 'Ô “Chép lời” chưa có “Tiếng hoặc video”. Bạn nối một ô vào đó nhé.' }, { code: 'setting_required', node: 'sum', port: 'prompt', message_vi: 'Bạn chưa viết lời dặn cho mô hình.' }];

/** One node for each kind of list in the settings. */
const LISTS = {
  'table.filter': { when: [{ field: 'Tổng tiền', op: 'gt', value: 20_000_000 }, { field: 'Bên bán', op: 'contains', value: 'Minh Long', or: true }, { field: 'Số', op: 'empty' }] },
  'table.sort': { by: [{ column: 'Ngày', desc: true }, { column: 'Bên bán' }] },
  'table.compute': { name: 'Có thuế', calc: { left: { column: 'Đơn giá' }, op: 'mul', right: { number: 1.08 } } },
  'table.group': { by: ['Bên bán'], sums: [{ op: 'sum', column: 'Tổng tiền', name: 'Tổng' }, { op: 'count', column: 'Số' }] },
  'doc.translate': { terms: [{ from: 'kệ sắt', to: 'steel rack' }, { from: 'nghiệm thu', to: 'acceptance' }] },
  'flow.check': { question: 'Bạn xem đã đúng chưa?', checklist: ['Tên đã đúng'], fields: [{ id: 'f1', title: 'Phòng ban', kind: 'choice', options: ['Kho', 'Bán hàng'], required: true }] },
  'in.files': { types: ['word', 'pdf'] },
  'flow.value': { kind: 'number', value: 1250000.5 },
  'report.data': { template: 'cong-no', organisation: 'Công ty An Phát', columns: [{ from: 'Dư nợ', to: 'Số tiền phải thu' }] },
};
const all = { ...TO_TABLE, id: 'mine', name: MINE, nodes: Object.entries(LISTS).map(([type, params], i) => ({ id: type.replace('.', '_'), type: `${type}@1`, params, pos: [(i % 4) * 300, Math.floor(i / 4) * 260] })), edges: [] };

export const WORKFLOW_VIEWS = [
  ...assistViews(flows, edit, open),
  ...Object.keys(LISTS).map((type) => [`canvas-set-${type.replace('.', '-')}`, flows({ graphs: [all] }), pick(type.replace('.', '_'))]),
  ['workflow-list', flows({ graphs: [MEETING, TO_TABLE, mine(), { ...TO_TABLE, id: 'imported', name: 'Tổng hợp báo giá thiết bị nhà kho Bình Dương giai đoạn hai của bảy nhà cung cấp' }], runs: [{ ...RUNS.running, workflow: 'documents-to-table' }, RUNS.asking], questions: [QUESTION] }), open],
  ['workflow-list-all', flows({ graphs: [...ALL_READY, mine()] }), open],
  ['workflow-list-reports', flows({ graphs: [...ALL_READY, mine()] }), list((page) => button(page, 'Dùng Báo cáo công việc').scrollIntoViewIfNeeded())],
  ['workflow-list-all-below', flows({ graphs: [...ALL_READY, mine()] }), list((page) => button(page, 'Dùng Làm phụ đề cho video').scrollIntoViewIfNeeded())],
  ['workflow-list-cards', flows({ graphs: [...ALL_READY, mine()] }), list((page) => button(page, `Dùng ${CARDS.name}`).scrollIntoViewIfNeeded())],
  ['workflow-restore', flows(), list(async (page) => { await more(page, MINE); await page.getByRole('menuitem', { name: 'Khôi phục bản gốc' }).click(); })],
  ['workflow-list-empty', flows({ graphs: [MEETING, TO_TABLE] }), open],
  ['workflow-list-failed', { ...flows(), refuse: { 'WorkflowService.List': 'Có lỗi ngoài dự kiến. Bạn thử lại giúp nhé.' } }, open],
  ['workflow-menu', flows(), list((page) => more(page, MINE))],
  ['workflow-delete', flows(), list(async (page) => { await more(page, MINE); await page.getByRole('menuitem', { name: 'Xoá' }).click(); })],
  ['workflow-rename', flows(), list(async (page) => { await more(page, MINE); await page.getByRole('menuitem', { name: 'Đổi tên' }).click(); })],
  ['workflow-create', flows(), list((page) => button(page, 'Tạo mới').click())],
  ['workflow-import', flows({ problems: { imported: wrong } }), list(async (page) => { await button(page, 'Nhập tệp').click(); await page.getByRole('dialog').waitFor(); })],
  ['workflow-form', flows(), use(READY)],
  ['workflow-form-start-page', flows(), async (page) => { await button(page, /Họp xong có ngay biên bản/).first().click(); await page.waitForTimeout(150); }],
  ['workflow-form-filled', flows({ runs: [RUNS.done, RUNS.failed, RUNS.cancelled, RUNS.interrupted] }), async (page) => { await use(READY)(page); await button(page, 'Chọn tệp').first().click(); }],
  ['workflow-form-wrong', flows({ startProblems: [{ code: 'form_required', node: 'media', message_vi: 'Bạn chưa chọn tệp ghi âm hoặc video.' }] }), async (page) => { await use(READY)(page); await button(page, 'Chạy').click(); }],
  ['workflow-form-copying', { ...flows(), never: ['WorkflowService.PickFiles'] }, async (page) => {
    await use(READY)(page);
    await button(page, 'Chọn tệp').click();
    await sendEvent(page, 'workflow.copying', { workflow: 'meeting-minutes', node: 'media', name: 'Hội thảo khách hàng miền Nam quý bốn, bản quay đầy đủ hai buổi.mp4', file: 1, files: 1, done: 610_000_000, size: 1_840_000_000 });
  }],
  ['workflow-form-documents', flows(), use(TABLE)],
  ...[['', {}], ['-getting', { download: { id: READER, state: 'running', bytes_done: 830_000_000, bytes_total: 1_817_539_296, speed: 38_000_000 } }], ['-ready', { installed: true, used_for: ['ocr'] }]].map(([name, change]) => [`workflow-photos${name}`, photos(change), async (page) => { await use(TABLE)(page); await button(page, 'Chọn các tệp').click(); await page.waitForTimeout(200); }]),
  ['workflow-photos-locked', photos({ fit: { model: READER, status: 'locked', reasons: [{ code: 'memory_too_small', values: { need: 3.1e9, usable: 0 } }], lowest: { gpu: 4, mac: 8, ram: 0 } } }), use(TABLE)],
  ['workflow-photos-reading', photos({ installed: true, used_for: ['ocr'] }, { runs: [{ ...RUNS.running, workflow: 'documents-to-table', options: { form: { files: PHOTOS } }, nodes: [{ node: 'read', state: 'running', items: 3, done: 1, failed: 0 }] }] }), async (page) => { await use(TABLE)(page); await page.getByText('Ảnh đang đọc').waitFor(); await page.waitForTimeout(200); }],
  ['workflow-photos-done', photos({ installed: true, used_for: ['ocr'] }, { runs: [{ ...RUNS.partial, code: '', errors: [], options: { form: { files: PHOTOS } }, nodes: RUNS.partial.nodes.map((one) => ({ ...one, failed: 0 })) }] }), last(TABLE)],
  ['workflows-search', flows({ graphs: ALL_READY }), async (page) => { await page.getByRole('button', { name: 'Quy trình', exact: true }).click(); await page.getByRole('textbox', { name: 'Tìm quy trình' }).fill('bao cao'); }],
  ['workflow-folder', cards(), use(CARDS.name)],
  ['workflow-folder-many', cards({ folder: { files: SIDES, skipped: ['IMG_2041.HEIC', 'Ảnh chụp căn cước của cả phòng kinh doanh khu vực miền Nam, bản gửi lại lần hai ngày 28 tháng 12.HEIC', 'danh-sach-nhan-vien.xlsx', 'IMG_2044.HEIC', 'ghi-chu.txt'] } }), folder],
  ['workflow-folder-end', cards({ folder: { files: SIDES, skipped: [] } }), async (page) => { await folder(page); await page.getByText('và 5 tệp nữa').scrollIntoViewIfNeeded(); }],
  ['workflow-folder-empty', cards({ folder: { files: [], skipped: ['IMG_2041.HEIC', 'ghi-chu.txt'] } }), folder],
  ['workflow-folder-copying', { ...cards(), never: ['WorkflowService.PickFolderFiles'] }, async (page) => {
    await folder(page);
    await sendEvent(page, 'workflow.copying', { workflow: CARDS.id, node: 'files', name: SIDES[11].name, file: 12, files: 25, done: 1_200_000, size: SIDES[11].size });
  }],
  ['workflow-cards-done', CARDS_DONE, last(CARDS.name)],
  ['workflow-cards-earlier', CARDS_MANY, async (page) => { await use(CARDS.name)(page); await button(page, /^Xem tất cả/).click(); }],
  ['workflow-cards-earlier-below', CARDS_MANY, async (page) => { await last(CARDS.name)(page); await page.getByText('Lần chạy trước', { exact: true }).scrollIntoViewIfNeeded(); }],
  ['workflow-cards-again', CARDS_MANY, async (page) => { await use(CARDS.name)(page); await button(page, /^Thêm tệp vào lần chạy/).first().click(); await button(page, 'Bỏ hết').waitFor(); }],
  ['workflow-cards-again-ask', cards({ ...CARDS_MANY.workflows, folder: { files: [PHOTOS[0]], skipped: [] } }), async (page) => { await folder(page); await button(page, /^Thêm tệp vào lần chạy/).first().click(); }],
  ['workflow-cards-gone', { ...CARDS_DONE, refuse: { 'WorkflowService.Outputs': 'Kết quả này không còn được lưu. Bạn hãy chạy lại nhé.' } }, last(CARDS.name)],
  ['workflow-cards-clear', CARDS_MANY, async (page) => { await use(CARDS.name)(page); await button(page, 'Xoá tất cả').click(); }],
  ['workflow-cards-table', CARDS_DONE, async (page) => { await last(CARDS.name)(page); await button(page, 'Xem nội dung').click(); await page.getByText('Bảng căn cước', { exact: true }).last().scrollIntoViewIfNeeded(); await page.waitForTimeout(300); }],
  ['workflow-cards-photos', CARDS_DONE, async (page) => { await last(CARDS.name)(page); await button(page, SIDES[1].name).click(); await button(page, SIDES[0].name).scrollIntoViewIfNeeded(); await page.waitForTimeout(400); }],
  ['workflow-cards-photos-end', CARDS_DONE, async (page) => { await last(CARDS.name)(page); await button(page, 'Xem thêm 5').scrollIntoViewIfNeeded(); await page.waitForTimeout(200); }],
  ['workflow-running', flows({ runs: [RUNS.running] }), async (page) => {
    await use(READY)(page); // a run that goes on is opened by itself
    await page.waitForTimeout(250);
    await sendEvent(page, 'workflow.node', { run: 'running', workflow: 'meeting-minutes', node: 'fix', state: 'running', items: 40, done: 21, failed: 0, fraction: 0.55 });
    await sendEvent(page, 'workflow.run', { run: 'running', workflow: 'meeting-minutes', state: 'running', code: '', progress: 0.52 });
  }],
  ['workflow-columns', sheet(opened()), chosen],
  ['workflow-columns-open', sheet(opened()), async (page) => { await chosen(page); await button(page, 'Xem các cột app đã chọn').click(); }],
  ['workflow-columns-two', sheet(TWO_SUMS), chosen],
  ['workflow-columns-missing', sheet({ ...LACKS, file: 'Bán hàng 2026.xlsx', missing: [{ id: 'amount', name: 'Doanh thu' }] }), chosen],
  ['workflow-columns-pick', sheet({ ...LACKS, missing: [{ id: 'amount', name: 'Doanh thu' }] }), async (page) => { await chosen(page); await button(page, /^Doanh thu: /).click(); }],
  ['workflow-columns-reading', { ...sheet(opened()), never: ['WorkflowService.Columns'] }, chosen],
  ['workflow-columns-failed', { ...sheet(opened()), refuse: { 'WorkflowService.Columns': 'Tệp này không có bảng nào để đọc.' } }, chosen],
  ['workflow-asking', flows({ runs: [RUNS.asking], questions: [QUESTION] }), async (page) => { await use(MINE)(page); await button(page, 'Đúng rồi, chạy tiếp').waitFor(); }],
  ['workflow-done', flows({ runs: [RUNS.done] }), last(READY)],
  ['workflow-done-open', flows({ runs: [RUNS.done] }), async (page) => { await last(READY)(page); while (await button(page, 'Xem nội dung').count()) await button(page, 'Xem nội dung').first().click(); await page.waitForTimeout(150); }],
  ['workflow-partial', flows({ runs: [RUNS.partial] }), async (page) => { await last(TABLE)(page); await button(page, 'Xem nội dung').first().click(); }],
  ['workflow-needs-ffmpeg', flows({ runs: [RUNS.noFFmpeg] }), last(READY)],
  ['workflow-failed', flows({ runs: [RUNS.failed] }), last(READY)],
  ['workflow-interrupted', flows({ runs: [RUNS.interrupted] }), last(READY)],
  ['workflow-runs', flows({ runs: [RUNS.done, RUNS.failed, RUNS.cancelled, RUNS.interrupted, ...Array.from({ length: 6 }, (_, i) => ({ ...RUNS.done, id: `d${i}` }))] }), async (page) => { await use(READY)(page); await button(page, /^Xem tất cả/).click(); }],
  ['workflow-pictures-list', without(({ need }) => ({ fits: need === 'image_gen', pack: need === 'image_gen' ? { ...NEEDS[1].pack, ready: false } : editPack() })), list((page) => button(page, `Dùng ${CLIPS}`).scrollIntoViewIfNeeded())],
  ['workflow-pictures-form', outfits({ picked: SHOP.slice(1, 4) }), async (page) => { await use(CLIPS)(page); await button(page, 'Chọn các tệp').click(); await settle(page); }],
  ['workflow-pictures-get', without(() => ({ pack: editPack({ ready: false, accepted: false }) })), use(CLIPS)],
  ['workflow-pictures-locked', without(() => ({ fits: false })), use(CLIPS)],
  ['workflow-pictures-running', DRESSING, async (page) => { await use(CLIPS)(page); await settle(page); }],
  ['workflow-pictures-pick', PICKING, async (page) => { await use(CLIPS)(page); await page.getByRole('checkbox').nth(1).click(); await settle(page); }],
  ['workflow-pictures-done', outfits({ runs: [outfitRun('done', { dress: { items: 3 }, check: {}, film: { items: 2 }, pictures: {}, clips: {} })] }), async (page) => { await last(CLIPS)(page); await settle(page); }],
  ['canvas-pictures', outfits(), edit(CLIPS)],
  ['canvas-pictures-running', DRESSING, async (page) => { await edit(CLIPS)(page); await settle(page); }],
  ['canvas-pictures-large', DRESSING, async (page) => { await edit(CLIPS)(page); await button(page, 'Xem ảnh lớn').click(); await settle(page); }],
  ['canvas-pictures-pick', PICKING, async (page) => { await edit(CLIPS)(page); await settle(page); }],
  ['canvas-pictures-one', outfits({ runs: [outfitRun('running', { dress: { items: 1 }, check: {}, pictures: {}, film: { state: 'running', items: 1, done: 0 } })], outputs: { ...firstOf('outfits', 'i', 1), dress: firstOf('dress', 'o', 1).dress } }, { stage: 'draw', step: 5, of: 8, shown: 5, place: 'outfits/film' }), async (page) => { await edit(CLIPS)(page); await settle(page); }],
  ['canvas-pictures-many', outfits({ runs: [outfitRun('running', { dress: { state: 'running', items: 8, done: 6 } })], outputs: { ...OUTFIT_OUTPUTS, dress: { o: { kind: '', list: true, items: [0, 1].flatMap((n) => OUTFIT_OUTPUTS.dress.o.items.map((one) => ({ ...one, data: { ...one.data, id: one.data.id, name: `${n}-${one.data.name}` } }))) } } } }, { stage: 'draw', step: 2, of: 6, shown: 2, place: 'outfits/dress' }), async (page) => { await edit(CLIPS)(page); await settle(page); }],
  ['canvas-pictures-film', FILMING, async (page) => { await edit(CLIPS)(page); await settle(page); }],
  ['canvas', flows(), edit(MINE)],
  ['canvas-ready', flows(), edit(READY)],
  ['canvas-cards', cards(), edit(CARDS.name)],
  ['canvas-empty', flows({ graphs: [{ format: 1, id: 'mine', rev: 1, name: MINE, nodes: [], edges: [] }] }), async (page) => { await open(page); await button(page, `Mở các ô của ${MINE}`).click(); await page.waitForTimeout(300); }],
  ['canvas-adder', flows(), async (page) => { await edit(MINE)(page); await page.locator('.react-flow__pane').dblclick({ position: { x: 420, y: 60 } }); await page.waitForTimeout(100); }],
  ['canvas-prompt', flows(), pick('sum')],
  ['canvas-insert', flows(), async (page) => { await pick('sum')(page); await button(page, 'Chèn').first().click(); }],
  ['canvas-piece', flows(), async (page) => { await pick('form')(page); await page.locator('[data-piece]').nth(1).click(); }],
  ['canvas-extract', flows(), pick('facts')],
  ['canvas-advanced', flows(), async (page) => { await pick('sum')(page); await button(page, 'Nâng cao').click(); await button(page, 'Khi chạy').click(); await button(page, 'Khi chạy').scrollIntoViewIfNeeded(); }],
  ['canvas-inputs', flows({ runs: [{ ...RUNS.done, workflow: 'mine' }] }), async (page) => { await pick('fix', 'Đầu vào')(page); await button(page, 'Xem đã nhận gì').first().click(); await page.waitForTimeout(100); }],
  ['canvas-result', flows({ runs: [{ ...RUNS.done, workflow: 'mine' }], pinned: ['sum'] }), pick('facts', 'Kết quả')],
  ['canvas-no-result', flows(), pick('facts', 'Kết quả')],
  ['canvas-problems', flows({ problems: { mine: wrong } }), async (page) => { await edit(MINE)(page); await button(page, 'Xem').click(); await page.waitForTimeout(350); }],
  ['canvas-running', flows({ runs: [{ ...RUNS.running, workflow: 'mine' }] }), edit(MINE)],
  ['canvas-asking', flows({ runs: [RUNS.asking], questions: [QUESTION] }), async (page) => { await edit(MINE)(page); await button(page, 'Xem').click(); }],
  ['canvas-many', flows(), async (page) => { await edit(MINE)(page); await node(page, 'media').click({ position: { x: 60, y: 16 } }); await page.keyboard.press('ControlOrMeta+a'); await page.waitForTimeout(150); }],
  ['canvas-run', flows(), async (page) => { await edit(MINE)(page); await button(page, 'Chạy').click(); await page.getByRole('dialog').getByText('Tên cuộc họp').waitFor(); }],
  ['canvas-conflict', { ...flows(), refuse: { 'WorkflowService.Save': { code: 'workflow_conflict', message_vi: 'Quy trình này vừa được sửa ở nơi khác.' } } }, async (page) => {
    await edit(MINE)(page);
    await button(page, 'Sắp xếp gọn').click();
    await button(page, 'Chưa lưu được').click();
    await page.getByRole('alertdialog').or(page.getByRole('dialog')).waitFor();
  }],
];
