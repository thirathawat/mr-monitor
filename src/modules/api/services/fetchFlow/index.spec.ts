import { describe, expect, it, vi } from 'vitest';
import readSample from 'modules/api/testUtils/readSample';
import stubReply from 'modules/api/testUtils/stubReply';

describe('fetchFlow()', async () => {
  const { default: fetchFlow } = await import('.');
  const { signal } = new AbortController();

  it('should load the report for days in the time zone of the viewer', async () => {
    vi.stubEnv('TZ', 'Asia/Bangkok');
    const readRequests = stubReply({
      body: readSample('responses/flow.json'),
    });

    const flow = await fetchFlow({ days: 30, signal });

    expect(readRequests()).toEqual([
      { method: 'GET', url: '/api/flow?days=30&timeZone=Asia%2FBangkok' },
    ]);
    expect(flow.current).toEqual({
      count: 3,
      medianSeconds: 90_000,
      p75Seconds: 180_000,
    });
    expect(flow.days).toHaveLength(2);
    expect(flow.slowest[0]?.createdAt).toEqual(
      new Date('2026-02-28T09:00:00Z'),
    );
    expect(flow.aging[0]?.timeToMergeSeconds).toBeNull();
  });

  it.each(['Etc/Unknown', undefined])(
    'should ask in UTC when the browser says its time zone is %s',
    async (timeZone) => {
      vi.spyOn(
        Intl.DateTimeFormat.prototype,
        'resolvedOptions',
      ).mockReturnValue({
        timeZone,
      } as Intl.ResolvedDateTimeFormatOptions);
      const readRequests = stubReply({
        body: readSample('responses/flow.json'),
      });

      await fetchFlow({ days: 30, signal });

      expect(readRequests()).toEqual([
        { method: 'GET', url: '/api/flow?days=30&timeZone=UTC' },
      ]);
    },
  );
});
