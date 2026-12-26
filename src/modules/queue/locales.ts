export const RESOLVE_CONFLICTS = 'Resolve conflicts';
export const REBASE = 'Rebase';
export const FIX_PIPELINE = 'Fix the pipeline';
export const ADDRESS_CHANGES = 'Make requested changes';
export const REPLY = 'Reply to comments';
export const REVIEW = 'Review';
export const READ_REPLY = 'Read the reply';
export const MERGE = 'Merge';
export const FIND_BLOCKER = 'Check what blocks it';
export const FINISH_DRAFT = 'Finish the draft';
export const AWAIT_PIPELINE = 'Pipeline is running';
export const AWAIT_APPROVAL = 'Needs approval';
export const AWAIT_REPLY = 'Needs a reply';
export const AWAIT_CHECK = 'GitLab is checking';
export const AWAIT_AUTHOR = 'Up to the author';
export const AWAIT_OTHERS = 'Following';
export const MERGED = 'Merged';
export const CLOSED = 'Closed';

export const SNOOZE = 'Snooze';
export const snoozed = (title: string) =>
  `Snoozed “${title}” until it changes.`;
export const WAKE = 'Wake up';
export const woken = (title: string) => `“${title}” is back in the queue.`;
export const MARK_SELF_REVIEWED = 'Mark as self-reviewed';
export const markedSelfReviewed = (title: string) =>
  `Marked “${title}” as self-reviewed until the next commit.`;
export const UNMARK_SELF_REVIEWED = 'Undo self-review';
export const unmarkedSelfReviewed = (title: string) =>
  `“${title}” is no longer marked as self-reviewed.`;
export const UNFOLLOW = 'Unfollow';
export const unfollowed = (title: string) => `You no longer follow “${title}”.`;
