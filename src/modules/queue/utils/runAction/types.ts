import type { Item } from 'modules/api/types';
import type { ItemAction } from 'modules/queue/types';

export interface RunActionParams {
  item: Item;
  action: ItemAction;
}
