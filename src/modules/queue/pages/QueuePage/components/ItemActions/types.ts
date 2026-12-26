import type { Item } from 'modules/api/types';

export interface ItemActionsProps {
  item: Item;
  /** Gets what was done, in words. */
  onDone: (text: string) => void;
}
