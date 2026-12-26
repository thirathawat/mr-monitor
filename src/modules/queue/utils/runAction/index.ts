import { MarkKind } from 'modules/api/constants';
import deleteMark from 'modules/api/services/deleteMark';
import saveMark from 'modules/api/services/saveMark';
import { ItemAction } from 'modules/queue/constants';
import type { RunActionParams } from './types';

/**
 * Does what a person chose for a merge request.
 *
 * @example
 * ```ts
 * await runAction({ item, action: 'SNOOZE' })
 * ```
 */
export default function runAction({
  item,
  action,
}: RunActionParams): Promise<void> {
  const { id, revision, headSha } = item;
  switch (action) {
    case ItemAction.Snooze:
      return saveMark({ kind: MarkKind.Snooze, id, body: { revision } });
    case ItemAction.Wake:
      return deleteMark({ kind: MarkKind.Snooze, id });
    case ItemAction.MarkSelfReviewed:
      return saveMark({ kind: MarkKind.SelfReview, id, body: { headSha } });
    case ItemAction.UnmarkSelfReviewed:
      return deleteMark({ kind: MarkKind.SelfReview, id });
    case ItemAction.Unfollow:
      return deleteMark({ kind: MarkKind.Follow, id });
  }
}
