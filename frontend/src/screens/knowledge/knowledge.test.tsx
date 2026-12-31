// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { useState } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import * as Service from '../../api/localai/internal/api/knowledgeservice';
import { Added, BotsService } from '../../api/localai/internal/api';
import { Bot } from '../../api/localai/internal/bots';
import { Answer, Hit, Reply, Set as KnowledgeSet, Source } from '../../api/localai/internal/knowledge';
import { ConfirmProvider } from '../../components/confirm-dialog';
import { ToastProvider } from '../../components/toast';
import { CitedText } from './cited-text';
import { markWords, shortened } from './found-words';
import { BotsProvider } from '../bots/bots-context';
import { KnowledgeProvider } from './knowledge-context';
import { KnowledgeScreen } from './knowledge-screen';
import { KnowledgeStore } from './knowledge-store';
import { KNOWLEDGE_LIST, type KnowledgeView } from './knowledge-view';
import { tellAdded } from './use-add-documents';

vi.mock('../../api/localai/internal/api/knowledgeservice');
vi.mock('../../api/localai/internal/api/botsservice');
vi.mock('../chat/running-pills', () => ({ WaitingPill: ({ label }: { label: string }) => <p>{label}</p> }));

const good = (data: unknown) => ({ ok: true, data, error: null });
const answer = (data: unknown) => Promise.resolve(good(data)) as never;
const hits = ['quy-trinh.docx', 'noi-quy.pdf'].map((name, i) => new Hit({ piece: i + 1, source: `s${i}`, name, place: `trang ${i + 1}`, text: `Đoạn ${i + 1}` }));
const reply = (text: string) => new Reply({ found: true, text, sources: hits });

let kept = 0;
/** A question whose answer comes when the test says so. */
function later() {
  let tell = (_: Reply) => {};
  const cancel = vi.fn();
  const call = Object.assign(new Promise((resolve) => (tell = (data) => resolve(good(new Answer({ id: ++kept, reply: data }))))), { cancel });
  vi.mocked(Service.Ask).mockReturnValueOnce(call as never);
  return { tell: (data: Reply) => tell(data), cancel };
}

beforeEach(() => {
  vi.resetAllMocks();
  vi.mocked(BotsService.ListBots).mockImplementation(() => answer([new Bot({ id: 'a', sets: ['kho'] }), new Bot({ id: 'b', sets: ['khach', 'kho'] }), new Bot({ id: 'c' })]));
  vi.mocked(BotsService.ListTemplates).mockImplementation(() => answer([]));
  vi.mocked(Service.List).mockImplementation(() => answer([new KnowledgeSet({ id: 'kho', name: 'Vận hành kho', sources: 1 }), new KnowledgeSet({ id: 'khach', name: 'Khách hàng', sources: 1 })]));
  vi.mocked(Service.Answers).mockImplementation(() => answer([]));
  vi.mocked(Service.Sources).mockImplementation(() => answer([new Source({ id: 's0', name: 'quy-trinh.docx', size: 10 })]));
});

describe('an answer', () => {
  it('has a button for each source and leaves everything else as text', () => {
    const show = vi.fn();
    const { container } = render(<CitedText text={'Gọi khách trước. [1]\n- <img src=x onerror=alert(1)> **đậm** [2] [9]'} sources={hits} onShow={show} />);
    expect(screen.getAllByRole('button').map((one) => one.getAttribute('aria-label'))).toEqual(['Nguồn 1: quy-trinh.docx, trang 1', 'Nguồn 2: noi-quy.pdf, trang 2']);
    expect(container.querySelector('img')).toBeNull();
    expect(container.textContent).toContain('<img src=x onerror=alert(1)> đậm');
    expect(container.textContent).toContain('[9]'); // names nothing, so it is no button
    fireEvent.click(screen.getByRole('button', { name: /^Nguồn 2/ }));
    expect(show).toHaveBeenCalledWith(hits[1]);
  });
});

it('opens a new set and says that it was made', async () => {
  const made = new KnowledgeSet({ id: 'moi', name: 'Hợp đồng' });
  vi.mocked(Service.List).mockImplementationOnce(() => answer([])).mockImplementation(() => answer([made]));
  vi.mocked(Service.Create).mockImplementation(() => answer(made));
  vi.mocked(Service.Sources).mockImplementation(() => answer([]));
  render(<ToastProvider><ConfirmProvider><BotsProvider><KnowledgeProvider><Pages /></KnowledgeProvider></BotsProvider></ConfirmProvider></ToastProvider>);
  fireEvent.click(await screen.findByRole('button', { name: 'Tạo bộ đầu tiên' }));
  fireEvent.change(screen.getByRole('textbox', { name: 'Tên bộ' }), { target: { value: ' Hợp đồng ' } });
  fireEvent.click(screen.getByRole('button', { name: 'Tạo bộ' }));
  expect((await screen.findByRole('status')).textContent).toBe('Đã tạo bộ “Hợp đồng”');
  expect(screen.getByRole('heading', { name: 'Hợp đồng' })).toBeTruthy();
  expect(screen.queryByRole('dialog')).toBeNull();
});

describe('the page of a set', () => {
  const show = async () => {
    render(<ToastProvider><ConfirmProvider><BotsProvider><KnowledgeProvider><Pages /></KnowledgeProvider></BotsProvider></ConfirmProvider></ToastProvider>);
    fireEvent.click(await screen.findByRole('button', { name: /^Vận hành kho/ }));
    return screen.findByRole<HTMLTextAreaElement>('textbox', { name: 'Câu hỏi cho bộ này' });
  };
  const type = (field: HTMLElement, value: string) => fireEvent.change(field, { target: { value } });

  it('asks with Enter, but not while a letter is being composed', async () => {
    const field = await show();
    const { tell } = later();
    type(field, 'Giao hàng thế nào?');
    fireEvent.keyDown(field, { key: 'Enter', isComposing: true });
    fireEvent.keyDown(field, { key: 'Enter', keyCode: 229 });
    fireEvent.keyDown(field, { key: 'Enter', shiftKey: true });
    expect(Service.Ask).not.toHaveBeenCalled();
    fireEvent.keyDown(field, { key: 'Enter' });
    expect(Service.Ask).toHaveBeenCalledWith('kho', 'Giao hàng thế nào?');
    expect(field.value).toBe('');

    // The next one can be written meanwhile, and is not sent.
    type(field, 'Còn ca tối?');
    fireEvent.keyDown(field, { key: 'Enter' });
    expect(Service.Ask).toHaveBeenCalledTimes(1);
    expect(field.value).toBe('Còn ca tối?');
    await act(async () => tell(reply('Gọi trước. [1]')));
    expect(screen.getByText(/Gọi trước/)).toBeTruthy();
  });

  it('says that nothing was found, and offers to add documents', async () => {
    const field = await show();
    vi.mocked(Service.Ask).mockImplementation(() => answer(new Answer({ id: ++kept, reply: new Reply({ dropped: 2 }) })));
    type(field, 'Giá thuê năm sau?');
    fireEvent.click(screen.getByRole('button', { name: 'Hỏi' }));
    const answers = within(await screen.findByRole('region', { name: 'Các câu đã hỏi' }));
    expect(await answers.findByText('Không thấy trong bộ này')).toBeTruthy();
    expect(answers.getByText(/App không đoán/)).toBeTruthy();
    expect(answers.getByText(/đã bỏ 2 câu/)).toBeTruthy();
    expect(answers.getByRole('button', { name: 'Thêm tài liệu' })).toBeTruthy();
  });

  it('shows the places when no sentence could be kept', async () => {
    const field = await show();
    vi.mocked(Service.Ask).mockImplementation(() => answer(new Answer({ id: ++kept, reply: new Reply({ dropped: 1, sources: hits }) })));
    type(field, 'Giá thuê năm sau?');
    fireEvent.click(screen.getByRole('button', { name: 'Hỏi' }));
    const answers = within(await screen.findByRole('region', { name: 'Các câu đã hỏi' }));
    expect(await answers.findByText(/chưa đủ chắc để trả lời/)).toBeTruthy();
    expect(answers.getByText('Lấy từ')).toBeTruthy();
  });

  describe('with a document whose name is there already', () => {
    const old = new Source({ id: 's0', name: 'quy-trinh.docx', size: 10, created_at: new Date().toISOString() });
    const added = (more: Partial<Added> = {}) => answer(new Added({ sources: [new Source({ id: 'n1', name: 'quy-trinh.docx', alike: ['s0'] })], known: [], ...more }));
    const add = async () => {
      vi.mocked(Service.Sources).mockImplementation(() => answer([old]));
      vi.mocked(Service.Drop).mockImplementation(() => answer(true));
      await show();
      fireEvent.click(await screen.findByRole('button', { name: 'Thêm tài liệu' }));
      return screen.findByRole('dialog', { name: 'Thay bản cũ bằng tệp vừa thêm?' });
    };
    it('replaces the old one when the person says so', async () => {
      vi.mocked(Service.AddFiles).mockImplementation(() => added());
      const dialog = await add();
      expect(within(dialog).getByText('quy-trinh.docx')).toBeTruthy();
      fireEvent.click(within(dialog).getByRole('button', { name: 'Thay bản cũ' }));
      expect(await screen.findByText('Đã thay 1 bản cũ.')).toBeTruthy();
      expect(vi.mocked(Service.Drop).mock.calls).toEqual([['kho', 's0']]);
    });
    it('keeps both otherwise', async () => {
      vi.mocked(Service.AddFiles).mockImplementation(() => added());
      fireEvent.click(within(await add()).getByRole('button', { name: 'Giữ cả hai' }));
      await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull());
      expect(Service.Drop).not.toHaveBeenCalled();
    });
    it('asks once for several', async () => {
      vi.mocked(Service.AddFiles).mockImplementation(() => added({ sources: [new Source({ id: 'n1', name: 'a.docx', alike: ['s0', 's1'] }), new Source({ id: 'n2', name: 'b.docx', alike: ['s2'] }), new Source({ id: 'n3', name: 'c.docx' })] }));
      const dialog = await add();
      expect(within(dialog).getAllByRole('listitem').map((one) => one.textContent)).toEqual(['a.docx', 'b.docx']);
      fireEvent.click(within(dialog).getByRole('button', { name: 'Thay bản cũ' }));
      expect(await screen.findByText('Đã thay 3 bản cũ.')).toBeTruthy();
      expect(vi.mocked(Service.Drop).mock.calls.map(([, id]) => id)).toEqual(['s0', 's1', 's2']);
    });
  });
  it('never asks about documents that were chosen together, and drops an old one once', async () => {
    vi.mocked(Service.Sources).mockImplementation(() => answer([new Source({ id: 's0', name: 'a.docx', size: 10 })]));
    vi.mocked(Service.Drop).mockImplementation(() => answer(true));
    const chosen = (first: string[]) => new Added({ sources: [new Source({ id: 'n1', name: 'a.docx', alike: first }), new Source({ id: 'n2', name: 'a.docx', alike: ['n1', ...first] })], known: [] });
    vi.mocked(Service.AddFiles).mockImplementationOnce(() => answer(chosen([]))).mockImplementationOnce(() => answer(chosen(['s0'])));
    await show();
    const button = await screen.findByRole('button', { name: 'Thêm tài liệu' });
    fireEvent.click(button);
    expect(await screen.findByText('Đã thêm 2 tài liệu.')).toBeTruthy();
    expect(screen.queryByRole('dialog')).toBeNull();
    await waitFor(() => expect(button.hasAttribute('disabled')).toBe(false));
    fireEvent.click(button);
    fireEvent.click(within(await screen.findByRole('dialog')).getByRole('button', { name: 'Thay bản cũ' }));
    expect(await screen.findByText('Đã thay 1 bản cũ.')).toBeTruthy();
    expect(vi.mocked(Service.Drop).mock.calls).toEqual([['kho', 's0']]);
  });
  it('asks for a document again that an earlier version read', async () => {
    vi.mocked(Service.Sources).mockImplementation(() => answer([new Source({ id: 's0', name: 'quy-trinh.docx', size: 10, old: true })]));
    await show();
    expect(await screen.findByText(/Thêm lại tệp này/)).toBeTruthy();
  });
  it('keeps an answer that comes after leaving with its own set', async () => {
    const field = await show();
    const { tell } = later();
    type(field, 'Giao hàng thế nào?');
    fireEvent.keyDown(field, { key: 'Enter' });
    fireEvent.click(screen.getByRole('button', { name: 'Quay lại' }));
    fireEvent.click(await screen.findByRole('button', { name: /^Khách hàng/ }));
    await screen.findByRole('textbox', { name: 'Câu hỏi cho bộ này' });
    await act(async () => tell(reply('Gọi trước. [1]')));
    expect(screen.queryByText(/Gọi trước/)).toBeNull();
    fireEvent.click(screen.getByRole('button', { name: 'Quay lại' }));
    fireEvent.click(await screen.findByRole('button', { name: /^Vận hành kho/ }));
    expect(await screen.findByText(/Gọi trước/)).toBeTruthy();
  });
});

function Pages() {
  const [view, setView] = useState<KnowledgeView>(KNOWLEDGE_LIST);
  return <KnowledgeScreen view={view} onOpen={setView} />;
}

describe('the store', () => {
  it('drops the answer to a question that was stopped, also when another one waits', async () => {
    const store = new KnowledgeStore();
    const first = later();
    const second = later();
    void store.ask('kho', 'một');
    store.stop('kho');
    expect(first.cancel).toHaveBeenCalled();
    void store.ask('kho', 'hai');
    first.tell(reply('Trả lời cho câu một [1]'));
    await new Promise((done) => setTimeout(done));
    expect(store.state.exchanges.kho?.map(({ question, outcome }) => [question, outcome.status])).toEqual([['hai', 'running'], ['một', 'stopped']]);
    second.tell(reply('Trả lời cho câu hai [1]'));
    await waitFor(() => expect(store.state.exchanges.kho?.[0]?.outcome).toMatchObject({ status: 'done', reply: { text: 'Trả lời cho câu hai [1]' } }));
  });

  it('forgets the questions of a set that is deleted', async () => {
    const store = new KnowledgeStore();
    const { tell, cancel } = later();
    vi.mocked(Service.Delete).mockImplementation(() => answer(true));
    void store.ask('kho', 'một');
    await store.remove('kho');
    expect(cancel).toHaveBeenCalled();
    tell(reply('Muộn [1]'));
    await new Promise((done) => setTimeout(done));
    expect(store.state.exchanges.kho).toBeUndefined();
  });
});

it('says which assistants lose a set before it is deleted', async () => {
  render(<ToastProvider><ConfirmProvider><BotsProvider><KnowledgeProvider><Pages /></KnowledgeProvider></BotsProvider></ConfirmProvider></ToastProvider>);
  fireEvent.click(await screen.findByRole('button', { name: /^Vận hành kho/ }));
  fireEvent.click(await screen.findByRole('button', { name: 'Thêm lựa chọn cho Vận hành kho' }));
  fireEvent.click(screen.getByRole('menuitem', { name: 'Xoá bộ này' }));
  expect((await screen.findByRole('alertdialog')).textContent).toContain('2 trợ lý đang dùng bộ này');
});

describe('earlier questions', () => {
  const asked = (id: number, question: string) => new Answer({ id, question, reply: reply(`Trả lời ${question} [1]`), created_at: '2026-12-20T09:14:00+07:00' });
  const open = async () => {
    render(<ToastProvider><ConfirmProvider><BotsProvider><KnowledgeProvider><Pages /></KnowledgeProvider></BotsProvider></ConfirmProvider></ToastProvider>);
    fireEvent.click(await screen.findByRole('button', { name: /^Vận hành kho/ }));
    await screen.findByRole('textbox', { name: 'Câu hỏi cho bộ này' });
  };
  const answers = () => screen.queryAllByText(/^Trả lời/).map((one) => one.textContent);

  it('are shown when the set is opened, a few first, and one can be deleted', async () => {
    vi.mocked(Service.Answers).mockImplementation(() => answer([asked(5, 'năm'), asked(4, 'bốn'), asked(3, 'ba'), asked(2, 'hai')]));
    vi.mocked(Service.Forget).mockImplementation(() => answer(true));
    await open();
    await waitFor(() => expect(answers()).toHaveLength(3));
    fireEvent.click(screen.getByRole('button', { name: 'Xem tất cả 4' }));
    expect(answers()).toHaveLength(4);
    fireEvent.click(screen.getByRole('button', { name: 'Xoá câu hỏi: bốn' }));
    fireEvent.click(within(await screen.findByRole('alertdialog')).getByRole('button', { name: 'Xoá' }));
    await waitFor(() => expect(answers()).toHaveLength(3));
    expect(Service.Forget).toHaveBeenCalledWith(4);
  });

  it('go all at once, and the question in work stays', async () => {
    vi.mocked(Service.Answers).mockImplementation(() => answer([asked(5, 'năm'), asked(4, 'bốn')]));
    vi.mocked(Service.ForgetAll).mockImplementation(() => answer(true));
    await open();
    await waitFor(() => expect(answers()).toHaveLength(2));
    later();
    const field = screen.getByRole('textbox', { name: 'Câu hỏi cho bộ này' });
    fireEvent.change(field, { target: { value: 'Mới' } });
    fireEvent.keyDown(field, { key: 'Enter' });
    fireEvent.click(screen.getByRole('button', { name: 'Xoá tất cả' }));
    fireEvent.click(within(await screen.findByRole('alertdialog')).getByRole('button', { name: 'Xoá tất cả' }));
    await waitFor(() => expect(answers()).toHaveLength(0));
    expect(screen.getByText('Mới')).toBeTruthy();
    expect(Service.ForgetAll).toHaveBeenCalledWith('kho');
  });

  it('can be read again when that failed', async () => {
    vi.mocked(Service.Answers).mockReturnValueOnce(Promise.resolve({ ok: false, data: null, error: { code: 'x', message_vi: 'Chưa đọc được' } }) as never).mockImplementation(() => answer([asked(5, 'năm')]));
    await open();
    expect(await screen.findByText('Chưa đọc được')).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Thử lại' }));
    await waitFor(() => expect(answers()).toHaveLength(1));
    expect(screen.queryByText('Chưa đọc được')).toBeNull();
  });
});

describe('found words', () => {
  const found = (text: string, search: string) => markWords(text, search).filter((part) => part.found).map((part) => part.text);
  it('marks neighbours together, whatever the accents', () => {
    expect(found('Gọi khách xác nhận ĐỊA CHỈ trước', 'xac nhan dia chi')).toEqual(['xác nhận ĐỊA CHỈ']);
    expect(found('Gọi khách và xe', 'khách và kho')).toEqual(['khách và']);
    expect(found('Anh nhân viên xác nhận', 'xac nhan')).toEqual(['xác nhận']);
    expect(found('Có một nhân viên', 'xác nhận')).toEqual(['nhân']);
    expect(found('The companies signed two agreements', 'company agreement')).toEqual(['companies', 'agreements']);
    expect(found('Kho hàng cũ', 'khoe')).toEqual([]);
    expect(found('Tổng cộng: 24.500.000 đ', '24.500.000')).toEqual(['24.500.000']);
  });
  it('marks what stands in a text without spaces', () => {
    expect(found('社員は年に12日の有給休暇を取得できます。', '有給休暇')).toEqual(['有給休暇']);
    expect(found('Máy chủ サーバー mới', 'サーバー')).toEqual(['サーバー']);
  });
  it('marks wide and narrow letters as the usual ones', () => {
    expect(found('休暇は１２０日です。', '120日')).toEqual(['１２０日']);
    expect(found('ｻｰﾊﾞｰの保守', 'サーバー')).toEqual(['ｻｰﾊﾞｰ']);
    expect(found('Kho rộng 500 m² ở đây', 'm2')).toEqual(['m²']);
  });
  it('shortens a text without spaces around the best place too', () => {
    const long = 'この契約は毎年四月に更新され、変更がある場合は書面で通知します。'.repeat(12);
    for (const text of [`有給休暇は年に十二日です。${long}`, `${long}有給休暇は年に十二日です。${long}`]) {
      const short = shortened(markWords(text, '有給休暇')).map((part) => part.text).join('');
      expect(short).toContain('有給休暇は年に十二日です。');
      expect(short.length).toBeGreaterThan(200);
      expect(short.length).toBeLessThan(300);
    }
  });
  it('loses nothing of the text, and shortens it around the best place', () => {
    const text = `${'mở đầu dài dòng '.repeat(20)}gọi khách xác nhận địa chỉ rồi ${'đi giao '.repeat(60)}`;
    const parts = markWords(text, 'xác nhận địa chỉ');
    expect(parts.map((part) => part.text).join('')).toBe(text);
    const short = shortened(parts).map((part) => part.text).join('');
    expect(short).toContain('khách xác nhận địa chỉ rồi');
    expect(short.length).toBeLessThan(300);
    expect(short.startsWith('… ') && short.endsWith(' …')).toBe(true);
  });
});

it('tells what became of the chosen documents', () => {
  const sources = [new Source({ id: 'a' }), new Source({ id: 'b' }), new Source({ id: 'c', error: 'file_damaged' })];
  expect(tellAdded(new Added({ sources, known: ['x'] }))).toBe('Đã thêm 2 tài liệu. 1 tài liệu đã có sẵn trong bộ. 1 tài liệu chưa đọc được.');
});
it('names the files that could not be opened, which are not in the list', () => {
  const sources = [new Source({ id: 'a', name: 'a.txt' }), new Source({ name: 'b.txt', error: 'gone' }), new Source({ name: 'c.txt', error: 'gone' })];
  expect(tellAdded(new Added({ sources, known: [] }))).toBe('Đã thêm 1 tài liệu. Chưa mở được: b.txt, c.txt.');
});
it('tells which documents took the place of older ones', () => {
  const sources = [new Source({ id: 'a' }), new Source({ id: 'b', replaced: true })];
  expect(tellAdded(new Added({ sources, known: [] }))).toBe('Đã thêm 1 tài liệu. Đã cập nhật 1 tài liệu.');
});
