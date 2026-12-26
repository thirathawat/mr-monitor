import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

describe('useFlow()', async () => {
  const fetchFlowSpy = vi.fn();
  vi.doMock('modules/api/services/fetchFlow', () => ({
    default: fetchFlowSpy,
  }));
  const { default: useFlow } = await import('.');

  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('should ask again only on a visit after five minutes', async () => {
    fetchFlowSpy.mockResolvedValue({});
    const client = new QueryClient();
    const visit = async () => {
      const { unmount } = renderHook(() => useFlow(30), {
        wrapper: ({ children }: { children: ReactNode }) => (
          <QueryClientProvider client={client}>{children}</QueryClientProvider>
        ),
      });
      await act(() => vi.advanceTimersByTimeAsync(4 * 60_000));
      unmount();
    };

    await visit();
    await visit();
    expect(fetchFlowSpy).toHaveBeenCalledExactlyOnceWith({
      days: 30,
      signal: expect.any(AbortSignal),
    });

    await visit();
    expect(fetchFlowSpy).toHaveBeenCalledTimes(2);
  });
});
