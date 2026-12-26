import Button from 'common/components/Button';
import ApiError from 'modules/api/utils/ApiError';
import * as locales from './locales';
import { PROBLEM_TEXT_MAPPER } from './mappers';
import styles from './styles.module.css';
import type { ProblemNoticeProps } from './types';

/** Says why something could not be loaded and what a person can do. */
export default function ProblemNotice({
  error,
  isRetrying,
  onRetry,
}: ProblemNoticeProps) {
  const text = error instanceof ApiError && PROBLEM_TEXT_MAPPER[error.code];
  const { title, help } = text || {
    title: locales.UNEXPECTED,
    help: locales.UNEXPECTED_HELP,
  };

  return (
    <div className={styles.notice}>
      <div role="alert">
        <p className={styles.title}>{title}</p>
        <p>{help}</p>
      </div>
      <Button onClick={onRetry} disabled={isRetrying}>
        {isRetrying ? locales.TRYING_AGAIN : locales.TRY_AGAIN}
      </Button>
    </div>
  );
}
