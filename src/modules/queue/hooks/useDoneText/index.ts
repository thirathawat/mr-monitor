import { useEffect, useRef, useState } from 'react';
import canTakeFocus from 'common/utils/canTakeFocus';
import { SHOWN_MS } from './constants';
import type { DoneText } from './types';

/** What was done last, in words that go away after a while. */
export default function useDoneText(): DoneText {
  const ref = useRef<HTMLParagraphElement>(null);
  // An object is new each time, so that the same text again starts a new wait.
  const [done, setDone] = useState({ text: '' });

  useEffect(() => {
    if (!done.text) {
      return undefined;
    }
    const timer = setTimeout(() => setDone({ text: '' }), SHOWN_MS);
    return () => clearTimeout(timer);
  }, [done]);

  return {
    ref,
    text: done.text,
    show: (text) => setDone({ text }),
    showWithFocus: (text) => {
      setDone({ text });
      if (canTakeFocus()) {
        ref.current?.focus({ preventScroll: true });
      }
    },
  };
}
