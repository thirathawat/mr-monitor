import { LocalProblemCode, RefusalCode } from 'modules/api/constants';
import type { ProblemCode } from 'modules/api/types';
import * as locales from './locales';

/** The problems that a person can do something about. */
export const PROBLEM_TEXT_MAPPER: Partial<
  Record<ProblemCode, { title: string; help: string }>
> = {
  [RefusalCode.GitLabTokenRejected]: {
    title: locales.TOKEN_REJECTED,
    help: locales.TOKEN_REJECTED_HELP,
  },
  [RefusalCode.GitLabAccessDenied]: {
    title: locales.ACCESS_DENIED,
    help: locales.ACCESS_DENIED_HELP,
  },
  [RefusalCode.GitLabUnavailable]: {
    title: locales.GITLAB_UNAVAILABLE,
    help: locales.GITLAB_UNAVAILABLE_HELP,
  },
  [RefusalCode.GitLabQueryRefused]: {
    title: locales.QUERY_REFUSED,
    help: locales.QUERY_REFUSED_HELP,
  },
  [LocalProblemCode.NoReply]: {
    title: locales.NO_REPLY,
    help: locales.NO_REPLY_HELP,
  },
};
