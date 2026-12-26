import { describe, expect, it } from 'vitest';

describe('formatDuration()', async () => {
  const { default: formatDuration } = await import('.');

  it.each`
    seconds    | text
    ${0}       | ${'under a minute'}
    ${59}      | ${'under a minute'}
    ${60}      | ${'1 minute'}
    ${2700}    | ${'45 minutes'}
    ${3569}    | ${'59 minutes'}
    ${3570}    | ${'1 hour'}
    ${3600}    | ${'1 hour'}
    ${12600}   | ${'3.5 hours'}
    ${43000}   | ${'12 hours'}
    ${86399}   | ${'1 day'}
    ${90000}   | ${'1 day'}
    ${108000}  | ${'1.3 days'}
    ${1080000} | ${'13 days'}
  `('should say "$text" for $seconds seconds', ({ seconds, text }) => {
    expect(formatDuration(seconds)).toBe(text);
  });
});
