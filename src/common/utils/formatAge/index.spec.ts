import { describe, expect, it } from 'vitest';

describe('formatAge()', async () => {
  const { default: formatAge } = await import('.');

  const since = new Date('2026-03-01T09:00:00Z');

  it.each`
    now                       | age
    ${'2026-03-01T08:59:00Z'} | ${'just now'}
    ${'2026-03-01T09:00:59Z'} | ${'just now'}
    ${'2026-03-01T09:01:00Z'} | ${'1 minute ago'}
    ${'2026-03-01T10:59:59Z'} | ${'1 hour ago'}
    ${'2026-03-02T09:00:00Z'} | ${'yesterday'}
    ${'2026-03-07T09:00:00Z'} | ${'6 days ago'}
    ${'2026-03-16T09:00:00Z'} | ${'2 weeks ago'}
  `('should say "$age" at $now', ({ now, age }) => {
    expect(formatAge({ since, now: new Date(now) })).toBe(age);
  });
});
