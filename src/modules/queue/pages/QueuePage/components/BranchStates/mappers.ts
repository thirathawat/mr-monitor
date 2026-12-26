import { BranchState } from 'modules/api/constants';
import type { Branch } from 'modules/api/types';
import * as locales from 'modules/queue/pages/QueuePage/locales';

export const BRANCH_TEXT_MAPPER: Record<
  Branch['state'],
  (branch: string) => string
> = {
  [BranchState.Current]: locales.onBranch,
  [BranchState.Outdated]: locales.outdatedOnBranch,
  [BranchState.Missing]: locales.notOnBranch,
  [BranchState.Unknown]: locales.unclearOnBranch,
};
