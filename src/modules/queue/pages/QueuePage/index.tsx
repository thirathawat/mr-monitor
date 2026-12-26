import ProblemNotice from 'modules/api/components/ProblemNotice';
import useDeliveries from 'modules/api/hooks/useDeliveries';
import useQueue from 'modules/api/hooks/useQueue';
import QueueView from './components/QueueView';
import * as locales from './locales';
import styles from './styles.module.css';

/** The merge requests of the viewer by whom they wait for. */
export default function QueuePage() {
  const { data, error, dataUpdatedAt, isFetching, refetch } = useQueue();
  const deliveries = useDeliveries();
  const handleReload = () => {
    void refetch();
    void deliveries.refetch();
  };

  return (
    <div className={styles.page}>
      <h1>{locales.TITLE}</h1>
      {error && (
        <ProblemNotice
          error={error}
          isRetrying={isFetching}
          onRetry={handleReload}
        />
      )}
      {data && !error && deliveries.error && (
        <p>{locales.BRANCHES_UNCHECKED}</p>
      )}
      {data && (
        <QueueView
          queue={data}
          loadedAt={new Date(dataUpdatedAt)}
          isRefreshing={isFetching}
          onRefresh={handleReload}
        />
      )}
      {!data && !error && <p role="status">{locales.LOADING}</p>}
    </div>
  );
}
