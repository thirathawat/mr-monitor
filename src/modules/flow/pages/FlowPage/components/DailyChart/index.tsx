import { useId, useState } from 'react';
import DayColumn from 'modules/flow/pages/FlowPage/components/DayColumn';
import DayTable from 'modules/flow/pages/FlowPage/components/DayTable';
import * as locales from 'modules/flow/pages/FlowPage/locales';
import formatDay from 'modules/flow/utils/formatDay';
import styles from './styles.module.css';
import type { DailyChartProps } from './types';

/** How many merges each day had. */
export default function DailyChart({ days }: DailyChartProps) {
  const titleId = useId();
  const [pointedDate, setPointedDate] = useState('');
  const pointed = days.find(({ date }) => date === pointedDate);
  const busiest = days.reduce((a, b) => (b.count > a.count ? b : a));
  const [first, last] = [days.at(0), days.at(-1)];
  const handleLeave = () => setPointedDate('');

  return (
    <section className={styles.panel} aria-labelledby={titleId}>
      <h2 id={titleId}>{locales.MERGES_PER_DAY}</h2>
      <p className={styles.reading}>
        {pointed
          ? locales.mergedOn(formatDay(pointed.date), pointed.count)
          : locales.mostInADay(busiest.count, formatDay(busiest.date))}
      </p>
      <div className={styles.chart} aria-hidden="true">
        <div className={styles.scale}>
          <span>{busiest.count}</span>
          <span>0</span>
        </div>
        <ol className={styles.plot} onPointerLeave={handleLeave}>
          {days.map((day) => (
            <DayColumn
              key={day.date}
              day={day}
              highest={busiest.count}
              onPoint={setPointedDate}
            />
          ))}
        </ol>
        <div className={styles.ends}>
          <span>{first && formatDay(first.date)}</span>
          <span>{last && formatDay(last.date)}</span>
        </div>
      </div>
      <DayTable days={days} />
    </section>
  );
}
