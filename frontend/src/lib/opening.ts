/** The beginning of a text, up to a whole word. The rest belongs in a tooltip. */
export const opening = (text: string, most: number) => (text.length > most ? `${text.slice(0, text.lastIndexOf(' ', most) + 1 || most).trimEnd()}…` : text);
