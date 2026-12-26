import type { Item } from 'modules/api/types';

export interface FilterItemsParams {
  items: Item[];
  /** Words that all have to be found. */
  search: string;
  /** The path of the only project to keep, or nothing for all. */
  project: string;
}
