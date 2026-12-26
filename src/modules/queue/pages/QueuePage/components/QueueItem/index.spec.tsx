import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import type { Item } from 'modules/api/types';
import createItem from 'modules/queue/testUtils/createItem';

describe('<QueueItem />', async () => {
  vi.doMock('modules/api/services/fetchDeliveries', () => ({
    default: vi.fn().mockResolvedValue({}),
  }));
  const { default: QueueItem } = await import('.');

  const renderItem = (item: Item) =>
    render(
      <QueryClientProvider client={new QueryClient()}>
        <ul>
          <QueueItem item={item} onDone={vi.fn()} />
        </ul>
      </QueryClientProvider>,
    );
  const text = () => screen.getByRole('listitem').textContent;

  describe('normal behavior', () => {
    describe('display', () => {
      it('should lead with the step and link to GitLab in a new tab', () => {
        renderItem(createItem());

        expect(text()).toMatch(/^Review/);
        expect(text()).toContain('shop/api!7');
        const link = screen.getByRole('link', { name: 'Add export' });
        expect(link.getAttribute('href')).toBe(
          'https://git.example.com/shop/api/-/merge_requests/7',
        );
        expect(link.getAttribute('target')).toBe('_blank');
        expect(link.getAttribute('rel')).toBe('noreferrer');
      });

      it('should name the author of what the viewer reviews', () => {
        renderItem(createItem());

        expect(text()).toMatch(/Opened .* by ton/);
      });
    });
  });

  describe('viewer is the author', () => {
    describe('display', () => {
      it('should leave the author out', () => {
        renderItem(createItem({ role: 'AUTHOR', author: 'mint' }));

        expect(text()).not.toContain('mint');
      });
    });
  });

  describe.each`
    step                   | label
    ${'RESOLVE_CONFLICTS'} | ${'Resolve conflicts'}
    ${'REBASE'}            | ${'Rebase'}
    ${'FIX_PIPELINE'}      | ${'Fix the pipeline'}
    ${'ADDRESS_CHANGES'}   | ${'Make requested changes'}
    ${'REPLY'}             | ${'Reply to comments'}
    ${'READ_REPLY'}        | ${'Read the reply'}
    ${'MERGE'}             | ${'Merge'}
    ${'FIND_BLOCKER'}      | ${'Check what blocks it'}
    ${'FINISH_DRAFT'}      | ${'Finish the draft'}
    ${'AWAIT_PIPELINE'}    | ${'Pipeline is running'}
    ${'AWAIT_APPROVAL'}    | ${'Needs approval'}
    ${'AWAIT_REPLY'}       | ${'Needs a reply'}
    ${'AWAIT_CHECK'}       | ${'GitLab is checking'}
    ${'AWAIT_AUTHOR'}      | ${'Up to the author'}
    ${'AWAIT_OTHERS'}      | ${'Following'}
  `('step = $step', ({ step, label }) => {
    describe('display', () => {
      it(`should say "${label}"`, () => {
        renderItem(createItem({ step }));

        expect(screen.getByText(label)).toBeDefined();
      });
    });
  });

  describe('merge request is finished', () => {
    describe('display', () => {
      it.each`
        state       | label
        ${'MERGED'} | ${'Merged'}
        ${'CLOSED'} | ${'Closed'}
      `('should say $label instead of a step', ({ state, label }) => {
        renderItem(createItem({ state }));

        expect(text()).toMatch(new RegExp(`^${label}`));
      });
    });
  });

  describe('viewer read the latest commit through', () => {
    describe('display', () => {
      it('should say so', () => {
        renderItem(createItem({ role: 'AUTHOR', isSelfReviewed: true }));

        expect(screen.getByText('Self-reviewed')).toBeDefined();
      });
    });
  });

  describe('merge request is stacked on another', () => {
    describe('display', () => {
      it('should name the one below', () => {
        renderItem(createItem({ stackedOn: '!41' }));

        expect(screen.getByText('Stacked on !41')).toBeDefined();
      });
    });
  });
});
