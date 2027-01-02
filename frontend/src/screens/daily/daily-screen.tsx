import { DailyPage } from './daily-page';
import { ReportPage } from './report-page';

/** report: the day whose report is open, or nothing for the board. */
export function DailyScreen({ report, onReport }: { report?: string; onReport: (day?: string) => void }) {
  return report ? <ReportPage day={report} onDay={onReport} onBack={() => onReport()} /> : <DailyPage onReport={onReport} />;
}
