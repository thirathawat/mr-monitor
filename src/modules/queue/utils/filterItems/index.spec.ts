import { describe, expect, it } from 'vitest';
import createItem from 'modules/queue/testUtils/createItem';

describe('filterItems()', async () => {
  const { default: filterItems } = await import('.');

  const items = [
    createItem({ id: '1', title: 'Add export', author: 'Mint' }),
    createItem({
      id: '2',
      title: 'Cache lookups',
      project: 'shop/web',
      reference: 'shop/web!17',
    }),
  ];

  it.each`
    search          | project       | ids
    ${''}           | ${''}         | ${['1', '2']}
    ${'  EXPORT '}  | ${''}         | ${['1']}
    ${'mint add'}   | ${''}         | ${['1']}
    ${'!17'}        | ${''}         | ${['2']}
    ${'export !17'} | ${''}         | ${[]}
    ${''}           | ${'shop/web'} | ${['2']}
    ${''}           | ${'shop'}     | ${[]}
    ${'export'}     | ${'shop/web'} | ${[]}
  `(
    'should keep $ids for "$search" in "$project"',
    ({ search, project, ids }) => {
      expect(
        filterItems({ items, search, project }).map(({ id }) => id),
      ).toEqual(ids);
    },
  );
});
