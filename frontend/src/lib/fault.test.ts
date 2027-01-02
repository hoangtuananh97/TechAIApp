import { beforeEach, expect, test, vi } from 'vitest';
import * as Privacy from '../api/localai/internal/api/privacyservice';
import { messageOf, unwrap, CallError } from './call';
import { noteFault } from './fault';

vi.mock('../api/localai/internal/api/privacyservice');

const noted = () => vi.mocked(Privacy.PageFault).mock.calls;

beforeEach(() => {
  vi.resetAllMocks();
  vi.useFakeTimers({ now: Date.now() + 60_000 * Math.random() * 1000 });
  vi.mocked(Privacy.PageFault).mockImplementation(() => Promise.resolve({ ok: true, data: true, error: null }) as never);
});

test('a call that never reached Go is noted with its cause', async () => {
  await expect(unwrap(Promise.reject(new TypeError('unknown method')), 0)).rejects.toBeInstanceOf(CallError);
  expect(noted()).toEqual([['call', 'TypeError: unknown method']]);
});

test('a refusal of Go is not noted again, and neither is a call that was given up', async () => {
  await expect(unwrap(Promise.resolve({ ok: false, error: { code: 'busy', message_vi: 'Bận' } }) as never, 0)).rejects.toThrow('Bận');
  const given = Object.assign(new Error('stop'), { name: 'CancelError' });
  await expect(unwrap(Promise.reject(given), 0)).rejects.toBeInstanceOf(CallError);
  messageOf(new CallError('busy', 'Bận'));
  expect(noted()).toEqual([]);
});

test('a mistake in the page is noted once, and again when it comes back later', () => {
  messageOf(new RangeError('odd'));
  messageOf(new RangeError('odd'));
  expect(noted()).toEqual([['page', 'RangeError: odd']]);
  vi.advanceTimersByTime(10_000);
  messageOf(new RangeError('odd'));
  expect(noted()).toHaveLength(2);
});

test('noting never makes a mistake of its own', async () => {
  vi.mocked(Privacy.PageFault).mockImplementation(() => Promise.reject(new Error('gone')) as never);
  noteFault('page', 'text');
  vi.mocked(Privacy.PageFault).mockImplementation(() => { throw new Error('gone'); });
  noteFault('page', null);
  await Promise.resolve();
  expect(noted()).toEqual([['page', 'text'], ['page', 'null']]);
});
