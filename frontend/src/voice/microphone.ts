import { useEffect } from 'react';
import type { TextKey } from '../lib/translate';

const RATE = 16_000;

export class MicrophoneError extends Error {
  /** cause is what the web view said. */
  constructor(readonly text: TextKey, cause?: unknown) {
    super(text, { cause });
  }
}

/** connected is when the system handed the microphone over; until it hears takes longer. */
export type Microphone = { connected: number; close: () => void };

const WARM_UP = 2000; // a microphone that is switched off gives only zeros; the meter then tells that nothing is heard
const AWAY = 30_000; // the person is in another program for so long

type Listener = { onFrame: (frame: Float32Array) => void; onLost: () => void };

/** The open microphone. Who speaks and the page that keeps it ready share it; it closes after the last of them. */
type Line = { ready: Promise<number>; hears: boolean; listener: Listener | null; holds: number; resume: () => void; close: () => void };

let line: Line | null = null;

function hold(listener: Listener | null): { mine: Line; leave: () => void } {
  const mine = (line ??= connect());
  mine.holds++;
  if (listener) mine.listener = listener;
  let left = false;
  const leave = () => {
    if (left) return;
    left = true;
    if (listener && mine.listener === listener) mine.listener = null;
    if (--mine.holds > 0) return;
    if (line === mine) line = null;
    mine.close();
  };
  return { mine, leave };
}

/**
 * Opens the microphone; the system asks the person the first time. Nothing is recorded to the disk.
 * It is ready when real sound comes in, not when it is connected: a microphone needs a moment to wake up.
 */
export async function openMicrophone(onFrame: Listener['onFrame'], onLost: Listener['onLost']): Promise<Microphone> {
  if (!navigator.mediaDevices?.getUserMedia) throw new MicrophoneError('voice.no_support');
  const { mine, leave } = hold({ onFrame, onLost });
  mine.resume(); // one that was opened without a click may have to wait for it
  try {
    return { connected: await mine.ready, close: leave };
  } catch (error) {
    leave();
    throw error;
  }
}

/** Says whether it is open already, so that nobody has to wait for it. */
export const microphoneHears = () => line?.hears === true;

/** Keeps the microphone open while the person is on the page, so that it hears from the click on. What it hears before is dropped. */
export function useReadyMicrophone(on: boolean) {
  useEffect(() => {
    if (!on || !navigator.mediaDevices?.getUserMedia) return;
    let leave: (() => void) | null = null;
    let away: ReturnType<typeof setTimeout> | undefined;
    const shut = () => {
      leave?.();
      leave = null;
    };
    const back = () => {
      clearTimeout(away);
      if (leave) return;
      const held = hold(null);
      leave = held.leave;
      held.mine.ready.catch(() => {
        held.leave(); // the click tells why
        if (leave === held.leave) leave = null;
      });
    };
    const gone = () => {
      clearTimeout(away);
      away = setTimeout(shut, AWAY);
    };
    const hidden = () => document.hidden && gone();
    if (document.hasFocus()) back(); // nobody may be there, such as when the app opens by itself
    window.addEventListener('focus', back);
    window.addEventListener('blur', gone);
    document.addEventListener('visibilitychange', hidden);
    return () => {
      window.removeEventListener('focus', back);
      window.removeEventListener('blur', gone);
      document.removeEventListener('visibilitychange', hidden);
      clearTimeout(away);
      shut();
    };
  }, [on]);
}

function connect(): Line {
  // Both take a while, so they start together.
  const context = new AudioContext({ sampleRate: RATE });
  const loaded = context.audioWorklet.addModule('/microphone-worklet.js');
  loaded.catch(() => undefined); // looked at below
  const resume = () => void context.resume().catch(() => undefined); // may stay open for long, so nothing waits for it
  resume();
  let stream: MediaStream | null = null;
  let closed = false;
  const close = () => {
    closed = true;
    stream?.getTracks().forEach((track) => track.stop());
    stream = null;
    if (context.state !== 'closed') void context.close();
  };
  const open = async () => {
    try {
      // Echo cancelling is off: on a Mac it makes the sound of all other apps quieter.
      stream = await navigator.mediaDevices.getUserMedia({ audio: { channelCount: 1, echoCancellation: false, noiseSuppression: true, autoGainControl: true } });
    } catch (error) {
      const name = error instanceof DOMException ? error.name : '';
      throw new MicrophoneError(name === 'NotAllowedError' ? 'voice.denied' : name === 'NotFoundError' || name === 'OverconstrainedError' ? 'voice.no_microphone' : 'voice.busy', error);
    }
    const connected = Date.now();
    if (closed) {
      close(); // given up while the system was asking
      return connected;
    }
    try {
      // Unplugged; not sent when we stop it ourselves. The next one who speaks gets a new line.
      stream.getAudioTracks()[0]?.addEventListener('ended', () => {
        if (line === mine) line = null;
        mine.listener?.onLost();
      });
      await loaded;
      const tap = new AudioWorkletNode(context, 'microphone', { numberOfOutputs: 0, channelCount: 1, channelCountMode: 'explicit' });
      const awake = new Promise<void>((resolve) => {
        setTimeout(resolve, WARM_UP);
        tap.port.onmessage = ({ data }: MessageEvent<Float32Array>) => {
          mine.listener?.onFrame(data);
          if (data.some((sample) => sample !== 0)) resolve();
        };
      });
      if (stream) context.createMediaStreamSource(stream).connect(tap);
      resume(); // the first try may have been refused while the system was asking
      await awake;
      mine.hears = true;
    } catch (error) {
      throw new MicrophoneError('voice.busy', error);
    }
    return connected;
  };
  const mine: Line = { ready: open(), hears: false, listener: null, holds: 0, resume, close };
  return mine;
}
