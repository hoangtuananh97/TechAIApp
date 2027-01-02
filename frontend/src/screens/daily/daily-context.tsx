import { createContext, useContext, useEffect, useState, useSyncExternalStore, type ReactNode } from 'react';
import { useAppEvent } from '../../lib/use-app-event';
import { DailyStore, type DailyState } from './daily-store';

const Context = createContext<DailyStore | null>(null);

export function DailyProvider({ children }: { children: ReactNode }) {
  const [store] = useState(() => new DailyStore());
  useAppEvent('daily.changed', store.onChanged);
  useEffect(() => void store.load(), [store]);
  // The computer may have slept until another day.
  useEffect(() => {
    window.addEventListener('focus', store.onChanged);
    return () => window.removeEventListener('focus', store.onChanged);
  }, [store]);
  return <Context value={store}>{children}</Context>;
}

export function useDailyStore(): DailyStore {
  const store = useContext(Context);
  if (!store) throw new Error('the tasks need a DailyProvider');
  return store;
}

/** Reads one part of the state and draws again only when that part changes. */
export function useDaily<T>(select: (state: DailyState) => T): T {
  const store = useDailyStore();
  return useSyncExternalStore(store.subscribe, () => select(store.state));
}
