import Button from 'common/components/Button';
import type { Item } from 'modules/api/types';
import useDoneText from 'modules/queue/hooks/useDoneText';
import useQueueFilters from 'modules/queue/hooks/useQueueFilters';
import FollowForm from 'modules/queue/pages/QueuePage/components/FollowForm';
import QueueGroup from 'modules/queue/pages/QueuePage/components/QueueGroup';
import QueueToolbar from 'modules/queue/pages/QueuePage/components/QueueToolbar';
import * as locales from 'modules/queue/pages/QueuePage/locales';
import filterItems from 'modules/queue/utils/filterItems';
import styles from './styles.module.css';
import type { QueueViewProps } from './types';

/** The groups of a queue and the filters over all of them. */
export default function QueueView({
  queue,
  loadedAt,
  isRefreshing,
  onRefresh,
}: QueueViewProps) {
  const { search, project, hasFilter, setSearch, setProject, clear } =
    useQueueFilters();
  const { ref, text, showWithFocus } = useDoneText();
  const everyItem = Object.values(queue).flat();
  // The chosen project stays in the list when its last merge request is gone.
  const projects = [
    ...new Set([
      ...everyItem.map((item) => item.project),
      ...(project ? [project] : []),
    ]),
  ].sort();

  const filter = (items: Item[]) => filterItems({ items, search, project });
  const yours = filter(queue.yours);
  const waiting = filter(queue.waiting);
  const drafts = filter(queue.drafts);
  const finished = filter(queue.finished);
  const snoozed = filter(queue.snoozed);
  const hasMatch = filter(everyItem).length > 0;

  return (
    <>
      <QueueToolbar
        search={search}
        project={project}
        projects={projects}
        loadedAt={loadedAt}
        isRefreshing={isRefreshing}
        onSearchChange={setSearch}
        onProjectChange={setProject}
        onRefresh={onRefresh}
      />
      <p ref={ref} className={styles.status} role="status" tabIndex={-1}>
        {text}
      </p>
      {hasFilter && !hasMatch ? (
        <p>
          {locales.NO_MATCH}{' '}
          <Button onClick={clear}>{locales.CLEAR_FILTERS}</Button>
        </p>
      ) : (
        <>
          <QueueGroup
            title={locales.YOURS}
            items={yours}
            emptyText={hasFilter ? locales.GROUP_NO_MATCH : locales.YOURS_EMPTY}
            onDone={showWithFocus}
          />
          <QueueGroup
            title={locales.WAITING}
            items={waiting}
            emptyText={
              hasFilter ? locales.GROUP_NO_MATCH : locales.WAITING_EMPTY
            }
            onDone={showWithFocus}
          />
          <QueueGroup
            title={locales.DRAFTS}
            items={drafts}
            onDone={showWithFocus}
          />
          <QueueGroup
            title={locales.FINISHED}
            items={finished}
            onDone={showWithFocus}
          />
          <QueueGroup
            title={locales.SNOOZED}
            items={snoozed}
            isFolded
            onDone={showWithFocus}
          />
        </>
      )}
      <FollowForm />
    </>
  );
}
