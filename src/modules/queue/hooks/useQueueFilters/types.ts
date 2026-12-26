export interface QueueFilters {
  search: string;
  project: string;
  hasFilter: boolean;
  setSearch: (search: string) => void;
  setProject: (project: string) => void;
  clear: () => void;
}
