import { NO_CONTENT_SCHEMA } from 'modules/api/constants';
import sendRequest from 'modules/api/utils/sendRequest';
import type { DeleteMarkParams } from './types';

/**
 * Takes back what was noted about a merge request.
 *
 * @example
 * ```ts
 * await deleteMark({ kind: 'follows', id: '42' })
 * ```
 */
export default function deleteMark({
  kind,
  id,
}: DeleteMarkParams): Promise<void> {
  return sendRequest({
    method: 'DELETE',
    path: `/${kind}/${encodeURIComponent(id)}`,
    schema: NO_CONTENT_SCHEMA,
  });
}
