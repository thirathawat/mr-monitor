import type { RefObject } from 'react';

export interface DoneText {
  /** For the element that shows the text. */
  ref: RefObject<HTMLParagraphElement | null>;
  text: string;
  show: (text: string) => void;
  /** For a button that is often gone afterwards, and the focus with it. */
  showWithFocus: (text: string) => void;
}
