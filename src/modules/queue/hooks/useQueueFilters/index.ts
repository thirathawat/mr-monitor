import { useSearchParams } from 'react-router';
import { QueueQueryKey } from 'modules/queue/keys';
import type { QueueFilters } from './types';

// Without `flushSync` the search field shows its old text for a moment, which
// moves the caret to the end and can lose letters.
const NAVIGATION = { replace: true, flushSync: true } as const;

/** The filters of the queue, which its address remembers. */
export default function useQueueFilters(): QueueFilters {
  const [params, setParams] = useSearchParams();
  const search = params.get(QueueQueryKey.Search) ?? '';
  const project = params.get(QueueQueryKey.Project) ?? '';

  const setFilter = (key: string) => (value: string) =>
    setParams((current) => {
      const next = new URLSearchParams(current);
      if (value) {
        next.set(key, value);
      } else {
        next.delete(key);
      }
      return next;
    }, NAVIGATION);

  return {
    search,
    project,
    hasFilter: search.trim() !== '' || project !== '',
    setSearch: setFilter(QueueQueryKey.Search),
    setProject: setFilter(QueueQueryKey.Project),
    clear: () => setParams({}, NAVIGATION),
  };
}
