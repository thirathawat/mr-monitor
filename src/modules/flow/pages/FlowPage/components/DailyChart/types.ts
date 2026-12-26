import type { FlowDay } from 'modules/api/types';

export interface DailyChartProps {
  /** At least one day has a merge. */
  days: FlowDay[];
}
