// The work of a person on one day, and how the Go side answers about it.
const clock = (hour, minute = 0) => new Date(new Date().setHours(hour, minute, 0, 0)).toISOString();
const STATES = ['todo', 'doing', 'done'];
const LEVELS = ['urgent', 'high', 'normal', 'low'];
const task = (id, title, more) => ({ id, note: 0, title, kind: 'other', level: 'normal', state: 'todo', day: '', time: '', due_by: '', group: 'later', reason: '', late: false, said: '', created_at: clock(8, id), started_at: null, done_at: null, ...more });
const due = (day, reason, more) => ({ day, due_by: 'said', reason, ...more });

const SAID = 'Mai gửi báo giá cho anh Nam lúc 3 giờ chiều, thứ sáu họp team, sửa slide';
const LONG = 'Rà soát lại toàn bộ hợp đồng thuê văn phòng với Công ty Trách nhiệm hữu hạn Thương mại và Dịch vụ Đồng bằng sông Cửu Long trước khi gửi phòng pháp chế, kèm https://vanphong.example.vn/hop-dong/2027/ban-cuoi-cung-da-sua-lan-3';

export const TASKS = [
  task(1, 'Gửi báo giá cho anh Nam', { kind: 'contact', level: 'urgent', group: 'now', said: SAID, ...due('2027-01-04', 'Hạn hôm nay 15:00', { time: '15:00' }) }),
  task(2, 'Nộp tờ khai thuế quý 4', { kind: 'paperwork', level: 'high', group: 'now', late: true, ...due('2027-01-02', 'Quá hạn 2 ngày') }),
  task(3, 'Chuẩn bị hợp đồng', { kind: 'paperwork', level: 'high', group: 'next', ...due('2027-01-08', 'AI gợi ý: thứ Sáu 08/01', { due_by: 'ai' }) }),
  task(4, 'Họp nhóm', { kind: 'meeting', group: 'next', said: SAID, ...due('2027-01-08', 'Hạn thứ Sáu 08/01') }),
  task(5, 'Dọn lại thư mục ảnh cũ', { level: 'low' }),
  task(6, 'Sửa slide họp', { kind: 'document', level: 'high', state: 'doing', group: 'now', said: SAID, ...due('2027-01-05', 'Hạn ngày mai') }),
  task(7, 'Gọi kho', { kind: 'contact', state: 'done', group: '', reason: 'Xong lúc 10:20', done_at: clock(10, 20) }),
  task(8, 'Đón con', { kind: 'personal', state: 'done', group: '', reason: 'Xong lúc 08:05', done_at: clock(8, 5) }),
];

/** What is too long, in every place. */
export const LONG_TASKS = ['todo', 'doing', 'done'].map((state, i) => task(20 + i, LONG, { kind: 'paperwork', level: LEVELS[i], state, group: state === 'done' ? '' : 'now', ...due('2027-01-08', state === 'done' ? 'Xong lúc 10:20' : 'AI gợi ý: thứ Sáu 08/01 15:00', { due_by: 'ai' }) }));
export const MANY = Array.from({ length: 30 }, (_, i) => task(100 + i, `Kiểm tra kho hàng số ${i + 1}`, { level: LEVELS[i % 4], group: i < 8 ? 'now' : i < 16 ? 'next' : 'later' })).concat(TASKS.filter(({ state }) => state !== 'todo'));

const line = ({ title, kind, level, day, time, reason }) => ({ title, kind, level, day, time, reason });
const some = (tasks, state, late) => tasks.filter((one) => one.state === state && one.late === late).map(line);
const today = () => new Date().toLocaleDateString('sv'); // as 2027-01-04
export const reportOf = (tasks, more) => ({ day: today(), overview: 'Hôm nay bạn đã gọi kho và đón con.', done: some(tasks, 'done', false), doing: some(tasks, 'doing', false), late: some(tasks, 'todo', true), open: some(tasks, 'todo', false), tomorrow: tasks.filter(({ state }) => state !== 'done').slice(0, 5).map(line), made_at: clock(17, 30), stale: false, ...more });

export const fakeDaily = (changes = {}) => ({ tasks: TASKS, notes: [], report_day: '', notices: 'off', reports: { '2026-12-30': reportOf(TASKS, { day: '2026-12-30' }) }, ...changes });
export const withReport = (tasks, more) => ({ tasks, reports: { [today()]: reportOf(tasks, more), '2026-12-30': reportOf(tasks, { day: '2026-12-30' }) } });

export const CHANGES_DAILY = new Set(['Add', 'Create', 'Save', 'Accept', 'Move', 'Rank', 'Drop', 'Again', 'Write', 'See'].map((name) => `DailyService.${name}`));

export function dailyCalls(state) {
  const daily = { ...state.daily }; // a view is opened several times, each time as it was
  const change = (id, to) => ((daily.tasks = daily.tasks.map((one) => (one.id === id ? { ...one, ...to } : one))), true);
  const add = (title, more) => (daily.tasks = [...daily.tasks, task(500 + daily.tasks.length, title, more)]);
  return {
    'DailyService.View': () => ({ ...daily, tasks: [...daily.tasks].sort((a, b) => LEVELS.indexOf(a.level) - LEVELS.indexOf(b.level)) }),
    'DailyService.Add': (text) => (text.split('\n').forEach((line) => line.trim() && add(line.trim())), 9),
    'DailyService.Create': ({ id: _, ...edit }) => (add(edit.title, edit), 9),
    'DailyService.Save': ({ id, ...edit }) => change(id, edit),
    'DailyService.Accept': (id) => change(id, { due_by: 'person', reason: 'Hạn thứ Sáu 08/01' }),
    'DailyService.Move': (id, to) => STATES.includes(to) && change(id, { state: to, late: false, group: to === 'done' ? '' : 'now', ...(to === 'done' ? { reason: 'Xong lúc 16:05', done_at: clock(16, 5) } : {}) }),
    'DailyService.Rank': (id, level) => change(id, { level, ...(level === 'urgent' ? { group: 'now' } : {}) }),
    'DailyService.Drop': (id) => ((daily.tasks = daily.tasks.filter((one) => one.id !== id)), true),
    'DailyService.NoticeState': () => daily.notices,
    'DailyService.SwitchNotices': (on) => (daily.notices = on ? 'on' : 'off'),
    'DailyService.Days': () => Object.keys(daily.reports).sort().reverse(),
    'DailyService.Report': (day) => daily.reports[day],
    'DailyService.See': () => ((daily.report_day = ''), true),
    'DailyService.Write': (day) => ((daily.reports = { ...daily.reports, [day]: reportOf(daily.tasks, { day }) }), true),
    'DailyService.Text': (day) => `Báo cáo công việc ${day}`,
    'DailyService.Again': () => ((daily.notes = []), true),
  };
}
