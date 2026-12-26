import { NO_CONTENT_SCHEMA } from 'modules/api/constants';
import sendRequest from 'modules/api/utils/sendRequest';
import type { SaveMarkParams } from './types';

/**
 * Notes something about a merge request that holds until it changes.
 *
 * @example
 * ```ts
 * await saveMark({ kind: 'snoozes', id: '42', body: { revision } })
 * ```
 */
export default function saveMark({
  kind,
  id,
  body,
}: SaveMarkParams): Promise<void> {
  return sendRequest({
    method: 'PUT',
    path: `/${kind}/${encodeURIComponent(id)}`,
    body,
    schema: NO_CONTENT_SCHEMA,
  });
}
