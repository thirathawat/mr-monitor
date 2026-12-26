import type { ComponentProps } from 'react';

export interface ButtonProps extends ComponentProps<'button'> {
  /** `quiet` for an action that stands beside many others. */
  variant?: 'outline' | 'quiet';
}
