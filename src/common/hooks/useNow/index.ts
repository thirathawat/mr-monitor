import { useEffect, useState } from 'react';
import { TICK_MS } from './constants';

/** The time, close enough for an age in minutes. */
export default function useNow(): Date {
  const [now, setNow] = useState(() => new Date());

  useEffect(() => {
    const updateNow = () => setNow(new Date());
    const timer = setInterval(updateNow, TICK_MS);
    return () => clearInterval(timer);
  }, []);

  return now;
}
