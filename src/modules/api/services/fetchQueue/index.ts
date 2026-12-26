import { QUEUE_SCHEMA } from 'modules/api/constants';
import type { Queue } from 'modules/api/types';
import sendRequest from 'modules/api/utils/sendRequest';
import type { FetchQueueParams } from './types';

/**
 * Loads the merge requests by whom they wait for.
 *
 * @example
 * ```ts
 * const { yours } = await fetchQueue({ signal })
 * ```
 */
export default function fetchQueue({
  signal,
}: FetchQueueParams): Promise<Queue> {
  return sendRequest({
    method: 'GET',
    path: '/queue',
    signal,
    schema: QUEUE_SCHEMA,
  });
}
