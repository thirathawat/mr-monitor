import * as locales from './locales';
import { SitePath } from './paths';

/** The places of the main navigation, in order. */
export const NAVIGATION_ITEMS = [
  { label: locales.QUEUE, path: SitePath.Queue },
  { label: locales.FLOW, path: SitePath.Flow },
] as const;

/** Where the link that skips the navigation leads. */
export const CONTENT_ID = 'content';
