import { RefusalCode } from 'modules/api/constants';
import type { ProblemCode } from 'modules/api/types';
import * as locales from 'modules/queue/pages/QueuePage/locales';

/** The problems that another link solves. */
export const LINK_PROBLEM_MAPPER: Partial<Record<ProblemCode, string>> = {
  [RefusalCode.LinkInvalid]: locales.LINK_INVALID,
  [RefusalCode.RequestInvalid]: locales.LINK_INVALID,
  [RefusalCode.MergeRequestNotFound]: locales.LINK_LEADS_NOWHERE,
};
