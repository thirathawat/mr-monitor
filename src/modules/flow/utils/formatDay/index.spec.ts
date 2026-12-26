import { describe, expect, it, vi } from 'vitest';

describe('formatDay()', () => {
  it('should name the same day west of Greenwich', async () => {
    // The module takes the time zone when it loads.
    vi.stubEnv('TZ', 'America/New_York');
    const { default: formatDay } = await import('.');

    expect(formatDay('2026-03-02')).toBe('Mon, Mar 2');
  });
});
