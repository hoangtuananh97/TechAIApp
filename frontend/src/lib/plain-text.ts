// Changed for TechAIApp. Original: Emree - Local AI, see NOTICE.
/** Makes words comparable whatever way they are typed: "bao gia" also finds "Báo giá". Go does the same in internal/parsers/fold.go. */
export const plainText = (text: string) => text.toLowerCase().normalize('NFD').replace(/\p{M}/gu, '').replaceAll('đ', 'd');

/** Whether every word looked for stands in one of the texts. */
export const hasWords = (wanted: string, ...texts: string[]) => {
  const text = plainText(texts.join(' '));
  return plainText(wanted).split(/\s+/).every((word) => text.includes(word));
};
