const MINUTE = 60;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

/**
 * The units of a duration, the largest first. Each begins where the next smaller one
 * would round up to it, so that nothing takes "60 minutes".
 */
export const DURATION_UNITS = [
  { name: 'day', seconds: DAY, from: DAY - HOUR / 2 },
  { name: 'hour', seconds: HOUR, from: HOUR - MINUTE / 2 },
  { name: 'minute', seconds: MINUTE, from: MINUTE },
] as const;

/** From here on, a digit after the point tells nothing more. */
export const WHOLE_FROM = 10;
