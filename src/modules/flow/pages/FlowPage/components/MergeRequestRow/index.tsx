import Age from 'common/components/Age';
import * as locales from 'modules/flow/pages/FlowPage/locales';
import formatDuration from 'modules/flow/utils/formatDuration';
import styles from './styles.module.css';
import type { MergeRequestRowProps } from './types';

/** A merge request with the time it took, or since when it is open. */
export default function MergeRequestRow({
  mergeRequest,
}: MergeRequestRowProps) {
  return (
    <li className={styles.item}>
      <p>
        {mergeRequest.timeToMergeSeconds === null ? (
          <>
            {locales.OPENED} <Age since={mergeRequest.createdAt} />
          </>
        ) : (
          locales.tookTime(formatDuration(mergeRequest.timeToMergeSeconds))
        )}
      </p>
      <div>
        <a
          className={styles.title}
          href={mergeRequest.url}
          target="_blank"
          rel="noreferrer"
        >
          {mergeRequest.title}
        </a>
        <p className={styles.reference}>{mergeRequest.reference}</p>
      </div>
    </li>
  );
}
