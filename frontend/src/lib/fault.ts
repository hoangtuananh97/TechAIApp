import { PrivacyService } from '../api/localai/internal/api';

const AGAIN = 5000; // the same mistake within so many milliseconds is one
let last = { text: '', at: 0 };

/** Notes in the log of the app what went wrong in the page. Go leaves out what could be private. */
export function noteFault(where: 'call' | 'page' | 'microphone', error: unknown) {
  const what = error instanceof Error ? `${error.name}: ${error.message}` : String(error);
  const text = `${where} ${what}`;
  if (text === last.text && Date.now() - last.at < AGAIN) return;
  last = { text, at: Date.now() };
  try {
    PrivacyService.PageFault(where, what).catch(() => undefined);
  } catch {
    // There is nobody left to tell.
  }
}

/** Notes what nothing in the page caught. */
export function watchFaults() {
  window.addEventListener('error', ({ error }) => error && noteFault('page', error)); // without an error it is only a hint of the web view
  window.addEventListener('unhandledrejection', ({ reason }) => noteFault('page', reason));
}
