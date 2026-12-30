import { fireEvent, render, screen, within } from '@testing-library/react';
import { expect, test, vi } from 'vitest';
import { Piece, Source, Step, StepState } from '../../api/localai/internal/agent';
import { ToastProvider } from '../../components/toast';
import { answerText } from './answer-file';
import { AnswerBody } from './bubbles';
import { Loose } from './loose';
import { TextBubble } from './text-bubble';

const piece = new Piece({ id: 7, document: 'd', name: 'noi-quy.pdf', place: 'trang 4', text: 'Nghỉ 12 ngày phép.' });
const known = new Source({ n: 1, piece });
const page = new Source({ n: 2, title: 'Luật', host: 'a.vn', url: 'https://a.vn/luat' });
const looked = new Step({ n: 1, tool: 'search_knowledge', state: StepState.Done, query: 'phép', total: 2, numbers: [1, 3], detail: 'noi-quy.pdf, trang 4\nluong.docx' });

const marked = (text: string, ...loose: string[]) => {
  const { container } = render(<Loose value={loose}><TextBubble text={text} /></Loose>);
  return { marks: [...container.querySelectorAll('[data-loose]')].map((one) => one.textContent), stops: container.querySelectorAll('[data-loose][tabindex]').length, text: container.textContent };
};

test.each<[string, string, string[], string[], number]>([
  ['a sentence', 'Nghỉ 12 ngày [1]. Bạn nên báo sớm nhé.', ['Bạn nên báo sớm nhé.'], ['Bạn nên báo sớm nhé.'], 1],
  ['bold words in it', '- Một [1]\n- Bạn **nên báo** sớm nhé.', ['Bạn **nên báo** sớm nhé.'], ['Bạn ', 'nên báo', ' sớm nhé.'], 1],
  ['a sentence inside bold words', '**Câu một ở đây. Câu hai ở đây.** [1]', ['Câu một ở đây.'], ['Câu một ở đây.'], 1],
  ['bold from the start to the end', '**Bạn nên báo sớm.** Xong.', ['**Bạn nên báo sớm.**'], ['Bạn nên báo sớm.'], 1],
  ['a row of a table', '| A | B |\n|---|---|\n| một [1] | hai |\n| ba bốn | năm sáu |', ['ba bốn | năm sáu'], ['ba bốn', 'năm sáu'], 1],
  ['the same words twice', 'Hỏi nhân sự nhé bạn. Rồi. Hỏi nhân sự nhé bạn.', ['Hỏi nhân sự nhé bạn.', 'Hỏi nhân sự nhé bạn.'], ['Hỏi nhân sự nhé bạn.', 'Hỏi nhân sự nhé bạn.'], 2],
  ['code in it', 'Bạn gõ `phep.exe` rồi chờ.', ['Bạn gõ `phep.exe` rồi chờ.'], ['Bạn gõ ', ' rồi chờ.'], 1],
  ['words that are not there', 'Một câu khác hẳn.', ['Không có câu này.'], [], 0],
  ['nothing', 'Một ⸨câu⸩ lạ.', [], [], 0],
])('marks %s', (_, text, loose, want, stops) => {
  const got = marked(text, ...loose);
  expect(got.marks).toEqual(want);
  expect(got.stops).toBe(stops);
  expect(got.text).not.toMatch(/[⸨⸩]/);
});

const body = (writing: boolean, open?: (source: Source) => void) => render(
  <ToastProvider>
    <AnswerBody name="Trợ lý" seq={2} text="Nghỉ 12 ngày [1], theo luật [2], rồi [3]." steps={[looked]} sources={[known, page]} writing={writing} onOpenSource={open} onAllow={() => Promise.resolve()} />
  </ToastProvider>,
);

test('a number opens the piece of the document, and a page still opens in the browser', async () => {
  const open = vi.fn();
  body(false, open);
  fireEvent.click(screen.getAllByRole('button', { name: 'Nguồn 1: noi-quy.pdf, trang 4. Xem đoạn này' })[0] as HTMLElement);
  expect(within(await screen.findByRole('dialog')).getByText('Nghỉ 12 ngày phép.')).toBeTruthy();
  expect(open).not.toHaveBeenCalled();
  fireEvent.click(screen.getAllByRole('button', { name: /^Nguồn 2/, hidden: true })[0] as HTMLElement);
  expect(open).toHaveBeenCalledWith(page);
});

test('pieces open where nothing is stored, pages do not', () => {
  body(false);
  expect(screen.getAllByRole('button', { name: /^Nguồn 1/ })).toHaveLength(2);
  expect(screen.queryByRole('button', { name: /^Nguồn 2/ })).toBeNull();
});

test('while it writes the numbers are known, but open nothing', () => {
  const { container } = body(true);
  expect([...container.querySelectorAll('.align-super')].map((one) => one.textContent)).toEqual(['1', '3']);
  expect(screen.queryByRole('button', { name: /^Nguồn/ })).toBeNull();
});

test('a saved answer names documents and pages', () => {
  expect(answerText('Nghỉ [1].', [known, page])).toBe('Nghỉ [1].\n\n## Nguồn\n\n- [1] noi-quy.pdf, trang 4\n- [2] Luật: https://a.vn/luat');
});
