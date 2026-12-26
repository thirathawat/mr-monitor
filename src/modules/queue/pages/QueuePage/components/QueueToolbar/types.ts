export interface QueueToolbarProps {
  search: string;
  project: string;
  /** The paths of the projects to choose from. */
  projects: string[];
  loadedAt: Date;
  isRefreshing: boolean;
  onSearchChange: (search: string) => void;
  onProjectChange: (project: string) => void;
  onRefresh: () => void;
}
