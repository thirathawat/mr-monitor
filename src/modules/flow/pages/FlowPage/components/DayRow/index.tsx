import formatDay from 'modules/flow/utils/formatDay';
import type { DayRowProps } from './types';

/** One day in numbers. */
export default function DayRow({ day }: DayRowProps) {
  return (
    <tr>
      <td>{formatDay(day.date)}</td>
      <td>{day.count}</td>
    </tr>
  );
}
