export const TITLE = 'Flow';
export const EXPLANATION =
  'How fast your merge requests get merged. The time runs from opening one, also while it is a draft.';
export const PERIOD = 'Period';
export const LOADING = 'Loading your merges from GitLab…';
export const SUMMARY = 'Summary';
export const MERGED = 'Merged';
export const MEDIAN = 'Median time to merge';
export const P75 = 'Three quarters merged within';
export const MERGES_PER_DAY = 'Merges per day';
export const DAY = 'Day';
export const SHOW_NUMBERS = 'Show the numbers';
export const SLOWEST = 'Slowest merges';
export const AGING = 'Open longer than usual';
export const AGING_EMPTY = 'None of your open merge requests is that old.';
export const OPENED = 'Opened';
export const NO_TIME = '–';
export const lastDays = (days: number) => `Last ${days} days`;
export const before = (days: number, value: string) =>
  `The ${days} days before: ${value}`;
export const mergedNothing = (days: number) =>
  `You merged nothing in the last ${days} days.`;
export const mostInADay = (count: number, day: string) =>
  `Most in a day: ${count} on ${day}`;
export const mergedOn = (day: string, count: number) =>
  `${day}: ${count} merged`;
export const tookTime = (time: string) => `Took ${time}`;
export const agingExplanation = (time: string) =>
  `Drafts aside, these are open for longer than ${time}, in which three quarters of your merges were done.`;
