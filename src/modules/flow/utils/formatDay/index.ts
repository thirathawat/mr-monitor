// A date without a time is midnight in UTC, which is another day further west.
const formatter = new Intl.DateTimeFormat('en', {
  weekday: 'short',
  day: 'numeric',
  month: 'short',
  timeZone: 'UTC',
});

/**
 * Names a day for a person.
 *
 * @param date - Such as `2026-03-02`
 *
 * @example
 * ```ts
 * formatDay('2026-03-02') // 'Mon, Mar 2'
 * ```
 */
export default function formatDay(date: string): string {
  return formatter.format(new Date(date));
}
