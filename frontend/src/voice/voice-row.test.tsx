import { act, fireEvent, render, screen } from '@testing-library/react';
import { expect, test, vi } from 'vitest';
import { t } from '../lib/translate';
import { useDictation } from './use-dictation';
import { VoiceButton } from './voice-button';
import { VoiceRow } from './voice-row';

let loaded = () => {};
let opened = () => {};
const calls: string[] = [];
const yes = { ok: true, data: true, error: null };
vi.mock('../api/localai/internal/api', () => ({
  VoiceService: {
    Prepare: () => (calls.push('prepare'), new Promise((resolve) => (loaded = () => resolve(yes)))),
    Opened: async () => (calls.push('opened'), yes),
  },
}));
vi.mock('./microphone', async (original) => ({ ...(await original<object>()), openMicrophone: () => new Promise((resolve) => (opened = () => resolve({ close: () => {} }))) }));

function Row() {
  const voice = useDictation({ onWords: () => {}, onProblem: () => {} });
  return voice.state === 'off' || voice.state === 'opening' ? <VoiceButton voice={voice} onClick={voice.start} /> : <VoiceRow voice={voice} />;
}

test('the microphone turns while the model that hears loads', async () => {
  vi.useFakeTimers();
  render(<Row />);
  await act(async () => void fireEvent.click(screen.getByRole('button', { name: t('voice.start') })));
  expect(calls).toEqual(['prepare']); // a microphone takes its time to wake up, and the model uses it
  // Nothing says that the person can speak before the microphone really hears. A second click changes nothing.
  expect(screen.queryByText(t('voice.speak'))).toBeNull();
  await act(async () => void fireEvent.click(screen.getByRole('button', { name: t('voice.opening') })));
  await act(async () => opened());
  expect(calls).toEqual(['prepare', 'opened']);
  expect(screen.getByText(t('voice.speak'))).toBeTruthy();
  expect(screen.queryByRole('img')).toBeNull(); // a loaded model answers at once: nothing may flash
  await act(() => vi.advanceTimersByTimeAsync(300));
  expect(screen.getByRole('img', { name: t('voice.loading') }).dataset.tip).toBe(t('voice.loading_tip'));
  await act(async () => loaded());
  expect(screen.queryByRole('img')).toBeNull();
  vi.useRealTimers();
});
