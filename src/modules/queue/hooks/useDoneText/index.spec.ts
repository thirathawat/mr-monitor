import { act, renderHook } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

describe('useDoneText()', async () => {
  const { default: useDoneText } = await import('.');

  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it.each(['second', 'first'])(
    'should count the time from the latest text "%s"',
    (latest) => {
      const { result } = renderHook(() => useDoneText());
      act(() => result.current.show('first'));
      act(() => vi.advanceTimersByTime(6_000));
      act(() => result.current.show(latest));

      act(() => vi.advanceTimersByTime(6_000));
      expect(result.current.text).toBe(latest);

      act(() => vi.advanceTimersByTime(4_000));
      expect(result.current.text).toBe('');
    },
  );

  it('should rest while there is nothing to say', () => {
    const renderSpy = vi.fn(useDoneText);
    renderHook(() => renderSpy());

    act(() => vi.advanceTimersByTime(30_000));

    expect(renderSpy).toHaveBeenCalledOnce();
  });
});
