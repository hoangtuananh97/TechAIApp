import { useEffect, useRef } from 'react';
import { useNews, useNewsStore } from './news-context';

/** The picture of an article. It is only asked for when the article comes into view, and leaves no hole when there is none. */
export function NewsPicture({ item }: { item: number }) {
  const store = useNewsStore();
  const src = useNews((state) => state.pictures[item]);
  const box = useRef<HTMLDivElement>(null);
  const known = src !== undefined;
  useEffect(() => {
    if (known || !box.current) return;
    const observer = new IntersectionObserver((seen) => seen.some(({ isIntersecting }) => isIntersecting) && void store.loadPicture(item));
    observer.observe(box.current);
    return () => observer.disconnect();
  }, [store, item, known]);
  if (src === '') return null;
  return (
    <div ref={box} className="h-[84px] w-[126px] shrink-0 overflow-hidden rounded-[10px] bg-surface-tertiary">
      {src && <img src={src} alt="" draggable={false} className="size-full object-cover" />}
    </div>
  );
}
