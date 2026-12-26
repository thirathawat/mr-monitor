import formatDuration from 'modules/flow/utils/formatDuration';
import DailyChart from 'modules/flow/pages/FlowPage/components/DailyChart';
import MergeRequestList from 'modules/flow/pages/FlowPage/components/MergeRequestList';
import SummaryTiles from 'modules/flow/pages/FlowPage/components/SummaryTiles';
import * as locales from 'modules/flow/pages/FlowPage/locales';
import styles from './styles.module.css';
import type { FlowReportProps } from './types';

/** The numbers of a period and the merge requests behind them. */
export default function FlowReport({ flow, isOutdated }: FlowReportProps) {
  const { current, previous, days, slowest, aging } = flow;

  return (
    <div className={styles.report} aria-busy={isOutdated}>
      <SummaryTiles current={current} previous={previous} days={days.length} />
      {current.p75Seconds === null ? (
        <p>{locales.mergedNothing(days.length)}</p>
      ) : (
        <>
          <DailyChart days={days} />
          <MergeRequestList title={locales.SLOWEST} mergeRequests={slowest} />
          <MergeRequestList
            title={locales.AGING}
            explanation={
              aging.length > 0
                ? locales.agingExplanation(formatDuration(current.p75Seconds))
                : locales.AGING_EMPTY
            }
            mergeRequests={aging}
          />
        </>
      )}
    </div>
  );
}
