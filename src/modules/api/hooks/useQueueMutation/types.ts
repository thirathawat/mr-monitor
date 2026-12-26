export interface UseQueueMutationParams<Variables> {
  mutationFn: (variables: Variables) => Promise<void>;
  /** Called after the queue was loaded again, also when that failed. */
  onDone: (variables: Variables) => void;
}

export interface QueueMutation<Variables> {
  isPending: boolean;
  /** Why the latest try failed. */
  problem: Error | null;
  start: (variables: Variables) => void;
  /** Does the same once more. */
  retry: () => void;
}
