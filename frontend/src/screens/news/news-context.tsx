import { createContext, useContext, useEffect, useState, useSyncExternalStore, type ReactNode } from 'react';
import { useAppEvent } from '../../lib/use-app-event';
import { NewsStore, type NewsState } from './news-store';

const Context = createContext<NewsStore | null>(null);

export function NewsProvider({ children }: { children: ReactNode }) {
  const [store] = useState(() => new NewsStore());
  useAppEvent('news.changed', store.onChanged);
  useAppEvent('news.state', store.onState);
  useAppEvent('news.review', store.onReview);
  useEffect(() => void store.load(), [store]);
  return <Context value={store}>{children}</Context>;
}

export function useNewsStore(): NewsStore {
  const store = useContext(Context);
  if (!store) throw new Error('news need a NewsProvider');
  return store;
}

/** Reads one part of the state and draws again only when that part changes. */
export function useNews<T>(select: (state: NewsState) => T): T {
  const store = useNewsStore();
  return useSyncExternalStore(store.subscribe, () => select(store.state));
}
