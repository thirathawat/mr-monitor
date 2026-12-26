import { MergeRequestState, Role } from 'modules/api/constants';
import type { Item } from 'modules/api/types';
import { ItemAction } from 'modules/queue/constants';
import type { ItemAction as ItemActionType } from 'modules/queue/types';

/**
 * Lists what a person can do to a merge request here.
 *
 * @example
 * ```ts
 * listActions(item) // ['SNOOZE']
 * ```
 */
export default function listActions(item: Item): ItemActionType[] {
  const actions: ItemActionType[] = [];
  const isOpen = item.state === MergeRequestState.Open;
  if (isOpen && item.role === Role.Author && item.headSha) {
    actions.push(
      item.isSelfReviewed
        ? ItemAction.UnmarkSelfReviewed
        : ItemAction.MarkSelfReviewed,
    );
  }
  if (isOpen) {
    actions.push(item.isSnoozed ? ItemAction.Wake : ItemAction.Snooze);
  }
  if (item.isFollowed) {
    actions.push(ItemAction.Unfollow);
  }
  return actions;
}
