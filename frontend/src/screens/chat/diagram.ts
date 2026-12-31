import { t } from '../../lib/translate';

/*
 * A diagram as an assistant writes it: one line for each step, from top to bottom, in a code block named so-do.
 *
 *   Nhận đơn
 *   Kiểm tra: đủ **chữ ký** chưa
 *   Lưu {xanh lá: Tự động} | Gọi khách {vàng: Cần người làm}
 *
 * Small models have to manage it, so everything that can be understood is taken, and nothing is an error.
 */

export type Colour = 'green' | 'blue' | 'yellow' | 'red' | 'orange' | '';
export type Box = { name: string; about: string; label: string; colour: Colour };

// A Map, because the word comes from a model: an object also answers to “constructor”.
const COLOURS = new Map<string, Colour>(Object.entries({
  'xanh lá': 'green', 'xanh lá cây': 'green', 'xanh lục': 'green', xanh: 'green', green: 'green',
  'xanh dương': 'blue', 'xanh lam': 'blue', 'xanh biển': 'blue', 'xanh da trời': 'blue', blue: 'blue',
  vàng: 'yellow', yellow: 'yellow', đỏ: 'red', red: 'red', cam: 'orange', orange: 'orange', xám: '', gray: '', grey: '',
}));

export const isDiagram = (language = '') => /^(?:so-do|sodo|sơ-đồ|diagram)$/i.test(language.trim().normalize('NFC'));

/** The steps, each with the boxes that stand side by side in it. */
export function readDiagram(text: string): Box[][] {
  return text
    .normalize('NFC')
    .split(/\n|\s*(?:→|↓|⇒|--+>|->|=>)\s*/)
    .map((line) => line.replace(/^\s*(?:[-*+]\s+|\d{1,2}[.)]\s+)/, '').split('|').map(box).filter(({ name }) => /[\p{L}\d]/u.test(name)))
    .filter((boxes) => boxes.length > 0);
}

function box(raw: string): Box {
  let label = '';
  let colour: Colour = '';
  const words = raw
    .replace(/\{([^{}]*)(?:\}|$)/g, (_, inside: string) => { // also one that is still being written
      const [first = '', ...rest] = inside.split(':');
      const known = COLOURS.get(first.trim().toLowerCase());
      if (known !== undefined) colour = known;
      label = plainWords(known === undefined ? inside : rest.join(':'));
      return '';
    })
    // The numbers of sources are only checked in sentences.
    .replace(/[ \t]?\[\d{1,2}(?:\s*,\s*\d{1,2})*\]/g, '')
    .trim();
  const [, name = words, about = ''] = /^(\*\*[^*]+):\*\*\s+(.+)$/.exec(words) ?? /^((?:\*\*[^*]+\*\*|[^*:]|:(?!\s))+):\s+(.+)$/.exec(words) ?? [];
  // “**Name:** about” leaves its bold open.
  return { name: name.split('**').length % 2 === 0 ? `${name}**` : name, about, label, colour };
}

const plainWords = (text: string) => text.replace(/\*\*/g, '').trim();

const BLOCK = /^([ \t]*)(`{3,}|~{3,})[ \t]*(\S+)[ \t]*\n([\s\S]*?)(?:\n?^[ \t]*\2[ \t]*$|$(?![\s\S]))/gm;

/** Text for places that draw no boxes, such as a file: the steps become a list. */
export function withoutDiagrams(text: string): string {
  return text.replace(BLOCK, (raw: string, indent: string, _fence: string, language: string, inside: string) => {
    if (!isDiagram(language)) return raw;
    const told = ({ name, about, label }: Box) => (name.includes('**') ? name : `**${name}**`) + (about && `: ${about}`) + (label && ` (${label})`);
    return readDiagram(inside).flatMap((boxes, i) => {
      const [only] = boxes;
      return boxes.length === 1 && only ? [`${indent}${i + 1}. ${told(only)}`] : [`${indent}${i + 1}. ${t('chat.side_by_side')}`, ...boxes.map((one) => `${indent}   - ${told(one)}`)];
    }).join('\n');
  });
}
