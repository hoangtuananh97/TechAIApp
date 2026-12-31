// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
// Reading aloud for the fake Go side.
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

const VOICES = JSON.parse(readFileSync(join(import.meta.dirname, '../../internal/speak/voices.json'), 'utf8'));
const MB = 1e6;
export const voicePack = (more = {}) => ({ id: 'vieneu-tts-v3-turbo', name: 'VieNeu-TTS v3 Turbo', size: 640 * MB, terms: false, accepted: true, ready: true, shared: false, unpacking: false, broken: false, download: null, ...more });
const TEXTS = ['Kính chào quý khách.', 'Cửa hàng mở cửa từ 8 giờ sáng đến 21 giờ mỗi ngày.', 'Đơn từ 500.000 đồng được giao miễn phí trong nội thành.', 'Mời quý khách ghé xem bộ sưu tập mùa đông vừa về hôm nay.'];
/** changes: what differs for each sentence. */
export const reading = (changes = [], more = {}) => ({ id: 'r', title: 'Kính chào quý khách', voice: 'Hải Đăng', speed: 1, gap: 700, state: 'done', code: '', saved: false, lines: TEXTS.map((text, seq) => ({ seq, text, say: '', opens: seq === 0 || seq === 3, state: 'heard', doubt: false, take: 0, ms: 2000 + 60 * text.length, pause: seq ? 250 : 0, ...changes[seq] })), ...more });
const kept = (id, title, state, created_at, more = {}) => ({ id, title, voice: 'Hải Đăng', state, code: '', saved: false, passing: false, lines: 24, read: 24, ms: 214_000, created_at, ...more });
/** Earlier readings, one for each state. */
export const READINGS = [
  kept('now', 'Thông báo nghỉ Tết', 'running', '2026-12-29T09:05:00+07:00', { read: 7, ms: 52_000 }),
  kept('r', 'Kính chào quý khách', 'done', '2026-12-28T17:30:00+07:00'),
  kept('part', 'Quy trình tiếp nhận và xử lý khiếu nại của khách hàng tại cửa hàng, bản dành cho nhân viên mới vào làm trong tháng 12', 'stopped', '2026-12-24T10:12:00+07:00', { voice: 'Mai Anh', read: 9, ms: 81_000 }),
  kept('cleared', 'Bài giảng tuần 3', 'stopped', '2026-12-10T08:00:00+07:00', { code: 'cleared', read: 0, ms: 0 }),
];
/** list: earlier readings. It has a call of its own. */
export const fakeSpeak = (more = {}) => ({ pack: voicePack(), voices: VOICES, reading: null, listens: true, keeps: true, most: 90_000, list: [], ...more });

const silence = () => {
  const b = Buffer.alloc(44 + 96_000);
  b.write('RIFF'); b.writeUInt32LE(b.length - 8, 4); b.write('WAVEfmt ', 8); b.writeUInt32LE(16, 16); b.writeUInt16LE(1, 20); b.writeUInt16LE(1, 22);
  b.writeUInt32LE(48_000, 24); b.writeUInt32LE(96_000, 28); b.writeUInt16LE(2, 32); b.writeUInt16LE(16, 34); b.write('data', 36); b.writeUInt32LE(96_000, 40);
  return `data:audio/wav;base64,${b.toString('base64')}`;
};
export const speakCalls = (state) => ({
  'SpeakService.View': () => state.speak,
  'SpeakService.List': () => state.speak.list,
  'SpeakService.OpenReading': (id) => ((state.speak.reading = reading([], { id, title: state.speak.list.find((one) => one.id === id).title })), true),
  'SpeakService.Delete': (id) => ((state.speak.list = state.speak.list.filter((one) => one.id !== id)), true),
  'SpeakService.PickText': () => ({ name: 'gioi-thieu-san-pham', text: TEXTS.join(' '), cut: false }),
  'SpeakService.Sound': silence,
  'SpeakService.Sample': silence,
  'SpeakService.Save': () => 'Kính chào quý khách.m4a',
  ...Object.fromEntries(['Start', 'Stop', 'Go', 'Voice', 'Redo', 'Pace', 'Fetch', 'RemovePack'].map((name) => [`SpeakService.${name}`, () => true])),
});
