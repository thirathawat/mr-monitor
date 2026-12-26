import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook } from '@testing-library/react';
import type { ReactNode } from 'react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

describe('useDeliveries()', async () => {
  const fetchDeliveriesSpy = vi.fn();
  vi.doMock('modules/api/services/fetchDeliveries', () => ({
    default: fetchDeliveriesSpy,
  }));
  const { default: useDeliveries } = await import('.');

  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('should look at the branches again every five minutes', async () => {
    fetchDeliveriesSpy.mockResolvedValue({});
    const client = new QueryClient();
    renderHook(() => useDeliveries(), {
      wrapper: ({ children }: { children: ReactNode }) => (
        <QueryClientProvider client={client}>{children}</QueryClientProvider>
      ),
    });

    await act(() => vi.advanceTimersByTimeAsync(4 * 60_000));
    expect(fetchDeliveriesSpy).toHaveBeenCalledTimes(1);

    await act(() => vi.advanceTimersByTimeAsync(60_000));
    expect(fetchDeliveriesSpy).toHaveBeenCalledTimes(2);
  });
});
