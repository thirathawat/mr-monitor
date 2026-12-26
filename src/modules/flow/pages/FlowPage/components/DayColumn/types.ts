import type { FlowDay } from 'modules/api/types';

export interface DayColumnProps {
  day: FlowDay;
  /** The count of a column that fills the chart. */
  highest: number;
  onPoint: (date: string) => void;
}
