import { describe, expect, it } from 'vitest';
import stubReply from 'modules/api/testUtils/stubReply';

describe('followLink()', async () => {
  const { default: followLink } = await import('.');

  it('should send the link', async () => {
    const readRequests = stubReply({ status: 204 });

    await followLink({ link: 'https://git.example.com/a/-/merge_requests/1' });

    expect(readRequests()).toEqual([
      {
        method: 'POST',
        url: '/api/follows',
        body: { link: 'https://git.example.com/a/-/merge_requests/1' },
      },
    ]);
  });
});
