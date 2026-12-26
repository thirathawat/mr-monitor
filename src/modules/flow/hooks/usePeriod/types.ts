export interface UsePeriodResult {
  /** How many days up to today the page is about. */
  days: number;
  setDays: (days: number) => void;
}
