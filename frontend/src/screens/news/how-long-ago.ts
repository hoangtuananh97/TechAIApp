import { formatTime } from '../../lib/format';
import { t } from '../../lib/translate';

/** "vừa xong", "25 phút trước", "3 giờ trước", then the time or the day. */
export function howLongAgo(iso: string, now = new Date()): string {
  const minutes = Math.floor((now.getTime() - Date.parse(iso)) / 60_000);
  if (minutes < 1) return t('news.just_now');
  if (minutes < 60) return t('news.minutes_ago', { n: String(minutes) });
  if (minutes < 12 * 60) return t('news.hours_ago', { n: String(Math.floor(minutes / 60)) });
  return formatTime(iso, now);
}
