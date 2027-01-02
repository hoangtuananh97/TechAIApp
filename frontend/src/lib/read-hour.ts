/** Reads "9", "9h30" and "9:30" as "09:30". Empty when there is no such hour. */
export function readHour(text: string): string {
  const [, hour = '', minute = ''] = /^\s*(\d{1,2})\s*(?:[:hg.]\s*(\d{2})?)?\s*$/i.exec(text) ?? [];
  return hour && Number(hour) < 24 && Number(minute) < 60 ? `${hour.padStart(2, '0')}:${minute.padStart(2, '0')}` : '';
}
