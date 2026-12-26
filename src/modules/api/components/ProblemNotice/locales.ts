export const TRY_AGAIN = 'Try again';
export const TRYING_AGAIN = 'Trying again…';

const NEW_TOKEN =
  'Create a token with the read_api scope, put it in GITLAB_TOKEN and start MR Monitor again.';

export const TOKEN_REJECTED = 'GitLab rejected the token';
export const TOKEN_REJECTED_HELP = `It is wrong, expired or revoked. ${NEW_TOKEN}`;
export const ACCESS_DENIED = 'The token may not read merge requests';
export const ACCESS_DENIED_HELP = NEW_TOKEN;
export const GITLAB_UNAVAILABLE = 'GitLab did not answer';
export const GITLAB_UNAVAILABLE_HELP =
  'Check that this computer can reach it, for example through a VPN, and that GITLAB_URL is right.';
export const QUERY_REFUSED = 'This GitLab does not support a question';
export const QUERY_REFUSED_HELP =
  'It may be too old for MR Monitor. The output of MR Monitor says what it refused.';
export const NO_REPLY = 'MR Monitor did not reply';
export const NO_REPLY_HELP = 'Check that it is still running.';
export const UNEXPECTED = 'Something went wrong';
export const UNEXPECTED_HELP = 'The output of MR Monitor may say what.';
