import Button from 'common/components/Button';
import { ACTION_TEXT_MAPPER } from 'modules/queue/mappers';
import type { ActionButtonProps } from './types';

/** Starts one action on the merge request with this title. */
export default function ActionButton({
  action,
  title,
  isDisabled,
  onAction,
}: ActionButtonProps) {
  const { label } = ACTION_TEXT_MAPPER[action];
  const handleClick = () => onAction(action);

  return (
    <Button
      variant="quiet"
      aria-label={`${label} ${title}`}
      disabled={isDisabled}
      onClick={handleClick}
    >
      {label}
    </Button>
  );
}
