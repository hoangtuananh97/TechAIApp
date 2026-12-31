import type { Token } from 'marked';
import { createContext, type ReactNode } from 'react';
import { cn, FOCUS } from '../../lib/class-names';
import { t } from '../../lib/translate';

/** Sentences of an answer that rest on none of the documents, as Go found them: written as they stand in the text, and in the same order. */
export const Loose = createContext<string[]>([]);

/*
 * A sentence may hold bold words or reach over the cells of a row, so it is marked in the text before that is read as Markdown.
 * Each piece of text between then gets marks of its own.
 */
const FROM = '\u2e28';
const TO = '\u2e29';
const unmarked = (text: string) => text.replaceAll(FROM, '((').replaceAll(TO, '))');

export function markLoose(text: string, loose: string[]): string {
  let rest = unmarked(text);
  let out = '';
  for (const one of loose.map(unmarked)) {
    const at = rest.indexOf(one);
    if (at < 0) continue;
    out += rest.slice(0, at) + FROM + one + TO;
    rest = rest.slice(at + one.length);
  }
  return out + rest;
}

/** Gives every text inside a mark a pair of its own. The first of a sentence has one sign, those that go on have two. */
export function spreadMarks<T extends Token[] | null>(tokens: T): T {
  let inside = 0; // texts of this sentence so far
  const each = (all: Token[]) => all.forEach((token) => {
    if (token.type === 'table') {
      const { header, rows } = token as { header: { tokens: Token[] }[]; rows: { tokens: Token[] }[][] };
      [header, ...rows].flat().forEach((cell) => each(cell.tokens));
    } else if (token.type === 'list') (token as { items: { tokens: Token[] }[] }).items.forEach((item) => each(item.tokens));
    else if ('tokens' in token && token.tokens) each(token.tokens);
    else if ('text' in token) token.text = own(String(token.text), token.type === 'text');
  });
  const own = (text: string, words: boolean) => {
    if (!inside && !text.includes(FROM)) return text;
    return text.split(new RegExp(`(${FROM}|${TO})`)).map((part) => {
      if (part === FROM) inside = 1;
      else if (part === TO) inside = 0;
      else if (inside && words && part.trim()) return (inside++ > 1 ? FROM + FROM : FROM) + part + TO;
      else return part;
      return '';
    }).join('');
  };
  if (tokens) each(tokens);
  return tokens;
}

const MARKED = new RegExp(`(${FROM}+[^${TO}]*${TO})`);

/** Words in which the marked sentences are underlined. The rest is drawn by `draw`. */
export const withLoose = (text: string, draw: (text: string) => ReactNode): ReactNode =>
  !text.includes(FROM) ? draw(text) : text.split(MARKED).map((part, i) => {
    if (i % 2 === 0) return <span key={i}>{draw(part)}</span>;
    const first = !part.startsWith(FROM + FROM);
    return (
      <span key={i} data-loose data-tip={t('chat.loose')} {...(first && { tabIndex: 0, 'aria-description': t('chat.loose') })} className={cn('cursor-help rounded-sm underline decoration-text-muted decoration-dotted decoration-[1.5px] underline-offset-4', FOCUS)}>
        {draw(part.replaceAll(FROM, '').replaceAll(TO, ''))}
      </span>
    );
  });
