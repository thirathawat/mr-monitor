import {
  type ChangeEvent,
  type SubmitEvent,
  useId,
  useRef,
  useState,
} from 'react';
import Button from 'common/components/Button';
import Field from 'common/components/Field';
import canTakeFocus from 'common/utils/canTakeFocus';
import ProblemNotice from 'modules/api/components/ProblemNotice';
import useQueueMutation from 'modules/api/hooks/useQueueMutation';
import followLink from 'modules/api/services/followLink';
import ApiError from 'modules/api/utils/ApiError';
import useDoneText from 'modules/queue/hooks/useDoneText';
import * as locales from 'modules/queue/pages/QueuePage/locales';
import { LINK_PROBLEM_MAPPER } from './mappers';
import styles from './styles.module.css';

/** Adds a merge request in which the viewer has no part. */
export default function FollowForm() {
  const [link, setLink] = useState('');
  const field = useRef<HTMLInputElement>(null);
  const problemId = useId();
  const { text, show } = useDoneText();
  const { isPending, problem, start, retry } = useQueueMutation({
    mutationFn: followLink,
    onDone: ({ link: followed }) => {
      setLink((current) => (current === followed ? '' : current));
      show(locales.FOLLOWED);
      if (canTakeFocus()) {
        field.current?.focus();
      }
    },
  });
  const linkProblem =
    problem instanceof ApiError ? LINK_PROBLEM_MAPPER[problem.code] : undefined;

  const handleLinkChange = (event: ChangeEvent<HTMLInputElement>) =>
    setLink(event.target.value);
  const handleSubmit = (event: SubmitEvent) => {
    event.preventDefault();
    show('');
    start({ link });
  };

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      <p className={styles.done} role="status">
        {text}
      </p>
      <Field label={locales.LINK}>
        <input
          ref={field}
          value={link}
          required
          autoComplete="off"
          inputMode="url"
          aria-invalid={Boolean(linkProblem)}
          aria-describedby={linkProblem && problemId}
          onChange={handleLinkChange}
        />
      </Field>
      <Button type="submit" disabled={isPending}>
        {isPending ? locales.FOLLOWING : locales.FOLLOW}
      </Button>
      {linkProblem && (
        <p className={styles.problem} id={problemId} role="alert">
          {linkProblem}
        </p>
      )}
      {problem && !linkProblem && (
        <div className={styles.notice}>
          <ProblemNotice
            error={problem}
            isRetrying={isPending}
            onRetry={retry}
          />
        </div>
      )}
    </form>
  );
}
