import useNow from 'common/hooks/useNow';
import formatAge from 'common/utils/formatAge';
import type { AgeProps } from './types';

/** How long ago something was, with the exact time on hover. */
export default function Age({ since }: AgeProps) {
  const now = useNow();

  return (
    <time dateTime={since.toISOString()} title={since.toLocaleString()}>
      {formatAge({ since, now })}
    </time>
  );
}
