import styles from './styles.module.css';
import type { SummaryTileProps } from './types';

/** One number of a period. */
export default function SummaryTile({
  label,
  value,
  before,
}: SummaryTileProps) {
  return (
    <div className={styles.tile}>
      <dt className={styles.label}>{label}</dt>
      <dd className={styles.value}>{value}</dd>
      <dd className={styles.before}>{before}</dd>
    </div>
  );
}
