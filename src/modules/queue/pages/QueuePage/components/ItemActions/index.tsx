import ProblemNotice from 'modules/api/components/ProblemNotice';
import useQueueMutation from 'modules/api/hooks/useQueueMutation';
import { ACTION_TEXT_MAPPER } from 'modules/queue/mappers';
import ActionButton from 'modules/queue/pages/QueuePage/components/ActionButton';
import type { ItemAction } from 'modules/queue/types';
import listActions from 'modules/queue/utils/listActions';
import runAction from 'modules/queue/utils/runAction';
import styles from './styles.module.css';
import type { ItemActionsProps } from './types';

/** What a person can do to a merge request without leaving the queue. */
export default function ItemActions({ item, onDone }: ItemActionsProps) {
  const { isPending, problem, start, retry } = useQueueMutation({
    mutationFn: runAction,
    onDone: ({ action }) => onDone(ACTION_TEXT_MAPPER[action].done(item.title)),
  });
  const handleAction = (action: ItemAction) => start({ item, action });

  return (
    <>
      <div className={styles.actions}>
        {listActions(item).map((action) => (
          <ActionButton
            key={action}
            action={action}
            title={item.title}
            isDisabled={isPending}
            onAction={handleAction}
          />
        ))}
      </div>
      {problem && (
        <div className={styles.problem}>
          <ProblemNotice
            error={problem}
            isRetrying={isPending}
            onRetry={retry}
          />
        </div>
      )}
    </>
  );
}
