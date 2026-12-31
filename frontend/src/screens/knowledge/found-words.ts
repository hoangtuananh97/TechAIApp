import { plainText } from '../../lib/plain-text';

/** A stretch of a text. found: it is what the person looked for. */
export type Part = { text: string; found: boolean };

type Word = { from: number; to: number; plain: string };
/** Chinese and Japanese have no spaces, so each sign is a word there. Wide and narrow letters are the usual ones, as in internal/knowledge/search.go. */
const WORD = /[\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}ー][\p{M}ﾞﾟ]*|(?:(?![\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}ー])[\p{L}\p{M}\p{N}])+/gu;
/** English words are found in every form, as in internal/knowledge/english.go. No syllable of Vietnamese ends like this. */
const rootOf = (word: string) => {
  if (!/^[a-z]{4,}$/.test(word)) return word;
  const root = word.replace(/(?:ies|ied)$/, 'y').replace(/(?<![sui])s$|(?<!e)ed$|(?<=[aeiouy].*)ing$/, '');
  return root.length > 4 ? root.replace(/e$/, '').replace(/([^aeiouylsz])\1$/, '$1') : root;
};
const wordsOf = (text: string): Word[] => [...text.matchAll(WORD)].map((match) => ({ from: match.index, to: match.index + match[0].length, plain: rootOf(plainText(match[0].normalize('NFKC'))) }));

/**
 * Divides a text into what was found and the rest, however the accents were typed. Words that stand together in the search are
 * marked together, and single ones only where no two stand together: one syllable of Vietnamese without accents fits too much.
 * A short one ("và", "có") counts by itself only when nothing longer was looked for.
 */
export function markWords(text: string, search: string): Part[] {
  const wanted = wordsOf(search).map(({ plain }) => plain);
  const pairs = new Set(wanted.slice(1).map((word, i) => `${wanted[i]} ${word}`));
  const long = wanted.filter((word) => word.length > 2);
  const single = new Set(long.length ? long : wanted);
  const words = wordsOf(text);
  const joined = words.map(({ plain }, i) => i > 0 && pairs.has(`${words[i - 1]?.plain} ${plain}`));
  const together = joined.includes(true);

  const parts: Part[] = [];
  let at = 0;
  const add = (to: number, found: boolean) => {
    const last = parts.at(-1);
    if (to <= at) return;
    if (last?.found === found) last.text += text.slice(at, to);
    else parts.push({ text: text.slice(at, to), found });
    at = to;
  };
  words.forEach(({ from, to, plain }, i) => {
    if (!joined[i] && !joined[i + 1] && (together || !single.has(plain))) return;
    add(from, joined[i] === true); // the space between two words that belong together is marked too
    add(to, true);
  });
  add(text.length, false);
  return parts;
}

/** A piece without the signs that mark a heading in it. */
export const readable = (piece: string) => piece.replace(/^#{1,6}\s+/gm, '');

const BEFORE = 90; // letters that lead up to the first found word
const MOST = 280;

/** The part of a long text around the best place: the first one where words stand together, or else the first found word. */
export function shortened(parts: Part[]): Part[] {
  const best = parts.find(({ text, found }) => found && /\s/.test(text)) ?? parts.find(({ found }) => found);
  const text = parts.map((part) => part.text).join('');
  const start = best ? parts.slice(0, parts.indexOf(best)).reduce((sum, part) => sum + part.text.length, 0) : 0;
  const end = start + (best?.text.length ?? 0);
  const space = text.indexOf(' ', start - BEFORE);
  const from = start <= BEFORE ? 0 : space >= 0 && space < start ? space + 1 : start - BEFORE; // some texts have no spaces
  const last = text.lastIndexOf(' ', from + MOST);
  const to = text.length - from <= MOST ? text.length : Math.max(last > end ? last : from + MOST, end);

  let at = 0;
  const out = parts.flatMap(({ text: own, found }) => {
    const kept = own.slice(Math.max(0, from - at), Math.max(0, to - at));
    at += own.length;
    return kept ? [{ text: kept, found }] : [];
  });
  if (from > 0) out.unshift({ text: '… ', found: false });
  if (to < text.length) out.push({ text: ' …', found: false });
  return out;
}
