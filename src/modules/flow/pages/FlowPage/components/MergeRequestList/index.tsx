import { useId } from 'react';
import MergeRequestRow from 'modules/flow/pages/FlowPage/components/MergeRequestRow';
import styles from './styles.module.css';
import type { MergeRequestListProps } from './types';

/** Merge requests that stand out by their time. */
export default function MergeRequestList({
  title,
  explanation,
  mergeRequests,
}: MergeRequestListProps) {
  const titleId = useId();

  return (
    <section className={styles.section} aria-labelledby={titleId}>
      <h2 id={titleId}>{title}</h2>
      {explanation && <p className={styles.explanation}>{explanation}</p>}
      {mergeRequests.length > 0 && (
        <ul className={styles.list}>
          {mergeRequests.map((mergeRequest) => (
            <MergeRequestRow
              key={mergeRequest.id}
              mergeRequest={mergeRequest}
            />
          ))}
        </ul>
      )}
    </section>
  );
}
