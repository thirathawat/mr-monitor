import { describe, expect, it } from 'vitest';
import readSample from 'modules/api/testUtils/readSample';
import stubReply from 'modules/api/testUtils/stubReply';

describe('fetchQueue()', async () => {
  const { default: fetchQueue } = await import('.');
  const { signal } = new AbortController();

  it('should read everything that the server sends', async () => {
    const sample = readSample('responses/queue.json');
    const readRequests = stubReply({ body: sample });

    const queue = await fetchQueue({ signal });

    expect(JSON.parse(JSON.stringify(queue).replaceAll('.000Z', 'Z'))).toEqual(
      sample,
    );
    expect(queue.yours[0]?.createdAt).toEqual(new Date('2026-03-01T09:00:00Z'));
    expect(readRequests()).toEqual([{ method: 'GET', url: '/api/queue' }]);
  });

  it('should refuse a link that is not a web address', async () => {
    const sample = readSample('responses/queue.json') as {
      yours: { url: string }[];
    };
    const yours = sample.yours.map((item) => ({
      ...item,
      url: 'javascript:alert(1)',
    }));
    stubReply({ body: { ...sample, yours } });

    await expect(fetchQueue({ signal })).rejects.toHaveProperty(
      'code',
      'REPLY_UNREADABLE',
    );
  });
});
