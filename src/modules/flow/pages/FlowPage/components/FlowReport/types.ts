import type { Flow } from 'modules/api/types';

export interface FlowReportProps {
  flow: Flow;
  /** The report is still about the period that was chosen before. */
  isOutdated: boolean;
}
