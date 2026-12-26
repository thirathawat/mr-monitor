/** What a person can do to a merge request in the queue. */
export const ItemAction = {
  Snooze: 'SNOOZE',
  Wake: 'WAKE',
  MarkSelfReviewed: 'MARK_SELF_REVIEWED',
  UnmarkSelfReviewed: 'UNMARK_SELF_REVIEWED',
  Unfollow: 'UNFOLLOW',
} as const;
