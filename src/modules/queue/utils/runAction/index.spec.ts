import { describe, expect, it } from 'vitest';
import stubReply from 'modules/api/testUtils/stubReply';
import createItem from 'modules/queue/testUtils/createItem';

describe('runAction()', async () => {
  const { default: runAction } = await import('.');

  it.each`
    action                    | request
    ${'SNOOZE'}               | ${{ method: 'PUT', url: '/api/snoozes/42', body: { revision: 'r1' } }}
    ${'WAKE'}                 | ${{ method: 'DELETE', url: '/api/snoozes/42' }}
    ${'MARK_SELF_REVIEWED'}   | ${{ method: 'PUT', url: '/api/self-reviews/42', body: { headSha: 'abc' } }}
    ${'UNMARK_SELF_REVIEWED'} | ${{ method: 'DELETE', url: '/api/self-reviews/42' }}
    ${'UNFOLLOW'}             | ${{ method: 'DELETE', url: '/api/follows/42' }}
  `('should ask the server for $action', async ({ action, request }) => {
    const readRequests = stubReply({ status: 204 });

    await runAction({ item: createItem(), action });

    expect(readRequests()).toEqual([request]);
  });
});
