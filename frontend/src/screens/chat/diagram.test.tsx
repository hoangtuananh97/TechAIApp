import { render, screen } from '@testing-library/react';
import { expect, test } from 'vitest';
import { ToastProvider } from '../../components/toast';
import { answerPage, answerText } from './answer-file';
import { readDiagram, withoutDiagrams } from './diagram';
import { TextBubble } from './text-bubble';

const block = (inside: string) => `Trước.\n\n\`\`\`so-do\n${inside}\n\`\`\`\n\nSau.`;
const FULL = 'Nhận đơn {xanh dương: Đầu vào}\nKiểm tra: đủ **chữ ký** chưa\nLưu {xanh lá: Tự động} | Gọi khách {vàng: Cần người làm}';

test.each<[string, string, [string, string, string, string][][]]>([
  ['steps, colours and labels', FULL, [[['Nhận đơn', '', 'Đầu vào', 'blue']], [['Kiểm tra', 'đủ **chữ ký** chưa', '', '']], [['Lưu', '', 'Tự động', 'green'], ['Gọi khách', '', 'Cần người làm', 'yellow']]]],
  ['numbers, dashes and arrows that were not asked for', '1. Một\n↓\n- Hai\n   |\nBa → Bốn --> Năm', [[['Một', '', '', '']], [['Hai', '', '', '']], [['Ba', '', '', '']], [['Bốn', '', '', '']], [['Năm', '', '', '']]]],
  ['a bold name', '**Gửi:** cho **kế toán**\n**Nhận** lại: ngay', [[['**Gửi**', 'cho **kế toán**', '', '']], [['**Nhận** lại', 'ngay', '', '']]]],
  ['a label without a colour, a colour without a label, one nobody knows', 'A {Tự động}\nB {đỏ}\nC {tím: Lạ}', [[['A', '', 'Tự động', '']], [['B', '', '', 'red']], [['C', '', 'tím: Lạ', '']]]],
  ['words that every object knows', 'A {constructor: x}\nB {__proto__}', [[['A', '', 'constructor: x', '']], [['B', '', '__proto__', '']]]],
  ['a line that is still being written', 'Lưu {xanh lá: Tự', [[['Lưu', '', 'Tự', 'green']]]],
  ['times, addresses and numbers of sources', 'Họp lúc 8:30 [1]\nMở https://a.vn', [[['Họp lúc 8:30', '', '', '']], [['Mở https://a.vn', '', '', '']]]],
  ['nothing', ' \n|\n', []],
])('reads %s', (_, text, want) => {
  expect(readDiagram(text).map((boxes) => boxes.map(({ name, about, label, colour }) => [name, about, label, colour]))).toEqual(want);
});

test('is drawn as boxes, and what a model writes stays text', () => {
  const { container } = render(<TextBubble text={block(`${FULL}\n<img src=x onerror=alert(1)>`)} />);
  expect(screen.getByRole('list', { name: 'Sơ đồ các bước' }).children).toHaveLength(4);
  expect([...container.querySelectorAll('b')].map((one) => one.textContent)).toEqual(['chữ ký']);
  expect(container.querySelector('img, pre')).toBeNull();
  expect(container.textContent).toContain('<img src=x onerror=alert(1)>');
});

test('other code stays code', () => {
  const code = '```js\na | b\n```';
  expect(render(<ToastProvider><TextBubble text={code} /></ToastProvider>).container.querySelector('pre')?.textContent).toBe('a | b');
  expect(withoutDiagrams(code)).toBe(code);
});

test('becomes a list in a file and in what is copied', () => {
  const list = '1. **Nhận đơn** (Đầu vào)\n2. **Kiểm tra**: đủ **chữ ký** chưa\n3. Cùng lúc hoặc tuỳ trường hợp:\n   - **Lưu** (Tự động)\n   - **Gọi khách** (Cần người làm)';
  expect(withoutDiagrams(block(FULL))).toBe(`Trước.\n\n${list}\n\nSau.`);
  expect(answerPage(answerText(block(FULL), []))).toContain('<ul><li><b>Lưu</b> (Tự động)</li>');
  expect(withoutDiagrams(`\`\`\`so-do\nMột\nHai`)).toBe('1. **Một**\n2. **Hai**'); // an answer that was stopped
});
