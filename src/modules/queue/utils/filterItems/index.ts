import type { Item } from 'modules/api/types';
import type { FilterItemsParams } from './types';

/**
 * Keeps the merge requests of a project whose title, reference or author has
 * every word of the search.
 *
 * @example
 * ```ts
 * filterItems({ items, search: 'export !7', project: '' })
 * ```
 */
export default function filterItems({
  items,
  search,
  project,
}: FilterItemsParams): Item[] {
  const words = search.toLowerCase().split(/\s+/).filter(Boolean);
  return items.filter((item) => {
    const text = `${item.title} ${item.reference} ${item.author}`.toLowerCase();
    return (
      (!project || item.project === project) &&
      words.every((word) => text.includes(word))
    );
  });
}
