import type { Item } from 'modules/api/types';

/**
 * Builds a merge request that waits for a review by the viewer.
 *
 * @example
 * ```ts
 * createItem({ title: 'Add export' })
 * ```
 */
export default function createItem(overrides: Partial<Item> = {}): Item {
  return {
    id: '42',
    project: 'shop/api',
    reference: 'shop/api!7',
    title: 'Add export',
    url: 'https://git.example.com/shop/api/-/merge_requests/7',
    author: 'ton',
    role: 'REVIEWER',
    step: 'REVIEW',
    stackedOn: null,
    state: 'OPEN',
    revision: 'r1',
    headSha: 'abc',
    isSnoozed: false,
    isSelfReviewed: false,
    isFollowed: false,
    createdAt: new Date('2026-03-01T09:00:00Z'),
    ...overrides,
  };
}
