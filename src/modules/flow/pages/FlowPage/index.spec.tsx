import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter } from 'react-router';
import { RouterProvider } from 'react-router/dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Flow } from 'modules/api/types';
import ApiError from 'modules/api/utils/ApiError';

describe('<FlowPage />', async () => {
  const fetchFlowSpy = vi.fn();
  vi.doMock('modules/api/services/fetchFlow', () => ({
    default: fetchFlowSpy,
  }));
  const { default: FlowPage } = await import('.');

  const mergeRequest = {
    id: '1',
    reference: 'shop/api!7',
    title: 'Add export',
    url: 'https://git.example.com/shop/api/-/merge_requests/7',
    createdAt: new Date('2026-02-01T09:00:00Z'),
    timeToMergeSeconds: 12 * 86_400,
  };
  const flow: Flow = {
    current: { count: 5, medianSeconds: 7200, p75Seconds: 86_400 },
    previous: { count: 3, medianSeconds: 10_800, p75Seconds: 172_800 },
    days: [
      { date: '2026-03-01', count: 1 },
      { date: '2026-03-02', count: 4 },
      { date: '2026-03-03', count: 0 },
    ],
    slowest: [mergeRequest],
    aging: [
      {
        ...mergeRequest,
        id: '2',
        title: 'Try maps',
        timeToMergeSeconds: null,
      },
    ],
  };

  const open = (address = '/flow') => {
    const router = createMemoryRouter(
      [{ path: '/flow', element: <FlowPage /> }],
      { initialEntries: [address] },
    );
    render(
      <QueryClientProvider
        client={
          new QueryClient({ defaultOptions: { queries: { retry: false } } })
        }
      >
        <RouterProvider router={router} />
      </QueryClientProvider>,
    );
    return router;
  };
  const askedDays = () => fetchFlowSpy.mock.calls.map(([{ days }]) => days);
  // The chart is hidden from a screen reader, which gets the table instead.
  const columns = (chart: HTMLElement) =>
    within(chart).getAllByRole('listitem', { hidden: true });
  const firstColumn = (chart: HTMLElement) => columns(chart)[0] as HTMLElement;
  const section = (name: string) => screen.findByRole('region', { name });

  beforeEach(() => {
    fetchFlowSpy.mockReset().mockResolvedValue(flow);
  });

  describe('normal behavior', () => {
    describe('display', () => {
      it('should compare the numbers with the days before', async () => {
        open();

        const text = (await section('Summary')).textContent;
        expect(text).toContain('Merged5The 3 days before: 3');
        expect(text).toContain(
          'Median time to merge2 hoursThe 3 days before: 3 hours',
        );
        expect(text).toContain(
          'Three quarters merged within1 dayThe 3 days before: 2 days',
        );
        expect(askedDays()).toEqual([30]);
      });

      it('should point out the busiest day and offer every number', async () => {
        open();

        const chart = await section('Merges per day');
        expect(
          within(chart).getByText('Most in a day: 4 on Mon, Mar 2'),
        ).toBeDefined();
        expect(
          within(chart)
            .getAllByRole('row', { hidden: true })
            .map((row) => row.textContent),
        ).toEqual(['DayMerged', 'Sun, Mar 11', 'Mon, Mar 24', 'Tue, Mar 30']);
      });

      it('should let the busiest day fill the chart', async () => {
        open();

        const chart = await section('Merges per day');
        expect(
          columns(chart).map(
            (column) => (column.firstElementChild as HTMLElement).style.height,
          ),
        ).toEqual(['25%', '100%', '0%']);
      });

      it('should list what was slow and what is open for long', async () => {
        open();

        const slowest = await section('Slowest merges');
        expect(
          within(slowest)
            .getByRole('link', { name: 'Add export' })
            .getAttribute('href'),
        ).toBe('https://git.example.com/shop/api/-/merge_requests/7');
        expect(slowest.textContent).toContain('12 days');
        const aging = await section('Open longer than usual');
        expect(aging.textContent).toContain('Try maps');
        expect(aging.textContent).toContain('longer than 1 day');
      });

      it.each(['12', 'many', ''])(
        'should show 30 days for the period "%s"',
        async (days) => {
          open(`/flow?days=${days}`);

          await section('Summary');
          expect(askedDays()).toEqual([30]);
        },
      );
    });

    describe('event', () => {
      it('should tell the number of the day while the pointer is on it', async () => {
        open();
        const chart = await section('Merges per day');

        await userEvent.hover(firstColumn(chart));
        expect(within(chart).getByText('Sun, Mar 1: 1 merged')).toBeDefined();

        await userEvent.unhover(firstColumn(chart));
        expect(within(chart).getByText(/^Most in a day/)).toBeDefined();
      });

      it('should read new numbers to a pointer that rests', async () => {
        const router = open();
        const chart = await section('Merges per day');
        await userEvent.hover(firstColumn(chart));
        fetchFlowSpy.mockResolvedValue({
          ...flow,
          days: [{ date: '2026-03-01', count: 9 }],
        });

        await act(() => router.navigate('/flow?days=7'));

        expect(
          await within(chart).findByText('Sun, Mar 1: 9 merged'),
        ).toBeDefined();
      });

      it('should remember another period and keep the numbers meanwhile', async () => {
        const router = open();
        await section('Summary');
        fetchFlowSpy.mockReturnValue(new Promise(() => {}));

        await userEvent.selectOptions(
          screen.getByRole('combobox', { name: 'Period' }),
          'Last 7 days',
        );

        expect(router.state.location.search).toBe('?days=7');
        expect(askedDays()).toEqual([30, 7]);
        const summary = await section('Summary');
        expect(summary.textContent).toContain('Merged5');
        expect(summary.closest('[aria-busy="true"]')).not.toBeNull();
        expect(screen.getByRole('status').textContent).toBe(
          'Loading your merges from GitLab…',
        );
      });
    });
  });

  describe('nothing was merged', () => {
    describe('display', () => {
      it('should say so and leave out what it cannot tell', async () => {
        const none = { count: 0, medianSeconds: null, p75Seconds: null };
        fetchFlowSpy.mockResolvedValue({
          ...flow,
          current: none,
          slowest: [],
          aging: [],
        });
        open();

        expect(
          await screen.findByText('You merged nothing in the last 3 days.'),
        ).toBeDefined();
        expect(screen.getAllByRole('region')).toHaveLength(1);
        expect((await section('Summary')).textContent).toContain(
          'Median time to merge–',
        );
      });
    });
  });

  describe('nothing is open for long', () => {
    describe('display', () => {
      it('should say so', async () => {
        fetchFlowSpy.mockResolvedValue({ ...flow, aging: [] });
        open();

        expect((await section('Open longer than usual')).textContent).toContain(
          'None of your open merge requests is that old.',
        );
      });
    });
  });

  describe('load failed', () => {
    describe('event', () => {
      it('should show the report after another try', async () => {
        fetchFlowSpy.mockRejectedValueOnce(new ApiError('GITLAB_UNAVAILABLE'));
        open();
        expect((await screen.findByRole('alert')).textContent).toContain(
          'GitLab did not answer',
        );

        await userEvent.click(
          screen.getByRole('button', { name: 'Try again' }),
        );

        await section('Summary');
        expect(screen.queryByRole('alert')).toBeNull();
      });
    });
  });
});
