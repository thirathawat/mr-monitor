import type { ChangeEvent } from 'react';
import Age from 'common/components/Age';
import Button from 'common/components/Button';
import Field from 'common/components/Field';
import * as locales from 'modules/queue/pages/QueuePage/locales';
import styles from './styles.module.css';
import type { QueueToolbarProps } from './types';

/** Narrows the queue down and loads it again. */
export default function QueueToolbar({
  search,
  project,
  projects,
  loadedAt,
  isRefreshing,
  onSearchChange,
  onProjectChange,
  onRefresh,
}: QueueToolbarProps) {
  const handleSearchChange = (event: ChangeEvent<HTMLInputElement>) =>
    onSearchChange(event.target.value);
  const handleProjectChange = (event: ChangeEvent<HTMLSelectElement>) =>
    onProjectChange(event.target.value);

  return (
    <div className={styles.toolbar}>
      <Field label={locales.SEARCH}>
        <input
          type="search"
          value={search}
          placeholder={locales.SEARCH_HINT}
          onChange={handleSearchChange}
        />
      </Field>
      <Field label={locales.PROJECT}>
        <select value={project} onChange={handleProjectChange}>
          <option value="">{locales.ALL_PROJECTS}</option>
          {projects.map((path) => (
            <option key={path}>{path}</option>
          ))}
        </select>
      </Field>
      <div className={styles.freshness}>
        <span>
          {locales.LOADED} <Age since={loadedAt} />
        </span>
        <Button
          className={styles.refresh}
          onClick={onRefresh}
          disabled={isRefreshing}
        >
          {isRefreshing ? locales.REFRESHING : locales.REFRESH}
        </Button>
      </div>
    </div>
  );
}
