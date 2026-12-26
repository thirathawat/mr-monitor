import styles from './styles.module.css';
import type { DayColumnProps } from './types';

/** One day of the chart. The pointer finds it above a low bar too. */
export default function DayColumn({ day, highest, onPoint }: DayColumnProps) {
  const handlePoint = () => onPoint(day.date);

  return (
    <li className={styles.column} onPointerEnter={handlePoint}>
      <div
        className={styles.bar}
        style={{ height: `${(day.count / highest) * 100}%` }}
      />
    </li>
  );
}
