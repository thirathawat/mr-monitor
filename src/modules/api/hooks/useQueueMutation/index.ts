import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { QueryKey } from 'modules/api/keys';
import type { QueueMutation, UseQueueMutationParams } from './types';

/** Changes something that the queue shows and is pending until it was reloaded. */
export default function useQueueMutation<Variables>({
  mutationFn,
  onDone,
}: UseQueueMutationParams<Variables>): QueueMutation<Variables> {
  const client = useQueryClient();
  // The mutation forgets its error when it starts again, but the problem stays in
  // view until another try is over.
  const [problem, setProblem] = useState<Error | null>(null);
  const { mutate, variables, isPending } = useMutation({
    mutationFn: (params: Variables) => mutationFn(params),
    onError: setProblem,
    onSuccess: async (_reply, params) => {
      setProblem(null);
      await client.invalidateQueries({ queryKey: [QueryKey.Queue] });
      onDone(params);
    },
  });

  return {
    isPending,
    problem,
    start: (params) => {
      setProblem(null);
      mutate(params);
    },
    retry: () => {
      if (variables !== undefined) {
        mutate(variables);
      }
    },
  };
}
