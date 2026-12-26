import { NO_CONTENT_SCHEMA } from 'modules/api/constants';
import sendRequest from 'modules/api/utils/sendRequest';
import type { FollowLinkParams } from './types';

/**
 * Adds the merge request at a link to the queue.
 *
 * @example
 * ```ts
 * await followLink({ link: 'https://gitlab.com/a/b/-/merge_requests/1' })
 * ```
 */
export default function followLink({ link }: FollowLinkParams): Promise<void> {
  return sendRequest({
    method: 'POST',
    path: '/follows',
    body: { link },
    schema: NO_CONTENT_SCHEMA,
  });
}
