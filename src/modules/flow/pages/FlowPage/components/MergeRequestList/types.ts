import type { FlowMergeRequest } from 'modules/api/types';

export interface MergeRequestListProps {
  title: string;
  /** What puts a merge request on the list. */
  explanation?: string;
  mergeRequests: FlowMergeRequest[];
}
