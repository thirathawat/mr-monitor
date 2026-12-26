import { AGE_UNITS } from './constants';
import { JUST_NOW } from './locales';
import type { FormatAgeParams } from './types';

const formatter = new Intl.RelativeTimeFormat('en', { numeric: 'auto' });

/**
 * Says how long ago something was, in its largest whole unit.
 *
 * @example
 * ```ts
 * formatAge({ since, now }) // '3 days ago'
 * ```
 */
export default function formatAge({ since, now }: FormatAgeParams): string {
  const seconds = Math.max(0, (now.getTime() - since.getTime()) / 1000);
  const unit = AGE_UNITS.find((candidate) => seconds >= candidate.seconds);
  if (!unit) {
    return JUST_NOW;
  }
  return formatter.format(-Math.floor(seconds / unit.seconds), unit.name);
}
