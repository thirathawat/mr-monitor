export interface ProblemNoticeProps {
  /** What a request rejected with. */
  error: Error;
  isRetrying: boolean;
  onRetry: () => void;
}
