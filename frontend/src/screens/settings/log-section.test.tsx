import { Clipboard } from '@wailsio/runtime';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { beforeEach, expect, test, vi } from 'vitest';
import { AppInfo, Problem } from '../../api/localai/internal/api';
import * as Privacy from '../../api/localai/internal/api/privacyservice';
import { ToastProvider } from '../../components/toast';
import { LogSection } from './log-section';

vi.mock('../../api/localai/internal/api/privacyservice');
vi.mock('@wailsio/runtime', async (original) => ({ ...(await original<object>()), Clipboard: { SetText: vi.fn() } }));

const LINE = '2027-01-02 20:31:05 call.failed call=Hear code=speech_failed why=speech_engine_crashed';
const shows = (...problems: Problem[]) => vi.mocked(Privacy.GetLog).mockImplementation(() => Promise.resolve({ ok: true, data: problems, error: null }) as never);
const open = () => render(<ToastProvider><LogSection info={new AppInfo({ name: 'App thử', version: '1.2.3', os: 'darwin' })} /></ToastProvider>);

beforeEach(() => {
  vi.resetAllMocks();
  shows(new Problem({ at: new Date().toISOString(), text: 'Bộ nghe giọng nói dừng giữa chừng.', line: LINE }), new Problem({ at: new Date().toISOString(), text: 'Lỗi cũ', line: 'older' }));
});

test('says what went wrong in plain words; codes are behind Advanced', async () => {
  open();
  expect(await screen.findByText('Bộ nghe giọng nói dừng giữa chừng.')).toBeTruthy();
  expect(screen.queryByText(/call\.failed/)).toBeNull();
  fireEvent.click(screen.getByRole('button', { name: 'Nâng cao' }));
  expect(screen.getByText(/call\.failed call=Hear/)).toBeTruthy();
});

test('copies all of it with the version and the system', async () => {
  open();
  fireEvent.click(await screen.findByRole('button', { name: 'Chép nhật ký' }));
  await waitFor(() => expect(Clipboard.SetText).toHaveBeenCalledWith(`App thử 1.2.3 (darwin)\n${LINE}\nolder`));
});

test('can be read again after the mistake was made once more', async () => {
  shows();
  open();
  expect(await screen.findByText('Chưa có lỗi nào')).toBeTruthy();
  expect(screen.queryByRole('button', { name: 'Chép nhật ký' })).toBeNull();
  expect(screen.queryByRole('button', { name: 'Nâng cao' })).toBeNull();
  shows(new Problem({ at: new Date().toISOString(), text: 'Lỗi mới', line: LINE }));
  fireEvent.click(screen.getByRole('button', { name: 'Làm mới' }));
  expect(await screen.findByText('Lỗi mới')).toBeTruthy();
});
