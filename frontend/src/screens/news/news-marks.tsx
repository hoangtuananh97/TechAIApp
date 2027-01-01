import { CircleAlert, Flame, Info, Newspaper, ShieldAlert, TriangleAlert } from 'lucide-react';
import type { Grade, Item } from '../../api/localai/internal/news';
import { Pill } from '../../components/pill';
import { tellNumber } from '../../lib/read-number';
import { t } from '../../lib/translate';

const LEVEL = {
  critical: { icon: ShieldAlert, tone: 'bad', label: 'news.level_critical' },
  high: { icon: TriangleAlert, tone: 'slow', label: 'news.level_high' },
  medium: { icon: CircleAlert, tone: 'plain', label: 'news.level_medium' },
  low: { icon: Info, tone: 'info', label: 'news.level_low' },
} as const;

const why = ({ score, words, by_ai }: Grade) => (score > 0 ? t('news.by_score', { score: tellNumber(score, 1) }) : t(by_ai ? 'news.by_ai' : 'news.by_words', { words }));

/** Why an article stands where it does: how serious it is, and how many websites tell it. */
export function NewsMarks({ item: { grade, also } }: { item: Item }) {
  const level = LEVEL[grade.level as keyof typeof LEVEL];
  const told = also.length + 1;
  if (!level && told === 1) return null;
  return (
    <div className="mb-1 flex flex-wrap items-center gap-1.5">
      {level && <Pill icon={level.icon} tone={level.tone} tip={why(grade)}>{t(level.label)}</Pill>}
      {told > 1 && (level ? <Pill icon={Newspaper}>{t('news.told_by', { n: String(told) })}</Pill> : <Pill icon={Flame} tone="hot" tip={t('news.hot_why')}>{t('news.hot', { n: String(told) })}</Pill>)}
    </div>
  );
}
