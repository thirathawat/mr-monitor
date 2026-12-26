import { FLOW_SCHEMA } from 'modules/api/constants';
import type { Flow } from 'modules/api/types';
import sendRequest from 'modules/api/utils/sendRequest';
import { UNKNOWN_TIME_ZONE } from './constants';
import type { FetchFlowParams } from './types';

/**
 * Loads how fast the merge requests of the viewer got merged lately. A day begins
 * where the viewer is.
 *
 * @example
 * ```ts
 * const { current, previous } = await fetchFlow({ days: 30, signal })
 * ```
 */
export default function fetchFlow({
  days,
  signal,
}: FetchFlowParams): Promise<Flow> {
  const { timeZone } = Intl.DateTimeFormat().resolvedOptions();
  const query = new URLSearchParams({
    days: String(days),
    // Some browsers leave it out instead.
    timeZone: !timeZone || timeZone === UNKNOWN_TIME_ZONE ? 'UTC' : timeZone,
  });
  return sendRequest({
    method: 'GET',
    path: `/flow?${query}`,
    signal,
    schema: FLOW_SCHEMA,
  });
}
