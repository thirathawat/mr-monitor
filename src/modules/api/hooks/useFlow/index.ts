import {
  keepPreviousData,
  useQuery,
  type UseQueryResult,
} from '@tanstack/react-query';
import { QueryKey } from 'modules/api/keys';
import fetchFlow from 'modules/api/services/fetchFlow';
import type { Flow } from 'modules/api/types';
import { STALE_TIME_MS } from './constants';

/** The report about the last days. The one before stays while another loads. */
export default function useFlow(days: number): UseQueryResult<Flow> {
  return useQuery({
    queryKey: [QueryKey.Flow, days],
    queryFn: ({ signal }) => fetchFlow({ days, signal }),
    staleTime: STALE_TIME_MS,
    placeholderData: keepPreviousData,
  });
}
