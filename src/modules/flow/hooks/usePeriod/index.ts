import { useSearchParams } from 'react-router';
import { PERIODS } from 'modules/api/constants';
import { DEFAULT_PERIOD } from 'modules/flow/constants';
import { FlowQueryKey } from 'modules/flow/keys';
import type { UsePeriodResult } from './types';

/** The period that the address of the page remembers. */
export default function usePeriod(): UsePeriodResult {
  const [searchParams, setSearchParams] = useSearchParams();
  const asked = Number(searchParams.get(FlowQueryKey.Days));

  return {
    days: PERIODS.find((period) => period === asked) ?? DEFAULT_PERIOD,
    setDays: (days) =>
      setSearchParams({ [FlowQueryKey.Days]: String(days) }, { replace: true }),
  };
}
