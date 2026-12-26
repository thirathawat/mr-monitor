import * as v from 'valibot';

/** Why the server refused a request. The first ones are in its own order. */
export const RefusalCode = {
  CrossSite: 'CROSS_SITE',
  ForeignHost: 'FOREIGN_HOST',
  NotFound: 'NOT_FOUND',
  RequestInvalid: 'REQUEST_INVALID',
  LinkInvalid: 'LINK_INVALID',
  MergeRequestNotFound: 'MERGE_REQUEST_NOT_FOUND',
  GitLabTokenRejected: 'GITLAB_TOKEN_REJECTED',
  GitLabAccessDenied: 'GITLAB_ACCESS_DENIED',
  GitLabUnavailable: 'GITLAB_UNAVAILABLE',
  GitLabQueryRefused: 'GITLAB_QUERY_REFUSED',
  Unexpected: 'UNEXPECTED',
} as const;

/** What went wrong without a refusal. */
export const LocalProblemCode = {
  NoReply: 'NO_REPLY',
  ReplyUnreadable: 'REPLY_UNREADABLE',
} as const;

export const Role = {
  Author: 'AUTHOR',
  Reviewer: 'REVIEWER',
  Follower: 'FOLLOWER',
} as const;

export const MergeRequestState = {
  Open: 'OPEN',
  Merged: 'MERGED',
  Closed: 'CLOSED',
} as const;

/** What a person can note about a merge request, as the paths name it. */
export const MarkKind = {
  Snooze: 'snoozes',
  SelfReview: 'self-reviews',
  Follow: 'follows',
} as const;

/** What has to happen next to a merge request. */
export const Step = {
  ResolveConflicts: 'RESOLVE_CONFLICTS',
  Rebase: 'REBASE',
  FixPipeline: 'FIX_PIPELINE',
  AddressChanges: 'ADDRESS_CHANGES',
  Reply: 'REPLY',
  Review: 'REVIEW',
  ReadReply: 'READ_REPLY',
  Merge: 'MERGE',
  FindBlocker: 'FIND_BLOCKER',
  FinishDraft: 'FINISH_DRAFT',
  AwaitPipeline: 'AWAIT_PIPELINE',
  AwaitApproval: 'AWAIT_APPROVAL',
  AwaitReply: 'AWAIT_REPLY',
  AwaitCheck: 'AWAIT_CHECK',
  AwaitAuthor: 'AWAIT_AUTHOR',
  AwaitOthers: 'AWAIT_OTHERS',
} as const;

/** How much of a merge request is on a watched branch. */
export const BranchState = {
  Current: 'CURRENT',
  Outdated: 'OUTDATED',
  Missing: 'MISSING',
  Unknown: 'UNKNOWN',
} as const;

export const REFUSAL_SCHEMA = v.object({
  error: v.object({ code: v.enum(RefusalCode) }),
});

/** The reply to a change. */
export const NO_CONTENT_SCHEMA = v.undefined();

const DATE_SCHEMA = v.pipe(
  v.string(),
  v.isoTimestamp(),
  v.transform((text) => new Date(text)),
);

// The address becomes a link, so it must not run a script.
const LINK_SCHEMA = v.pipe(v.string(), v.regex(/^https?:\/\//));

export const ITEM_SCHEMA = v.object({
  id: v.string(),
  project: v.string(),
  reference: v.string(),
  title: v.string(),
  url: LINK_SCHEMA,
  author: v.string(),
  role: v.enum(Role),
  step: v.enum(Step),
  createdAt: DATE_SCHEMA,
  /** The merge request below in the same project, such as `!41`. */
  stackedOn: v.nullable(v.string()),
  state: v.enum(MergeRequestState),
  /** Another one after every change that ends a snooze. */
  revision: v.string(),
  headSha: v.string(),
  isSnoozed: v.boolean(),
  /** The viewer read their own latest commit through. */
  isSelfReviewed: v.boolean(),
  isFollowed: v.boolean(),
});

export const QUEUE_SCHEMA = v.object({
  yours: v.array(ITEM_SCHEMA),
  waiting: v.array(ITEM_SCHEMA),
  drafts: v.array(ITEM_SCHEMA),
  snoozed: v.array(ITEM_SCHEMA),
  finished: v.array(ITEM_SCHEMA),
});

export const BRANCH_SCHEMA = v.object({
  name: v.string(),
  state: v.enum(BranchState),
});

export const DELIVERIES_SCHEMA = v.object({
  mergeRequests: v.array(
    v.object({ id: v.string(), branches: v.array(BRANCH_SCHEMA) }),
  ),
});

const SECONDS_SCHEMA = v.nullable(v.number());

const SUMMARY_SCHEMA = v.object({
  count: v.number(),
  /** Without merges, there is no usual time. */
  medianSeconds: SECONDS_SCHEMA,
  /** Three quarters of the merges took no longer. */
  p75Seconds: SECONDS_SCHEMA,
});

const FLOW_MERGE_REQUEST_SCHEMA = v.object({
  id: v.string(),
  reference: v.string(),
  title: v.string(),
  url: LINK_SCHEMA,
  createdAt: DATE_SCHEMA,
  timeToMergeSeconds: SECONDS_SCHEMA,
});

export const FLOW_SCHEMA = v.object({
  current: SUMMARY_SCHEMA,
  /** The same number of days before. */
  previous: SUMMARY_SCHEMA,
  days: v.array(
    v.object({ date: v.pipe(v.string(), v.isoDate()), count: v.number() }),
  ),
  slowest: v.array(FLOW_MERGE_REQUEST_SCHEMA),
  /** Open for longer than most merges took. */
  aging: v.array(FLOW_MERGE_REQUEST_SCHEMA),
});

/** The numbers of days that a report about the flow can be about. */
export const PERIODS = [7, 30, 90] as const;
