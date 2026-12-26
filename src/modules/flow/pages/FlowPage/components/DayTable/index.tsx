import DayRow from 'modules/flow/pages/FlowPage/components/DayRow';
import * as locales from 'modules/flow/pages/FlowPage/locales';
import styles from './styles.module.css';
import type { DayTableProps } from './types';

/** The numbers of the chart for those who cannot point at it. */
export default function DayTable({ days }: DayTableProps) {
  return (
    <details>
      <summary className={styles.summary}>{locales.SHOW_NUMBERS}</summary>
      <table className={styles.table}>
        <thead>
          <tr>
            <th scope="col">{locales.DAY}</th>
            <th scope="col">{locales.MERGED}</th>
          </tr>
        </thead>
        <tbody>
          {days.map((day) => (
            <DayRow key={day.date} day={day} />
          ))}
        </tbody>
      </table>
    </details>
  );
}
