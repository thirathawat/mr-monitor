import type { MarkKind } from 'modules/api/constants';

export type SaveMarkParams = {
  /** The merge request. */
  id: string;
} & (
  | { kind: typeof MarkKind.Snooze; body: { revision: string } }
  | { kind: typeof MarkKind.SelfReview; body: { headSha: string } }
);
