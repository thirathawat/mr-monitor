export interface FetchFlowParams {
  /** How many days up to today the report is about. */
  days: number;
  /** Cancels the request. */
  signal: AbortSignal;
}
