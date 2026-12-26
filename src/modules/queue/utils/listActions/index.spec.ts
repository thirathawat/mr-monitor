import { describe, expect, it } from 'vitest';
import createItem from 'modules/queue/testUtils/createItem';

describe('listActions()', async () => {
  const { default: listActions } = await import('.');

  it.each`
    situation             | overrides                                                  | actions
    ${'to review'}        | ${{}}                                                      | ${['SNOOZE']}
    ${'snoozed'}          | ${{ isSnoozed: true }}                                     | ${['WAKE']}
    ${'own'}              | ${{ role: 'AUTHOR' }}                                      | ${['MARK_SELF_REVIEWED', 'SNOOZE']}
    ${'own and read'}     | ${{ role: 'AUTHOR', isSelfReviewed: true }}                | ${['UNMARK_SELF_REVIEWED', 'SNOOZE']}
    ${'own, no commit'}   | ${{ role: 'AUTHOR', headSha: '' }}                         | ${['SNOOZE']}
    ${'followed'}         | ${{ role: 'FOLLOWER', isFollowed: true }}                  | ${['SNOOZE', 'UNFOLLOW']}
    ${'finished'}         | ${{ role: 'FOLLOWER', isFollowed: true, state: 'MERGED' }} | ${['UNFOLLOW']}
    ${'followed and own'} | ${{ role: 'AUTHOR', isFollowed: true }}                    | ${['MARK_SELF_REVIEWED', 'SNOOZE', 'UNFOLLOW']}
  `('should offer $actions when it is $situation', ({ overrides, actions }) => {
    expect(listActions(createItem(overrides))).toEqual(actions);
  });
});
