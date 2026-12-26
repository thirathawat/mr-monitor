import { DURATION_UNITS, WHOLE_FROM } from './constants';
import { UNDER_A_MINUTE } from './locales';

/**
 * Says how long something took, in its largest unit.
 *
 * @example
 * ```ts
 * formatDuration(12600) // '3.5 hours'
 * ```
 */
export default function formatDuration(seconds: number): string {
  const unit = DURATION_UNITS.find(({ from }) => seconds >= from);
  if (!unit) {
    return UNDER_A_MINUTE;
  }
  const amount = seconds / unit.seconds;
  return new Intl.NumberFormat('en', {
    style: 'unit',
    unit: unit.name,
    unitDisplay: 'long',
    maximumFractionDigits: amount < WHOLE_FROM ? 1 : 0,
  }).format(amount);
}
