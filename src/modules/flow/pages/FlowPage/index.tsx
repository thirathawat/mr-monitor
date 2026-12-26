import type { ChangeEvent } from 'react';
import Field from 'common/components/Field';
import { PERIODS } from 'modules/api/constants';
import ProblemNotice from 'modules/api/components/ProblemNotice';
import useFlow from 'modules/api/hooks/useFlow';
import usePeriod from 'modules/flow/hooks/usePeriod';
import FlowReport from './components/FlowReport';
import * as locales from './locales';
import styles from './styles.module.css';

/** How fast the merge requests of the viewer get merged. */
export default function FlowPage() {
  const { days, setDays } = usePeriod();
  const { data, error, isFetching, isPlaceholderData, refetch } = useFlow(days);
  const isLoading = isPlaceholderData || (!data && !error);
  const handlePeriodChange = (event: ChangeEvent<HTMLSelectElement>) =>
    setDays(Number(event.target.value));
  const handleRetry = () => void refetch();

  return (
    <div className={styles.page}>
      <div className={styles.head}>
        <div>
          <h1>{locales.TITLE}</h1>
          <p className={styles.explanation}>{locales.EXPLANATION}</p>
        </div>
        <div className={styles.period}>
          <Field label={locales.PERIOD}>
            <select value={days} onChange={handlePeriodChange}>
              {PERIODS.map((period) => (
                <option key={period} value={period}>
                  {locales.lastDays(period)}
                </option>
              ))}
            </select>
          </Field>
        </div>
      </div>
      {error && (
        <ProblemNotice
          error={error}
          isRetrying={isFetching}
          onRetry={handleRetry}
        />
      )}
      <p className={styles.status} role="status">
        {isLoading && locales.LOADING}
      </p>
      {data && <FlowReport flow={data} isOutdated={isPlaceholderData} />}
    </div>
  );
}
