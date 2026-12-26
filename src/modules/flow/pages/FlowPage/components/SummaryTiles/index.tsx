import SummaryTile from 'modules/flow/pages/FlowPage/components/SummaryTile';
import * as locales from 'modules/flow/pages/FlowPage/locales';
import formatDuration from 'modules/flow/utils/formatDuration';
import styles from './styles.module.css';
import type { SummaryTilesProps } from './types';

const formatTime = (seconds: number | null) =>
  seconds === null ? locales.NO_TIME : formatDuration(seconds);

/** The three numbers of a period, each with the one before. */
export default function SummaryTiles({
  current,
  previous,
  days,
}: SummaryTilesProps) {
  const tiles = [
    {
      label: locales.MERGED,
      value: String(current.count),
      before: String(previous.count),
    },
    {
      label: locales.MEDIAN,
      value: formatTime(current.medianSeconds),
      before: formatTime(previous.medianSeconds),
    },
    {
      label: locales.P75,
      value: formatTime(current.p75Seconds),
      before: formatTime(previous.p75Seconds),
    },
  ];

  return (
    <section aria-label={locales.SUMMARY}>
      <dl className={styles.tiles}>
        {tiles.map(({ label, value, before }) => (
          <SummaryTile
            key={label}
            label={label}
            value={value}
            before={locales.before(days, before)}
          />
        ))}
      </dl>
    </section>
  );
}
