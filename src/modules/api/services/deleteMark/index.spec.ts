import { describe, expect, it } from 'vitest';
import stubReply from 'modules/api/testUtils/stubReply';

describe('deleteMark()', async () => {
  const { default: deleteMark } = await import('.');

  it('should name the mark', async () => {
    const readRequests = stubReply({ status: 204 });

    await deleteMark({ kind: 'follows', id: '42' });

    expect(readRequests()).toEqual([
      { method: 'DELETE', url: '/api/follows/42' },
    ]);
  });
});
