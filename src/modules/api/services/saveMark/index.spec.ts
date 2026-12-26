import { describe, expect, it } from 'vitest';
import stubReply from 'modules/api/testUtils/stubReply';

describe('saveMark()', async () => {
  const { default: saveMark } = await import('.');

  it('should send what the mark holds', async () => {
    const readRequests = stubReply({ status: 204 });

    await saveMark({ kind: 'snoozes', id: '42', body: { revision: 'r1' } });
    await saveMark({
      kind: 'self-reviews',
      id: '42',
      body: { headSha: 'abc' },
    });

    expect(readRequests()).toEqual([
      { method: 'PUT', url: '/api/snoozes/42', body: { revision: 'r1' } },
      { method: 'PUT', url: '/api/self-reviews/42', body: { headSha: 'abc' } },
    ]);
  });
});
