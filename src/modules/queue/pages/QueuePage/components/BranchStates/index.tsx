import useDeliveries from 'modules/api/hooks/useDeliveries';
import { BRANCH_TEXT_MAPPER } from './mappers';
import type { BranchStatesProps } from './types';

/** Says on which watched branches a merge request is, once that is known. */
export default function BranchStates({ mergeRequestId }: BranchStatesProps) {
  const { data } = useDeliveries();

  return data?.[mergeRequestId]?.map(({ name, state }) => (
    <span key={name}>{BRANCH_TEXT_MAPPER[state](name)}</span>
  ));
}
