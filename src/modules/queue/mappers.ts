import { MergeRequestState, Step } from 'modules/api/constants';
import type { Item, Step as StepType } from 'modules/api/types';
import { ItemAction } from './constants';
import * as locales from './locales';
import type { ItemAction as ItemActionType } from './types';

export const STEP_LABEL_MAPPER: Record<StepType, string> = {
  [Step.ResolveConflicts]: locales.RESOLVE_CONFLICTS,
  [Step.Rebase]: locales.REBASE,
  [Step.FixPipeline]: locales.FIX_PIPELINE,
  [Step.AddressChanges]: locales.ADDRESS_CHANGES,
  [Step.Reply]: locales.REPLY,
  [Step.Review]: locales.REVIEW,
  [Step.ReadReply]: locales.READ_REPLY,
  [Step.Merge]: locales.MERGE,
  [Step.FindBlocker]: locales.FIND_BLOCKER,
  [Step.FinishDraft]: locales.FINISH_DRAFT,
  [Step.AwaitPipeline]: locales.AWAIT_PIPELINE,
  [Step.AwaitApproval]: locales.AWAIT_APPROVAL,
  [Step.AwaitReply]: locales.AWAIT_REPLY,
  [Step.AwaitCheck]: locales.AWAIT_CHECK,
  [Step.AwaitAuthor]: locales.AWAIT_AUTHOR,
  [Step.AwaitOthers]: locales.AWAIT_OTHERS,
};

/** The kind of work that a step is. The other steps ask for none. */
export const STEP_TONE_MAPPER: Partial<
  Record<StepType, 'fix' | 'respond' | 'merge'>
> = {
  [Step.ResolveConflicts]: 'fix',
  [Step.Rebase]: 'fix',
  [Step.FixPipeline]: 'fix',
  [Step.AddressChanges]: 'fix',
  [Step.FindBlocker]: 'fix',
  [Step.Reply]: 'respond',
  [Step.Review]: 'respond',
  [Step.ReadReply]: 'respond',
  [Step.Merge]: 'merge',
};

/** What is said about a merge request that has no next step. */
export const FINISHED_LABEL_MAPPER: Partial<Record<Item['state'], string>> = {
  [MergeRequestState.Merged]: locales.MERGED,
  [MergeRequestState.Closed]: locales.CLOSED,
};

export const ACTION_TEXT_MAPPER: Record<
  ItemActionType,
  { label: string; done: (title: string) => string }
> = {
  [ItemAction.Snooze]: { label: locales.SNOOZE, done: locales.snoozed },
  [ItemAction.Wake]: { label: locales.WAKE, done: locales.woken },
  [ItemAction.MarkSelfReviewed]: {
    label: locales.MARK_SELF_REVIEWED,
    done: locales.markedSelfReviewed,
  },
  [ItemAction.UnmarkSelfReviewed]: {
    label: locales.UNMARK_SELF_REVIEWED,
    done: locales.unmarkedSelfReviewed,
  },
  [ItemAction.Unfollow]: { label: locales.UNFOLLOW, done: locales.unfollowed },
};
