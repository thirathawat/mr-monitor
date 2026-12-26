import { describe, expect, it } from 'vitest';
import readSample from 'modules/api/testUtils/readSample';
import stubReply from 'modules/api/testUtils/stubReply';

describe('fetchDeliveries()', async () => {
  const { default: fetchDeliveries } = await import('.');
  const { signal } = new AbortController();

  it('should list the branches by merge request', async () => {
    const readRequests = stubReply({
      body: readSample('responses/deliveries.json'),
    });

    expect(await fetchDeliveries({ signal })).toEqual({
      '42': [
        { name: 'beta', state: 'CURRENT' },
        { name: 'dev', state: 'OUTDATED' },
      ],
      '43': [],
    });
    expect(readRequests()).toEqual([{ method: 'GET', url: '/api/deliveries' }]);
  });
});
