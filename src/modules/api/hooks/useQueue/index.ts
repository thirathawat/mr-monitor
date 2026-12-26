import { useQuery, type UseQueryResult } from '@tanstack/react-query';
import { QueryKey } from 'modules/api/keys';
import fetchQueue from 'modules/api/services/fetchQueue';
import type { Queue } from 'modules/api/types';
import { REFRESH_INTERVAL_MS } from './constants';

/** The queue, kept fresh while somebody looks at it. */
export default function useQueue(): UseQueryResult<Queue> {
  return useQuery({
    queryKey: [QueryKey.Queue],
    queryFn: fetchQueue,
    refetchInterval: REFRESH_INTERVAL_MS,
  });
}
