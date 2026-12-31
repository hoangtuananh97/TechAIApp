// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
import { createContext, useContext, useEffect, useState, useSyncExternalStore, type ReactNode } from 'react';
import { useAppEvent } from '../../lib/use-app-event';
import { SpeakStore, type SpeakState } from './speak-store';

const Context = createContext<SpeakStore | null>(null);

export function SpeakProvider({ children }: { children: ReactNode }) {
  const [store] = useState(() => new SpeakStore());
  useAppEvent('speak.changed', store.onChanged);
  useAppEvent('speak.list', store.loadList);
  useEffect(() => void store.load(), [store]);
  useEffect(() => void store.loadList(), [store]);
  return <Context value={store}>{children}</Context>;
}

export function useSpeakStore(): SpeakStore {
  const store = useContext(Context);
  if (!store) throw new Error('reading aloud needs a SpeakProvider');
  return store;
}

export function useSpeak(): SpeakState {
  const store = useSpeakStore();
  return useSyncExternalStore(store.subscribe, () => store.state);
}
