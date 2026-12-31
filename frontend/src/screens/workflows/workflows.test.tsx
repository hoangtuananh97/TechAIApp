// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
import { act, fireEvent, render, screen } from '@testing-library/react';
import { useSyncExternalStore } from 'react';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import * as Service from '../../api/localai/internal/api/workflowservice';
import { FormNode } from '../../api/localai/internal/api';
import { RunView, type FileRef } from '../../api/localai/internal/flow';
import { ToastProvider } from '../../components/toast';
import { FileField } from './file-field';
import { readField, shownValue, toForm, type FormField } from './form-values';
import type { Graph } from './graph';
import { ReadingCard } from './reading-card';
import { RunPhotos } from './run-photos';
import { canResume } from './run-states';
import { isShown, readSegments, withValue } from './setting-values';
import { Manifest, Setting } from '../../api/localai/internal/flow';
import { WorkflowsStore } from './workflows-store';

vi.mock('../../api/localai/internal/api/workflowservice');

const field = (type: string, settings: object, more = {}) => {
  const found = readField(FormNode.createFrom({ node: type, type: `${type}@1`, settings, endings: [], many: false, max_size: 0, ...more }), 'Tên ô');
  if (!found) throw new Error(`no field for ${type}`);
  return found;
};

describe('the form before a run', () => {
  const text = field('in.text', { name: 'Tên', default: 'Cuộc họp', required: true });
  const choice = field('in.choice', { options: ['Tiếng Việt', 'Tiếng Anh', 7] });
  const yes = field('in.bool', { default: true });
  const files = field('in.files', {}, { many: true, endings: ['.pdf'] });

  it('shows what the workflow has ready until something is typed', () => {
    expect(shownValue(text, {})).toBe('Cuộc họp');
    expect(shownValue(text, { 'in.text': '' })).toBe('');
    expect(shownValue(choice, {})).toBe('Tiếng Việt');
  });
  it('names a field after its node when it has no name', () => expect(files.name).toBe('Tên ô'));
  it('sends what is shown, and leaves out what is empty', () => {
    expect(toForm([text, choice, yes, files], { 'in.bool': false, 'in.files': [] })).toEqual({ 'in.text': 'Cuộc họp', 'in.choice': 'Tiếng Việt', 'in.bool': false });
  });
  it('knows no field for a kind it was not made for', () => expect(readField(FormNode.createFrom({ node: 'x', type: 'in.moon@1', settings: {} }), '')).toBeNull());
});

describe('the files of a form', () => {
  const go = vi.mocked(Service);
  const answer = <T,>(data: T) => Promise.resolve({ ok: true, data, error: null }) as never;
  const photo = (n: number, name = `anh-${n}.jpg`): FileRef => ({ id: `id-${n}`, name, size: 1000 });
  const photos = (n: number) => Array.from({ length: n }, (_, i) => photo(i + 1));
  const many = field('in.files', { folder: true }, { many: true, endings: ['.jpg'], max_size: 9 });
  const single = field('in.file', {}, { endings: ['.jpg'], max_size: 9 });
  let store = new WorkflowsStore();
  const onChange = vi.fn();
  const chosen = (of = many) => store.state.forms.w?.[of.node];
  const choose = (value: unknown, of = many) => act(async () => store.fill('w', of.node, () => value));
  function Form({ of }: { of: FormField & { control: 'files' } }) {
    const { forms } = useSyncExternalStore(store.subscribe, () => store.state);
    return <FileField workflow="w" field={of} value={forms.w?.[of.node]} onChange={(how) => { onChange(); store.fill('w', of.node, how); }} />;
  }
  const open = (of: FormField = many) => render(<ToastProvider><Form of={of as FormField & { control: 'files' }} /></ToastProvider>);
  const show = (start: FileRef[] = []) => {
    store.fill('w', many.node, () => start);
    return open();
  };
  /** A dialog that gives its answer later. */
  const later = (call: { mockImplementation: (how: () => never) => unknown }) => {
    let give = (_: unknown) => {};
    call.mockImplementation(() => new Promise((resolve) => { give = resolve; }) as never);
    return (data: unknown) => act(async () => give({ ok: true, data, error: null }));
  };
  const button = (name: string) => screen.getByRole<HTMLButtonElement>('button', { name });
  const press = (name: string) => act(async () => { fireEvent.click(button(name)); });
  const rows = () => screen.queryAllByRole('button', { name: /^Bỏ anh-/ }).map((one) => one.getAttribute('aria-label')?.slice(3));
  const folderGives = (files: FileRef[], skipped: string[] = []) => go.PickFolderFiles.mockImplementation(() => answer({ files, skipped }));
  const forgotten = () => go.ForgetFile.mock.calls.map(([id]) => id);

  beforeEach(() => {
    vi.resetAllMocks();
    store = new WorkflowsStore();
    go.Thumb.mockImplementation(() => answer(''));
    go.ForgetFile.mockImplementation(() => answer(true));
  });

  it('offers a folder only where the workflow allows it', () => {
    open(field('in.files', {}, { many: true }));
    button('Chọn các tệp');
    expect(screen.queryByRole('button', { name: 'Chọn thư mục' })).toBeNull();
  });

  it('adds what a folder has to the list', async () => {
    folderGives([photo(2), photo(3)]);
    show([photo(1)]);
    await press('Chọn thư mục');
    expect(go.PickFolderFiles).toHaveBeenCalledWith('w', 'in.files');
    expect(rows()).toEqual(['anh-1.jpg', 'anh-2.jpg', 'anh-3.jpg']);
    screen.getByText(/^3 tệp · 3\sKB$/);
  });

  it('changes nothing when the person cancels', async () => {
    folderGives([photo(1)], ['a.heic']);
    show();
    await press('Chọn thư mục');
    onChange.mockClear();
    go.PickFolderFiles.mockImplementation(() => answer(null));
    go.PickFiles.mockImplementation(() => answer([]));
    await press('Chọn thư mục');
    await press('Chọn các tệp');
    expect(onChange).not.toHaveBeenCalled();
    screen.getByText('Bỏ qua 1 tệp không đọc được: a.heic');
  });

  it('names the first three files that were left out, until the next pick', async () => {
    folderGives([photo(1)], ['a.heic', 'b.heic', 'c.heic', 'd.heic', 'e.heic']);
    go.PickFiles.mockImplementation(() => answer([photo(2)]));
    show();
    await press('Chọn thư mục');
    screen.getByText('Bỏ qua 5 tệp không đọc được: a.heic, b.heic, c.heic, …');
    await press('Chọn các tệp');
    expect(screen.queryByText(/^Bỏ qua/)).toBeNull();
  });

  it('says when a folder has nothing to use, until everything is removed', async () => {
    folderGives([], ['a.heic', 'b.heic', 'c.heic']);
    show(photos(2));
    await press('Chọn thư mục');
    screen.getByText('Thư mục này không có tệp nào dùng được.');
    screen.getByText('Bỏ qua 3 tệp không đọc được: a.heic, b.heic, c.heic');
    expect(onChange).not.toHaveBeenCalled();
    await press('Bỏ hết');
    expect(screen.queryByText('Thư mục này không có tệp nào dùng được.')).toBeNull();
    expect(screen.queryByText(/^Bỏ qua/)).toBeNull();
  });

  it('lets only one button work at a time', async () => {
    const give = later(go.PickFolderFiles);
    show();
    await press('Chọn thư mục');
    const states = () => ['Chọn thư mục', 'Chọn các tệp'].map((name) => [button(name).disabled, button(name).getAttribute('aria-busy')]);
    expect(states()).toEqual([[true, 'true'], [true, null]]);
    await give(null);
    expect(states()).toEqual([[false, null], [false, null]]);
  });

  it('draws the first 20 of many files, and asks for no other small picture', async () => {
    show(photos(25));
    expect(rows()).toHaveLength(20);
    screen.getByText('và 5 tệp nữa');
    screen.getByText(/^25 tệp · 25\sKB$/);
    expect(go.Thumb).toHaveBeenCalledTimes(20);
    await press('Bỏ hết');
    expect(forgotten()).toEqual(photos(25).map(({ id }) => id));
    expect(chosen()).toEqual([]);
    expect(rows()).toEqual([]);
  });

  it('has no total for one file', () => {
    show(photos(1));
    expect(screen.queryByText(/^1 tệp/)).toBeNull();
    expect(screen.queryByRole('button', { name: 'Bỏ hết' })).toBeNull();
  });

  it('keeps a copy as long as another file with the same content stands in the list', async () => {
    const noise = vi.spyOn(console, 'error').mockImplementation(() => {});
    show([photo(1), photo(1, 'anh-hai.jpg')]);
    expect(noise).not.toHaveBeenCalled(); // React would tell about two rows with one key
    noise.mockRestore();
    await press('Bỏ anh-1.jpg');
    expect(rows()).toEqual(['anh-hai.jpg']);
    expect(go.ForgetFile).not.toHaveBeenCalled();
    await press('Bỏ anh-hai.jpg');
    expect(rows()).toEqual([]);
    expect(forgotten()).toEqual(['id-1']);
  });

  it('forgets each content once when everything is removed', async () => {
    show([photo(1), photo(1, 'anh-hai.jpg'), photo(2)]);
    await press('Bỏ hết');
    expect(forgotten()).toEqual(['id-1', 'id-2']);
  });

  it('takes no file twice, but takes one with the same content and another name', async () => {
    folderGives([photo(1), photo(2)]);
    go.PickFiles.mockImplementation(() => answer([photo(2), photo(2, 'anh-hai.jpg')]));
    show();
    await press('Chọn thư mục');
    await press('Chọn thư mục');
    expect(rows()).toEqual(['anh-1.jpg', 'anh-2.jpg']);
    await press('Chọn các tệp');
    expect(rows()).toEqual(['anh-1.jpg', 'anh-2.jpg', 'anh-hai.jpg']);
    expect(go.ForgetFile).not.toHaveBeenCalled();
  });

  it('says why a pick was refused, and keeps the list', async () => {
    folderGives([photo(1)], ['a.heic']);
    show();
    await press('Chọn thư mục');
    screen.getByText(/^Bỏ qua 1 tệp/);
    go.PickFolderFiles.mockImplementation(() => Promise.resolve({ ok: false, data: null, error: { code: 'files_many', message_vi: 'Nhiều tệp quá.' } }) as never);
    await press('Chọn thư mục');
    screen.getByText('Nhiều tệp quá.');
    expect(rows()).toEqual(['anh-1.jpg']);
    expect(screen.queryByText(/^Bỏ qua/)).toBeNull();
    expect(['Chọn thư mục', 'Chọn các tệp'].map((name) => button(name).disabled)).toEqual([false, false]);
    expect(go.ForgetFile).not.toHaveBeenCalled();
  });

  it('adds to what stands there when a long pick ends, also on a page that was opened again', async () => {
    const give = later(go.PickFolderFiles);
    const page = show([photo(1), photo(2)]);
    await press('Chọn thư mục');
    page.unmount();
    open();
    await press('Bỏ anh-1.jpg');
    await give({ files: [photo(3)], skipped: [] });
    expect(rows()).toEqual(['anh-2.jpg', 'anh-3.jpg']);
    expect(forgotten()).toEqual(['id-1']);
  });

  it.each([
    ['forgets the file that another one replaces', photo(2), ['id-1']],
    ['forgets nothing when the same file is chosen again', photo(1), []],
  ])('%s', async (_, next, gone) => {
    const give = later(go.PickFiles);
    open(single);
    await press('Chọn tệp');
    await choose(photo(1), single); // on the page that was opened again meanwhile
    await give([next]);
    expect(chosen(single)).toEqual(next);
    expect(forgotten()).toEqual(gone);
  });
});

describe('a run that reads photos', () => {
  const CHECK = /so lại số tiền với giấy/;
  const CARDS = [/^Tên và địa chỉ có thể sai dấu/, /^Ảnh và bảng còn được giữ/];
  const graphOf = (type: string) => ({ format: 1, id: 'w', rev: 1, name: '', nodes: [{ id: 'files', type: 'in.files@1', pos: [0, 0] }, { id: 'read', type, pos: [0, 0] }], edges: ['files.f>read.f'] }) as Graph;
  const show = (type: string, state: string, node: object, names = ['mat-truoc.jpg', 'mat-sau.jpg'], Shown = ReadingCard) => {
    vi.mocked(Service.Thumb).mockResolvedValue({ ok: true, data: '', error: null });
    vi.mocked(Service.Picture).mockResolvedValue({ ok: true, data: 'data:image/jpeg;base64,AA', error: null });
    const view = RunView.createFrom({ id: 'r', workflow: 'w', rev: 1, state, progress: 0, created_at: '', options: { form: { files: names.map((name) => ({ id: 'same', name, size: 1 })) } }, nodes: [{ node: 'read', done: 0, failed: 0, ...node }], errors: [] });
    render(<Shown graph={graphOf(type)} view={view} />);
  };

  it('tells what to check and what is kept after it read ID cards', () => {
    show('id.read@1', 'done', { state: 'done', done: 2 });
    screen.getByText('2 tệp được đọc từ ảnh');
    CARDS.forEach((text) => screen.getByText(text));
    expect(screen.queryByText(CHECK)).toBeNull();
  });
  it('says the same as before after it read other papers', () => {
    show('doc.read@1', 'done', { state: 'done', done: 2 });
    screen.getByText(CHECK);
    CARDS.forEach((text) => expect(screen.queryByText(text)).toBeNull());
  });
  it('shows the photo of a card that is being read', async () => {
    await act(async () => show('id.read@1', 'running', { state: 'running', items: 2, done: 1 }));
    screen.getByText('Ảnh đang đọc');
    screen.getByText('mat-sau.jpg');
  });
  it('still lists the photos afterwards and shows one large', async () => {
    await act(async () => show('id.read@1', 'done', { state: 'done', done: 2 }, ['a.jpg', 'b.jpg', 'giay.pdf'], RunPhotos));
    screen.getByText('Ảnh đã chọn (2)');
    expect(screen.queryByText('giay.pdf')).toBeNull();
    expect(Service.Picture).not.toHaveBeenCalled();
    await act(async () => fireEvent.click(screen.getByRole('button', { name: /b\.jpg/ })));
    expect(Service.Picture).toHaveBeenCalledExactlyOnceWith({ id: 'same', name: 'b.jpg', size: 1 });
    screen.getByRole('img', { name: 'b.jpg' });
  });
  it('draws many photos in parts', async () => {
    await act(async () => show('id.read@1', 'done', { state: 'done', done: 45 }, Array.from({ length: 45 }, (_, i) => `${i}.jpg`), RunPhotos));
    expect(screen.getAllByRole('listitem')).toHaveLength(20);
    await act(async () => fireEvent.click(screen.getByText('Xem thêm 20')));
    await act(async () => fireEvent.click(screen.getByText('Xem thêm 5')));
    expect(screen.getAllByRole('listitem')).toHaveLength(45);
  });
});

describe('settings', () => {
  const setting = Setting.createFrom({ id: 'way', title_vi: '', control: 'select', default: 'a' });
  it('stores only what differs from the default', () => {
    expect(withValue(setting, { other: 1 }, 'b')).toEqual({ other: 1, way: 'b' });
    expect(withValue(setting, { other: 1, way: 'b' }, 'a')).toEqual({ other: 1 });
  });
  it('shows a setting only while the one it depends on fits', () => {
    const child = Setting.createFrom({ id: 'more', title_vi: '', control: 'text', show_if: { way: 'b' } });
    const manifest = new Manifest({ type: 'x', settings: [setting, child] });
    expect(isShown(child, manifest, {})).toBe(false);
    expect(isShown(child, manifest, { way: 'b' })).toBe(true);
  });
  it('reads only the known parts of a text from a file', () => {
    expect(readSegments([{ text: 'a', onclick: 'x' }, 'b', { var: 'v_1', label: 3 }])).toEqual([{ text: 'a' }, { var: 'v_1' }]);
  });
});

describe('events of a run', () => {
  const view = (state: string, more = {}) => RunView.createFrom({ id: 'r', workflow: 'w', rev: 1, state, progress: 0, created_at: '', options: {}, nodes: [{ node: 'a', state: 'running', done: 0, failed: 0 }], errors: [], ...more });
  const good = <T,>(data: T) => ({ ok: true, data, error: null });
  const nodeMoved = (done: number, failed = 0) => ({ run: 'r', workflow: 'w', node: 'a', state: 'running', items: 4, done, failed, fraction: done / 4 });

  it('moves the node and the run without asking again', async () => {
    vi.mocked(Service.View).mockResolvedValue(good(view('running')));
    const store = new WorkflowsStore();
    await store.loadView('r');
    store.onNode(nodeMoved(2));
    store.onRun({ run: 'r', workflow: 'w', state: 'running', code: '', progress: 0.5 });
    expect(store.state.views.r?.nodes[0]).toMatchObject({ done: 2, items: 4 });
    expect(store.state.views.r?.progress).toBe(0.5);
    expect(store.state.fractions.r?.a).toBe(0.5);
    expect(Service.View).toHaveBeenCalledTimes(1);
  });

  it('asks for the rest when the run has ended or something failed', async () => {
    vi.mocked(Service.View).mockReset().mockResolvedValue(good(view('running')));
    vi.mocked(Service.Runs).mockResolvedValue(good([]));
    vi.mocked(Service.Questions).mockResolvedValue(good([]));
    const store = new WorkflowsStore();
    await store.loadView('r');
    store.onNode(nodeMoved(1, 1));
    await vi.waitFor(() => expect(Service.View).toHaveBeenCalledTimes(2));
    vi.mocked(Service.View).mockResolvedValue(good(view('done', { code: 'partial' })));
    store.onRun({ run: 'r', workflow: 'w', state: 'done', code: 'partial', progress: 1 });
    await vi.waitFor(() => expect(store.state.views.r?.code).toBe('partial'));
    expect(Service.Questions).toHaveBeenCalled();
  });

  it('goes on only with a run that was cut off or had errors', () => {
    expect([view('interrupted'), view('failed'), view('done', { code: 'partial' }), view('done'), view('cancelled'), view('running')].map(canResume)).toEqual([true, true, true, false, false, false]);
  });
});
