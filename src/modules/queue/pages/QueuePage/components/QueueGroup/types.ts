import type { Item } from 'modules/api/types';

export interface QueueGroupProps {
  title: string;
  items: Item[];
  /** Gets what was done to an item, in words. */
  onDone: (text: string) => void;
  /** Takes the place of an empty list. Without it, an empty group is left out. */
  emptyText?: string;
  /** Hides the items until somebody opens the group. */
  isFolded?: boolean;
}
