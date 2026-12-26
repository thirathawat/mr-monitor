export const TITLE = 'Queue';
export const YOURS = 'Waiting for you';
export const YOURS_EMPTY = 'Nothing waits for you.';
export const WAITING = 'Waiting for others';
export const WAITING_EMPTY = 'Nothing waits for others.';
export const DRAFTS = 'Drafts';
export const FINISHED = 'Merged or closed';
export const SNOOZED = 'Snoozed';
export const NO_MATCH = 'No merge request matches the filters.';
export const GROUP_NO_MATCH = 'Nothing here matches the filters.';
export const CLEAR_FILTERS = 'Clear filters';
export const LOADING = 'Loading merge requests from GitLab…';
export const SEARCH = 'Search';
export const SEARCH_HINT = 'Title, project!number or author';
export const PROJECT = 'Project';
export const ALL_PROJECTS = 'All projects';
export const REFRESH = 'Refresh';
export const REFRESHING = 'Refreshing…';
export const LOADED = 'Loaded';
export const OPENED = 'Opened';
export const stackedOn = (reference: string) => `Stacked on ${reference}`;
export const onBranch = (branch: string) => `On ${branch}`;
export const outdatedOnBranch = (branch: string) =>
  `Older version on ${branch}`;
export const notOnBranch = (branch: string) => `Not on ${branch}`;
export const unclearOnBranch = (branch: string) =>
  `Unclear whether it is on ${branch}`;
export const BRANCHES_UNCHECKED =
  'The watched branches could not be checked. Refresh to try again.';
export const SELF_REVIEWED = 'Self-reviewed';
export const LINK = 'Link to a merge request';
export const LINK_INVALID =
  'That is not a link to a merge request of this GitLab.';
export const LINK_LEADS_NOWHERE = 'GitLab shows you no merge request there.';
export const FOLLOW = 'Follow';
export const FOLLOWING = 'Following…';
export const FOLLOWED = 'You follow it now.';
export const by = (author: string) => `by ${author}`;
