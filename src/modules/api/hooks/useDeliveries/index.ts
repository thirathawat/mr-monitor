import { useQuery, type UseQueryResult } from '@tanstack/react-query';
import { QueryKey } from 'modules/api/keys';
import fetchDeliveries from 'modules/api/services/fetchDeliveries';
import type { Deliveries } from 'modules/api/types';
import { REFRESH_INTERVAL_MS } from './constants';

/** The watched branches, which GitLab needs longer for than for the queue. */
export default function useDeliveries(): UseQueryResult<Deliveries> {
  return useQuery({
    queryKey: [QueryKey.Deliveries],
    queryFn: fetchDeliveries,
    staleTime: REFRESH_INTERVAL_MS,
    refetchInterval: REFRESH_INTERVAL_MS,
    // Every row uses this, and a row that comes back is no reason to ask again.
    retryOnMount: false,
  });
}
