import type { FlowSummary } from 'modules/api/types';

export interface SummaryTilesProps {
  current: FlowSummary;
  /** The same number of days before. */
  previous: FlowSummary;
  days: number;
}
