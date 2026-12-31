// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
import { use } from 'react';
import { Loose, markLoose } from './loose';
import { Markdown } from './markdown';
import { plainMath } from './plain-math';

/** The words of an assistant. */
export function TextBubble({ text, writing = false }: { text: string; writing?: boolean }) {
  const loose = use(Loose);
  if (!text.trim()) return null; // some models write empty lines before they use a tool
  return (
    <div className="w-fit max-w-full rounded-[4px_14px_14px_14px] border border-border bg-surface-primary px-4 py-3 shadow-sm dark:bg-surface-secondary">
      <Markdown text={plainMath(markLoose(text, loose))} writing={writing} />
    </div>
  );
}
