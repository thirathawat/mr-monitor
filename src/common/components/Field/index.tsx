import styles from './styles.module.css';
import type { FieldProps } from './types';

/** A form control with its label above it. */
export default function Field({ label, children }: FieldProps) {
  return (
    <label className={styles.field}>
      {label}
      {children}
    </label>
  );
}
