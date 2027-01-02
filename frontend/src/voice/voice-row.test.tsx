import { act, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, expect, test, vi } from 'vitest';
import { t } from '../lib/translate';
import { useDictation } from './use-dictation';
import { VoiceButton } from './voice-button';
import { VoiceRow } from './voice-row';

let loaded = () => {};
let opened = () => {};
let calls: string[] = [];
let hear = () => {};
let closed = 0;
let kept = false; // the microphone was open before the click
const yes = { ok: true, data: true, error: null };
vi.mock('../api/localai/internal/api', () => ({
  VoiceService: {
    Prepare: () => (calls.push('prepare'), new Promise((resolve) => (loaded = () => resolve(yes)))),
    Opened: async () => (calls.push('opened'), yes),
  },
}));
vi.mock('../lib/settings-context', () => ({ useSetting: () => false }));
vi.mock('./microphone', async (original) => ({
  ...(await original<object>()),
  microphoneHears: () => kept,
  openMicrophone: (onFrame: (frame: Float32Array) => void) => {
    calls.push('microphone');
    hear = () => onFrame(new Float32Array(320).fill(0.1));
    return new Promise((resolve) => (opened = () => resolve({ connected: 0, close: () => closed++ })));
  },
}));
const heard = vi.hoisted(() => ({ frames: 0 }));
vi.mock('./speech-cutter', async (original) => {
  const real = await original<typeof import('./speech-cutter')>();
  return { ...real, SpeechCutter: class extends real.SpeechCutter { push(frame: Float32Array) { heard.frames++; return super.push(frame); } } };
});

beforeEach(() => {
  vi.useFakeTimers();
  calls = [];
  heard.frames = closed = 0;
  kept = false;
});
afterEach(() => vi.useRealTimers());

function Row() {
  const voice = useDictation({ onWords: () => {}, onProblem: () => {} });
  return voice.state === 'off' || voice.state === 'opening' ? <VoiceButton voice={voice} onClick={voice.start} /> : <VoiceRow voice={voice} />;
}

const press = () => act(async () => void fireEvent.click(screen.getByRole('button', { name: t('voice.start') })));
const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));
const count = () => screen.queryByRole('timer')?.textContent;
const speaking = () => screen.queryByText(t('voice.speak')) !== null;

test('a count of five comes first, and nothing is recorded before it is over', async () => {
  render(<Row />);
  await press();
  expect(calls.toSorted()).toEqual(['microphone', 'prepare']); // both begin with the click, not after the count
  expect(screen.getByRole('dialog', { name: t('voice.count_title') })).toBeTruthy();
  expect(count()).toBe('5');
  await act(async () => opened());
  hear();
  await pass(4000);
  expect([count(), speaking(), heard.frames]).toEqual(['1', false, 0]);
  await pass(1000);
  hear();
  expect([screen.queryByRole('dialog'), speaking(), heard.frames]).toEqual([null, true, 1]);
  expect(calls).toHaveLength(3);
});

test('a microphone that is slower than the count is waited for', async () => {
  render(<Row />);
  await press();
  await pass(7000);
  expect(screen.getByText(t('voice.count_wait'))).toBeTruthy();
  expect(speaking()).toBe(false);
  await act(async () => opened());
  expect(speaking()).toBe(true);
});

test('cancel in the middle shuts the microphone, but the second half of a double click does not cancel', async () => {
  render(<Row />);
  await press();
  await act(async () => opened());
  const behind = screen.getByRole('dialog').parentElement!;
  fireEvent.pointerDown(behind);
  expect(count()).toBe('5');
  await pass(2000);
  fireEvent.click(screen.getByRole('button', { name: t('common.cancel') }));
  expect([count(), closed]).toEqual([undefined, 1]);
  await pass(5000);
  expect(speaking()).toBe(false);
  expect(screen.getByRole('button', { name: t('voice.start') })).toBeTruthy();
});

test('there is no count when the microphone is open already', async () => {
  kept = true;
  render(<Row />);
  await press();
  expect(count()).toBeUndefined();
  await act(async () => opened());
  expect(speaking()).toBe(true);
  // The second half of a double click lands on the buttons that end it.
  for (const name of ['voice.cancel', 'voice.keep', 'voice.send'] as const) fireEvent.click(screen.getByRole('button', { name: t(name) }), { detail: 2 });
  expect(speaking()).toBe(true);
  fireEvent.click(screen.getByRole('button', { name: t('voice.cancel') }), { detail: 1 });
  expect(speaking()).toBe(false);
});

test('the microphone turns while the model that hears loads', async () => {
  kept = true;
  render(<Row />);
  await press();
  await act(async () => opened());
  expect(screen.queryByRole('img')).toBeNull(); // a loaded model answers at once: nothing may flash
  await pass(300);
  expect(screen.getByRole('img', { name: t('voice.loading') }).dataset.tip).toBe(t('voice.loading_tip'));
  await act(async () => loaded());
  expect(screen.queryByRole('img')).toBeNull();
});
