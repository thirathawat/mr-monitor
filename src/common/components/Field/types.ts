import type { ReactElement } from 'react';

export interface FieldProps {
  label: string;
  /** The one `input` or `select` that the label names. */
  children: ReactElement;
}
