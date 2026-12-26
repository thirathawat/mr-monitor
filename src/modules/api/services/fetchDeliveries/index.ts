import { DELIVERIES_SCHEMA } from 'modules/api/constants';
import type { Deliveries } from 'modules/api/types';
import sendRequest from 'modules/api/utils/sendRequest';
import type { FetchDeliveriesParams } from './types';

/**
 * Loads on which watched branches the merge requests of the viewer are.
 *
 * @returns The branches by the ID of a merge request
 *
 * @example
 * ```ts
 * const { [item.id]: branches } = await fetchDeliveries({ signal })
 * ```
 */
export default async function fetchDeliveries({
  signal,
}: FetchDeliveriesParams): Promise<Deliveries> {
  const { mergeRequests } = await sendRequest({
    method: 'GET',
    path: '/deliveries',
    signal,
    schema: DELIVERIES_SCHEMA,
  });
  return Object.fromEntries(
    mergeRequests.map(({ id, branches }) => [id, branches]),
  );
}
