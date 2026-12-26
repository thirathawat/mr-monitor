/** The units of an age, the largest first. */
export const AGE_UNITS = [
  { name: 'week', seconds: 7 * 24 * 60 * 60 },
  { name: 'day', seconds: 24 * 60 * 60 },
  { name: 'hour', seconds: 60 * 60 },
  { name: 'minute', seconds: 60 },
] as const;
