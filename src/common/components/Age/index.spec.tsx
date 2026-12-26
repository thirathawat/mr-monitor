import { act, render, screen } from '@testing-library/react';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

describe('<Age />', async () => {
  const { default: Age } = await import('.');

  beforeEach(() => {
    vi.useFakeTimers({ now: new Date('2026-03-01T09:01:00Z') });
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  describe('normal behavior', () => {
    describe('display', () => {
      it('should keep up with the time', () => {
        render(<Age since={new Date('2026-03-01T09:00:00Z')} />);
        expect(screen.getByRole('time').textContent).toBe('1 minute ago');

        act(() => {
          vi.advanceTimersByTime(60_000);
        });

        expect(screen.getByRole('time').textContent).toBe('2 minutes ago');
      });
    });
  });
});
