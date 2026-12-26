import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';

describe('<BranchStates />', async () => {
  const fetchDeliveriesSpy = vi.fn();
  vi.doMock('modules/api/services/fetchDeliveries', () => ({
    default: fetchDeliveriesSpy,
  }));
  const { default: BranchStates } = await import('.');

  describe.each`
    state         | text
    ${'CURRENT'}  | ${'On beta'}
    ${'OUTDATED'} | ${'Older version on beta'}
    ${'MISSING'}  | ${'Not on beta'}
    ${'UNKNOWN'}  | ${'Unclear whether it is on beta'}
  `('state = $state', ({ state, text }) => {
    describe('display', () => {
      it(`should say "${text}"`, async () => {
        fetchDeliveriesSpy.mockResolvedValue({
          '42': [{ name: 'beta', state }],
        });

        render(
          <QueryClientProvider client={new QueryClient()}>
            <BranchStates mergeRequestId="42" />
          </QueryClientProvider>,
        );

        expect(await screen.findByText(text)).toBeDefined();
      });
    });
  });
});
