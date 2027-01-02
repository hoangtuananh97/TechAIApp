import { act, render } from '@testing-library/react';
import { afterEach, beforeEach, expect, test, vi } from 'vitest';
import { openMicrophone, useReadyMicrophone } from './microphone';

type Port = { onmessage: ((event: { data: Float32Array }) => void) | null };
let ports: Port[] = [];
let answer: (() => void)[] = []; // lets the system hand over the microphone
let stopped = 0;
let ended: (() => void)[] = [];
const sound = new Float32Array(320).fill(0.1);

beforeEach(() => {
  ports = [];
  answer = [];
  ended = [];
  stopped = 0;
  vi.spyOn(document, 'hasFocus').mockReturnValue(true);
  vi.stubGlobal('AudioContext', class {
    state = 'running';
    audioWorklet = { addModule: async () => {} };
    resume = async () => {};
    close = async () => void (this.state = 'closed');
    createMediaStreamSource = () => ({ connect: () => {} });
  });
  vi.stubGlobal('AudioWorkletNode', class {
    port: Port = { onmessage: null };
    constructor() {
      ports.push(this.port);
    }
  });
  const track = { stop: () => stopped++, addEventListener: (_: string, lost: () => void) => ended.push(lost) };
  const stream = { getTracks: () => [track], getAudioTracks: () => [track] };
  vi.stubGlobal('navigator', { mediaDevices: { getUserMedia: vi.fn(() => new Promise((resolve) => answer.push(() => resolve(stream)))) } });
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

const asked = () => vi.mocked(navigator.mediaDevices.getUserMedia).mock.calls.length;
const settle = () => act(async () => void (await new Promise((done) => setTimeout(done))));
/** The microphone of the system wakes up. */
async function wake(n = 0) {
  answer[n]?.();
  await settle();
  ports[n]?.onmessage?.({ data: sound });
  await settle();
}
function Page({ on }: { on: boolean }) {
  useReadyMicrophone(on);
  return null;
}

test('the microphone stays shut until somebody asks, and shuts after use', async () => {
  const page = render(<Page on={false} />);
  await settle();
  expect(asked()).toBe(0);
  const frames: Float32Array[] = [];
  const opening = openMicrophone((frame) => frames.push(frame), () => {});
  await wake();
  const microphone = await opening;
  expect(frames).toHaveLength(1); // the first sound is not lost
  microphone.close();
  microphone.close();
  expect(stopped).toBe(1);
  page.unmount();
});

test('one that is kept ready hears at once, again and again, and nothing is kept before', async () => {
  const page = render(<Page on />);
  await wake();
  ports[0]?.onmessage?.({ data: sound });
  for (let time = 0; time < 2; time++) {
    const frames: Float32Array[] = [];
    const microphone = await openMicrophone((frame) => frames.push(frame), () => {});
    expect(frames).toHaveLength(0);
    ports[0]?.onmessage?.({ data: sound });
    expect(frames).toHaveLength(1);
    microphone.close();
    ports[0]?.onmessage?.({ data: sound });
    expect(frames).toHaveLength(1);
  }
  expect([asked(), stopped]).toEqual([1, 0]);
  page.unmount();
  expect(stopped).toBe(1);
});

test('it shuts a while after the person went to another program, and opens when they are back', async () => {
  const page = render(<Page on />);
  await wake();
  vi.useFakeTimers();
  window.dispatchEvent(new Event('blur'));
  vi.advanceTimersByTime(5_000);
  window.dispatchEvent(new Event('focus'));
  vi.advanceTimersByTime(60_000);
  expect(stopped).toBe(0); // only a short look elsewhere
  window.dispatchEvent(new Event('blur'));
  vi.advanceTimersByTime(60_000);
  expect(stopped).toBe(1);
  window.dispatchEvent(new Event('focus'));
  expect(asked()).toBe(2);
  vi.useRealTimers();
  page.unmount();
});

test('a window that nobody uses does not open it, and one that is hidden shuts it', async () => {
  vi.mocked(document.hasFocus).mockReturnValue(false);
  const page = render(<Page on />);
  expect(asked()).toBe(0);
  window.dispatchEvent(new Event('focus'));
  expect(asked()).toBe(1);
  await wake();
  vi.useFakeTimers();
  vi.spyOn(document, 'hidden', 'get').mockReturnValue(true);
  document.dispatchEvent(new Event('visibilitychange'));
  vi.advanceTimersByTime(60_000);
  expect(stopped).toBe(1);
  vi.useRealTimers();
  page.unmount();
});

test('leaving the page while the system still opens it does not leave it open', async () => {
  render(<Page on />).unmount();
  await wake();
  expect(stopped).toBe(1);
});

test('one that was pulled out is replaced at the next click', async () => {
  const page = render(<Page on />);
  await wake();
  ended[0]?.();
  const opening = openMicrophone(() => {}, () => {});
  expect(asked()).toBe(2);
  await wake(1);
  (await opening).close();
  page.unmount();
});

test('a refusal is told at the click, and the next click asks again', async () => {
  const no = () => Promise.reject(new DOMException('no', 'NotAllowedError'));
  vi.mocked(navigator.mediaDevices.getUserMedia).mockImplementation(no);
  const page = render(<Page on />);
  await settle();
  await expect(openMicrophone(() => {}, () => {})).rejects.toMatchObject({ text: 'voice.denied' });
  expect(asked()).toBe(2);
  page.unmount();
});
