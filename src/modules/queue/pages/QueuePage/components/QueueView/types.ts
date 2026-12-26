import type { Queue } from 'modules/api/types';

export interface QueueViewProps {
  queue: Queue;
  loadedAt: Date;
  isRefreshing: boolean;
  onRefresh: () => void;
}
