import { useId } from 'react';
import QueueItem from 'modules/queue/pages/QueuePage/components/QueueItem';
import styles from './styles.module.css';
import type { QueueGroupProps } from './types';

export default function QueueGroup({
  title,
  items,
  emptyText,
  isFolded = false,
  onDone,
}: QueueGroupProps) {
  const titleId = useId();

  if (items.length === 0 && !emptyText) {
    return null;
  }

  const heading = (
    <h2 className={styles.title} id={titleId}>
      {title} <span className={styles.count}>{items.length}</span>
    </h2>
  );
  const list = (
    <ul className={styles.list}>
      {items.map((item) => (
        <QueueItem key={item.id} item={item} onDone={onDone} />
      ))}
    </ul>
  );

  return (
    <section aria-labelledby={titleId}>
      {isFolded ? (
        <details>
          <summary className={styles.summary}>{heading}</summary>
          {list}
        </details>
      ) : (
        <>
          {heading}
          {items.length > 0 ? (
            list
          ) : (
            <p className={styles.empty}>{emptyText}</p>
          )}
        </>
      )}
    </section>
  );
}
