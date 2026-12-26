import Age from 'common/components/Age';
import { Role } from 'modules/api/constants';
import {
  FINISHED_LABEL_MAPPER,
  STEP_LABEL_MAPPER,
  STEP_TONE_MAPPER,
} from 'modules/queue/mappers';
import BranchStates from 'modules/queue/pages/QueuePage/components/BranchStates';
import ItemActions from 'modules/queue/pages/QueuePage/components/ItemActions';
import * as locales from 'modules/queue/pages/QueuePage/locales';
import styles from './styles.module.css';
import type { QueueItemProps } from './types';

/** One merge request, led by what has to happen next. */
export default function QueueItem({ item, onDone }: QueueItemProps) {
  const finishedLabel = FINISHED_LABEL_MAPPER[item.state];

  return (
    <li
      className={styles.item}
      data-tone={finishedLabel ? undefined : STEP_TONE_MAPPER[item.step]}
    >
      <p className={styles.step}>
        {finishedLabel ?? STEP_LABEL_MAPPER[item.step]}
      </p>
      <div>
        <a
          className={styles.title}
          href={item.url}
          target="_blank"
          rel="noreferrer"
        >
          {item.title}
        </a>
        <p className={styles.details}>
          <span className={styles.reference}>{item.reference}</span>
          <span>
            {locales.OPENED} <Age since={item.createdAt} />
            {item.role !== Role.Author && ` ${locales.by(item.author)}`}
          </span>
          {item.stackedOn && <span>{locales.stackedOn(item.stackedOn)}</span>}
          <BranchStates mergeRequestId={item.id} />
          {item.isSelfReviewed && <span>{locales.SELF_REVIEWED}</span>}
        </p>
      </div>
      <ItemActions item={item} onDone={onDone} />
    </li>
  );
}
