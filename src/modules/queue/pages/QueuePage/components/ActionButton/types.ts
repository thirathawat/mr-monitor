import type { ItemAction } from 'modules/queue/types';

export interface ActionButtonProps {
  action: ItemAction;
  /** Tells apart the buttons that say the same. */
  title: string;
  isDisabled: boolean;
  onAction: (action: ItemAction) => void;
}
