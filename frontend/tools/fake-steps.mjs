// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
// What assistants do with files, for the fake Go side: one step for each way it can look.
const LONG_FILE = 'Hợp đồng/Kho Bình Dương/Phụ lục số 3 về việc điều chỉnh giá thuê và thời hạn thanh toán năm 2027.docx';
export const step = (n, tool, state, more = {}) => ({ n, tool, state, code: '', path: '', query: '', from: 0, to: 0, total: 0, detail: '', before: '', after: '', url: '', host: '', reason: '', cut: false, sites: [], numbers: [], thinking: '', text: '', ...more });

const NAMES = ['Kho Bình Dương/', 'hop-dong-thue-kho.docx', LONG_FILE.split('/').at(-1), 'lich-hop.md', 'Bảng giá nhôm kính tháng 12.txt'];
const LETTER = ['Kính gửi anh Hùng,', '', 'Bên em xin gửi báo giá lắp cửa nhôm cho nhà mình:', ...Array.from({ length: 30 }, (_, i) => `${i + 1}. Hạng mục số ${i + 1}: cửa nhôm hệ 55, kính cường lực 8 ly, đã gồm công lắp và vận chuyển trong nội thành`), '', '# Không phải tiêu đề, <b>không phải chữ đậm</b>', 'Trân trọng,', 'Phòng Kinh doanh'].join('\n');

const look = (n, state = 'done') => step(n, 'list_folder', state, { path: 'Hợp đồng', total: 12, detail: NAMES.join('\n') });
const search = (n, state = 'done') => step(n, 'search_files', state, { query: 'điều khoản thanh toán', path: 'Hợp đồng', total: 3, detail: 'hop-dong-thue-kho.docx, dòng 42: Bên B thanh toán trong 15 ngày\nhop-dong-thue-kho.docx, dòng 87: Phạt chậm thanh toán 0,05% mỗi ngày\nlich-hop.md, dòng 3: Bàn về điều khoản thanh toán' });
const read = (n, state = 'done', path = 'Hợp đồng/lich-hop.md') => step(n, 'read_file', state, { path, from: 1, to: 200, total: 900 });
export const edit = (n, state) => step(n, 'edit_file', state, { loses_look: true, path: LONG_FILE, from: 42, to: 43, before: 'Bên B thanh toán trong 15 ngày kể từ ngày nhận hoá đơn.\nPhạt chậm thanh toán 0,05% mỗi ngày.', after: 'Bên B thanh toán trong 30 ngày kể từ ngày nhận hoá đơn.\nPhạt chậm thanh toán 0,03% mỗi ngày, tính trên số tiền chưa trả.\nHai bên có thể gia hạn bằng văn bản.' });
export const create = (n, state) => step(n, 'create_file', state, { path: 'Local AI/Báo giá/Thư báo giá gửi anh Hùng.docx', after: LETTER });
const PIECES = [
  ['noi-quy-cong-ty.pdf', 'trang 4, Nghỉ phép năm', 'Điều 12. Nghỉ phép năm\nNhân viên chính thức được nghỉ 12 ngày phép mỗi năm. Cứ đủ 5 năm làm việc thì thêm 1 ngày.\nNhân viên thử việc chưa được tính ngày phép.'],
  ['noi-quy-cong-ty.pdf', 'trang 5, Nghỉ phép năm', 'Phép chưa dùng hết được chuyển sang quý I năm sau. Sau ngày 31/3 thì không còn dùng được.'],
  ['Hướng dẫn xin nghỉ phép và bàn giao công việc cho khối văn phòng, áp dụng từ tháng 7 năm 2026.docx', 'Gửi đơn xin nghỉ', 'Gửi đơn cho trưởng nhóm trước ít nhất 3 ngày làm việc. Nghỉ từ 5 ngày trở lên thì gửi trước 2 tuần.'],
];
export const lookUp = (n, state = 'done', more = {}) => step(n, 'search_knowledge', state, { query: 'Tôi được nghỉ phép mấy ngày, và xin nghỉ thì phải báo trước bao lâu?', ...(state === 'done' && { total: 3, numbers: [1, 2, 3], detail: PIECES.map(([name, place]) => `${name}, ${place}`).join('\n') }), ...more });
const cited = (...ns) => ns.map((n) => ({ n, title: '', url: '', host: '', piece: { id: n, document: `d${n}`, name: PIECES[n - 1][0], place: PIECES[n - 1][1], text: PIECES[n - 1][2] } }));
const ANSWER = 'Theo nội quy, bạn được nghỉ như sau:\n\n- **Số ngày:** 12 ngày mỗi năm, đủ 5 năm thì thêm 1 ngày. [1]\n- **Báo trước:** ít nhất 3 ngày làm việc, nghỉ từ 5 ngày thì 2 tuần. [3]\n- Bạn nên **báo sớm** cho đồng nghiệp để tiện bàn giao.\n\n| Trường hợp | Số ngày |\n|---|---|\n| Nhân viên chính thức | 12 ngày [1] |\n| Nghỉ việc riêng có lương | hỏi phòng nhân sự |';
const LOOSE = ['Bạn nên **báo sớm** cho đồng nghiệp để tiện bàn giao.', 'Nghỉ việc riêng có lương | hỏi phòng nhân sự'];
export const running = { look: look(1, 'running'), search: search(2, 'running'), read: read(3, 'running') };

const CODES = ['not_found', 'no_folder', 'read_only', 'format', 'too_big', 'exists', 'stale', 'bad_request', 'repeated', 'unavailable', 'timeout', 'write_failed', 'something_new'];
const failed = (code, i) => {
  const [tool, path] = [['read_file', 'Hợp đồng/bang-luong.xlsx'], ['edit_file', LONG_FILE], ['create_file', 'Hợp đồng/Tóm tắt.docx'], ['list_folder', 'Ảnh cá nhân'], ['search_files', '']][i % 5];
  return step(i + 1, tool, 'failed', { code, path, query: 'bảng lương' });
};

/** title, more of the answer, steps */
export const STEP_CHATS = {
  steps_few: ['Đổi giờ họp giao ban', { text: 'Mình đã đổi hạn thanh toán thành **30 ngày** và ghi thêm một câu về gia hạn.' }, [{ ...read(1), thinking: 'Cần đọc tệp trước rồi mới sửa.' }, { ...edit(2, 'done'), text: 'Mình thấy điều khoản này ở dòng 42.' }]],
  steps_many: ['So sánh các hợp đồng năm nay', { text: 'Tất cả đã có trong thư báo giá.' }, [{ ...look(1), thinking: 'Xem có những tệp nào.' }, search(2), read(3), read(4, 'done', LONG_FILE), { ...edit(5, 'done'), text: 'Có ba điểm khác nhau:\n\n- Hạn thanh toán\n- Mức phạt\n- Gia hạn' }, create(6, 'done')]],
  steps_denied: ['Lưu bản tóm tắt', { text: 'Mình chưa tạo tệp nào. Bạn nhắn mình khi muốn lưu nhé.' }, [read(1), create(2, 'denied')]],
  steps_failed: ['Tìm bảng lương', { text: 'Mình không mở được bảng lương.' }, CODES.slice(0, 3).map(failed)],
  steps_failed_all: ['Mọi lý do không làm được', { text: 'Mình không mở được bảng lương.' }, CODES.map(failed)],
  steps_stopped: ['Đọc hết các hợp đồng', { state: 'stopped' }, [look(1), read(2, 'stopped')]],
  known: ['Hỏi về ngày nghỉ phép', { text: ANSWER, loose: LOOSE, sources: cited(1, 3) }, [lookUp(1)]],
  known_not_cited: ['Viết lời chúc cuối năm', { text: 'Chúc cả nhà một năm mới nhiều sức khoẻ và niềm vui.', code: 'not_cited' }, [lookUp(1, 'done', { total: 0, numbers: [], detail: '' })]],
  known_failed: ['Hỏi khi không tra được', { text: 'Mình chưa tra được tài liệu nên chưa trả lời chắc chắn được.', code: 'not_cited' }, [lookUp(1, 'failed', { code: 'unavailable' })]],
  known_live: ['Đang tra bộ tri thức', { state: 'writing' }, []],
  steps_live: ['Sửa phụ lục hợp đồng', { state: 'writing' }, []],
};
