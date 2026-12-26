import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter } from 'react-router';
import { RouterProvider } from 'react-router/dom';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Deliveries, Queue } from 'modules/api/types';
import ApiError from 'modules/api/utils/ApiError';
import createItem from 'modules/queue/testUtils/createItem';

describe('<QueuePage />', async () => {
  const fetchQueueSpy = vi.fn();
  const fetchDeliveriesSpy = vi.fn();
  const saveMarkSpy = vi.fn();
  const deleteMarkSpy = vi.fn();
  const followLinkSpy = vi.fn();
  vi.doMock('modules/api/services/fetchQueue', () => ({
    default: fetchQueueSpy,
  }));
  vi.doMock('modules/api/services/fetchDeliveries', () => ({
    default: fetchDeliveriesSpy,
  }));
  vi.doMock('modules/api/services/saveMark', () => ({ default: saveMarkSpy }));
  vi.doMock('modules/api/services/deleteMark', () => ({
    default: deleteMarkSpy,
  }));
  vi.doMock('modules/api/services/followLink', () => ({
    default: followLinkSpy,
  }));
  const { default: QueuePage } = await import('.');

  const queue = {
    yours: [createItem({ id: '1', title: 'Add export' })],
    waiting: [
      createItem({
        id: '2',
        title: 'Cache lookups',
        project: 'shop/web',
        reference: 'shop/web!8',
        step: 'AWAIT_PIPELINE',
      }),
    ],
    drafts: [createItem({ id: '3', title: 'Try maps', step: 'FINISH_DRAFT' })],
    snoozed: [],
    finished: [],
  };

  const open = (address = '/') => {
    const router = createMemoryRouter([{ path: '/', element: <QueuePage /> }], {
      initialEntries: [address],
    });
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
  const titles = () =>
    screen.queryAllByRole('link').map((link) => link.textContent);
  const group = (name: RegExp) => screen.findByRole('region', { name });

  beforeEach(() => {
    fetchQueueSpy.mockResolvedValue(queue);
    fetchDeliveriesSpy.mockResolvedValue({});
    for (const spy of [saveMarkSpy, deleteMarkSpy, followLinkSpy]) {
      // A reply takes long enough for the page to disable the button.
      spy.mockImplementation(
        () => new Promise((resolve) => setTimeout(resolve)),
      );
    }
  });

  describe('normal behavior', () => {
    describe('display', () => {
      it('should put each merge request in the group that it waits for', async () => {
        open();

        expect(
          within(await group(/^Waiting for you 1$/)).getByRole('link')
            .textContent,
        ).toBe('Add export');
        expect(
          within(await group(/^Waiting for others 1$/)).getByRole('link')
            .textContent,
        ).toBe('Cache lookups');
        expect(
          within(await group(/^Drafts 1$/)).getByRole('link').textContent,
        ).toBe('Try maps');
      });

      it('should narrow down by the filters of the address', async () => {
        open('/?project=shop%2Fweb');

        expect((await group(/^Waiting for you 0$/)).textContent).toContain(
          'Nothing here matches the filters.',
        );
        expect(titles()).toEqual(['Cache lookups']);
        expect(
          screen.getByRole<HTMLSelectElement>('combobox', { name: 'Project' })
            .value,
        ).toBe('shop/web');
      });
    });

    describe('event', () => {
      it('should remember the search in the address', async () => {
        const router = open();

        await userEvent.type(
          await screen.findByRole('searchbox', { name: 'Search' }),
          'maps',
        );

        await waitFor(() => expect(titles()).toEqual(['Try maps']));
        expect(router.state.location.search).toBe('?search=maps');
      });

      it('should keep the caret while somebody types inside the search', async () => {
        open('/?search=abcd');
        const field = await screen.findByRole<HTMLInputElement>('searchbox');

        await userEvent.type(field, 'XY', { initialSelectionStart: 1 });

        expect(field.value).toBe('aXYbcd');
      });

      it('should take the search of another address over', async () => {
        const router = open('/?search=maps');
        const field = await screen.findByRole<HTMLInputElement>('searchbox');

        await act(() => router.navigate('/?search=lookups'));

        expect(field.value).toBe('lookups');
        expect(titles()).toEqual(['Cache lookups']);
      });

      it('should offer to clear filters that match nothing', async () => {
        const router = open('/?search=nothing&project=gone');

        await userEvent.click(
          await screen.findByRole('button', { name: 'Clear filters' }),
        );

        expect(titles()).toHaveLength(3);
        expect(router.state.location.search).toBe('');
        expect(screen.getByRole<HTMLInputElement>('searchbox').value).toBe('');
      });

      it('should load again for a click', async () => {
        open();
        fetchQueueSpy.mockResolvedValue({ ...queue, yours: [] });

        await userEvent.click(
          await screen.findByRole('button', { name: 'Refresh' }),
        );

        expect(await screen.findByText('Nothing waits for you.')).toBeDefined();
        expect(fetchQueueSpy).toHaveBeenCalledTimes(2);
      });
    });
  });

  describe('queue is loading', () => {
    describe('display', () => {
      it('should say so', () => {
        fetchQueueSpy.mockReturnValue(new Promise(() => {}));

        open();

        expect(screen.getByRole('status').textContent).toBe(
          'Loading merge requests from GitLab…',
        );
      });
    });
  });

  describe('first load failed', () => {
    describe('event', () => {
      it('should show the queue after another try', async () => {
        fetchQueueSpy.mockRejectedValueOnce(new ApiError('GITLAB_UNAVAILABLE'));
        open();
        expect((await screen.findByRole('alert')).textContent).toContain(
          'GitLab did not answer',
        );
        expect(titles()).toEqual([]);

        await userEvent.click(
          screen.getByRole('button', { name: 'Try again' }),
        );

        await waitFor(() => expect(titles()).toHaveLength(3));
        expect(screen.queryByRole('alert')).toBeNull();
      });
    });
  });

  describe('a later load failed', () => {
    describe('display', () => {
      it('should keep the queue below the problem', async () => {
        open();
        fetchQueueSpy.mockRejectedValue(new ApiError('GITLAB_UNAVAILABLE'));

        await userEvent.click(
          await screen.findByRole('button', { name: 'Refresh' }),
        );

        expect(await screen.findByRole('alert')).toBeDefined();
        expect(titles()).toHaveLength(3);
      });
    });
  });

  describe('merge requests are snoozed or finished', () => {
    beforeEach(() => {
      fetchQueueSpy.mockResolvedValue({
        ...queue,
        snoozed: [createItem({ id: '4', title: 'Later', isSnoozed: true })],
        finished: [
          createItem({
            id: '5',
            title: 'Shipped',
            role: 'FOLLOWER',
            state: 'MERGED',
            isFollowed: true,
          }),
        ],
      });
    });

    describe('display', () => {
      it('should keep the snoozed ones folded', async () => {
        open();

        expect(
          within(await group(/^Merged or closed 1$/)).getByRole('link')
            .textContent,
        ).toBe('Shipped');
        const snoozed = screen.getByText('Later').closest('details');
        expect(snoozed?.open).toBe(false);
      });
    });
  });

  describe('viewer has no drafts', () => {
    describe('display', () => {
      it('should leave their group out', async () => {
        fetchQueueSpy.mockResolvedValue({ ...queue, drafts: [] });
        open();

        await group(/^Waiting for you 1$/);
        expect(screen.getAllByRole('region')).toHaveLength(2);
      });
    });
  });

  describe('viewer marks a merge request', () => {
    describe('event', () => {
      it('should snooze it, load the queue again and say so', async () => {
        open();
        const button = await screen.findByRole('button', {
          name: 'Snooze Add export',
        });
        fetchQueueSpy.mockResolvedValue({ ...queue, yours: [] });

        await userEvent.click(button);

        expect(await screen.findByText('Nothing waits for you.')).toBeDefined();
        expect(saveMarkSpy).toHaveBeenCalledExactlyOnceWith({
          kind: 'snoozes',
          id: '1',
          body: { revision: 'r1' },
        });
        const status = screen.getByText(/^Snoozed “/);
        expect(status.textContent).toBe(
          'Snoozed “Add export” until it changes.',
        );
        expect(document.activeElement).toBe(status);
      });

      it('should offer no second one meanwhile', async () => {
        saveMarkSpy.mockReturnValue(new Promise(() => {}));
        open();
        const button = await screen.findByRole<HTMLButtonElement>('button', {
          name: 'Snooze Add export',
        });

        await userEvent.click(button);

        expect(button.disabled).toBe(true);
      });

      it.each`
        role           | name
        ${'searchbox'} | ${'Search'}
        ${'button'}    | ${'Snooze Cache lookups'}
      `(
        'should leave the focus on the $role meanwhile',
        async ({ role, name }) => {
          open();
          const button = await screen.findByRole('button', {
            name: 'Snooze Add export',
          });
          let resolve: (loaded: Queue) => void = () => {};
          fetchQueueSpy.mockReturnValue(
            new Promise((resolvePromise) => {
              resolve = resolvePromise;
            }),
          );
          await userEvent.click(button);
          const other = screen.getByRole(role, { name });
          act(() => other.focus());

          resolve({ ...queue, yours: [] });

          await screen.findByText('Nothing waits for you.');
          expect(document.activeElement).toBe(other);
        },
      );

      it('should show that another try is under way', async () => {
        saveMarkSpy
          .mockRejectedValueOnce(new ApiError('NO_REPLY'))
          .mockReturnValue(new Promise(() => {}));
        open();

        await userEvent.click(
          await screen.findByRole('button', { name: 'Snooze Add export' }),
        );
        await userEvent.click(
          await screen.findByRole('button', { name: 'Try again' }),
        );

        expect(
          await screen.findByRole('button', { name: 'Trying again…' }),
        ).toBeDefined();
      });

      it('should forget the problem of one action for another', async () => {
        saveMarkSpy
          .mockRejectedValueOnce(new ApiError('NO_REPLY'))
          .mockReturnValue(new Promise(() => {}));
        fetchQueueSpy.mockResolvedValue({
          ...queue,
          yours: [createItem({ id: '1', title: 'Add export', role: 'AUTHOR' })],
        });
        open();
        await userEvent.click(
          await screen.findByRole('button', { name: 'Snooze Add export' }),
        );
        await screen.findByRole('alert');

        await userEvent.click(
          screen.getByRole('button', {
            name: 'Mark as self-reviewed Add export',
          }),
        );

        expect(screen.queryByRole('alert')).toBeNull();
      });

      it('should offer another try when it failed', async () => {
        saveMarkSpy.mockRejectedValueOnce(new ApiError('NO_REPLY'));
        open();

        await userEvent.click(
          await screen.findByRole('button', { name: 'Snooze Add export' }),
        );
        expect((await screen.findByRole('alert')).textContent).toContain(
          'MR Monitor did not reply',
        );
        await userEvent.click(
          screen.getByRole('button', { name: 'Try again' }),
        );

        await waitFor(() => expect(screen.queryByRole('alert')).toBeNull());
        expect(saveMarkSpy).toHaveBeenCalledTimes(2);
      });
    });
  });

  describe('viewer follows a link', () => {
    const follow = async (link: string) => {
      await userEvent.type(
        await screen.findByRole('textbox', {
          name: 'Link to a merge request',
        }),
        link,
      );
      await userEvent.click(screen.getByRole('button', { name: 'Follow' }));
    };

    describe('event', () => {
      it('should load the queue again and empty the field', async () => {
        open();

        await follow('https://git.example.com/a/b/-/merge_requests/1');

        await waitFor(() => expect(fetchQueueSpy).toHaveBeenCalledTimes(2));
        expect(followLinkSpy).toHaveBeenCalledExactlyOnceWith({
          link: 'https://git.example.com/a/b/-/merge_requests/1',
        });
        await waitFor(() =>
          expect(screen.getByRole<HTMLInputElement>('textbox').value).toBe(''),
        );
        const text = screen.getByText('You follow it now.');
        expect(text.closest('form')).not.toBeNull();
      });

      it('should not say that it worked beside a refusal', async () => {
        open();
        await follow('first');
        await screen.findByText('You follow it now.');
        followLinkSpy.mockRejectedValue(new ApiError('LINK_INVALID'));

        await follow('second');

        await screen.findByRole('alert');
        expect(screen.queryByText('You follow it now.')).toBeNull();
      });

      it('should leave the focus where somebody works meanwhile', async () => {
        open();
        const search = await screen.findByRole('searchbox');
        let resolve = () => {};
        followLinkSpy.mockReturnValue(
          new Promise<void>((resolvePromise) => {
            resolve = resolvePromise;
          }),
        );
        await follow('first');
        act(() => search.focus());

        resolve();

        await screen.findByText('You follow it now.');
        expect(document.activeElement).toBe(search);
      });

      it('should keep a link that was typed meanwhile', async () => {
        let resolve = () => {};
        followLinkSpy.mockReturnValue(
          new Promise<void>((resolvePromise) => {
            resolve = resolvePromise;
          }),
        );
        open();
        await follow('first');
        const field = screen.getByRole<HTMLInputElement>('textbox');
        await userEvent.clear(field);
        await userEvent.type(field, 'second');

        resolve();

        await screen.findByText('You follow it now.');
        expect(field.value).toBe('second');
      });

      it.each`
        code                         | text
        ${'LINK_INVALID'}            | ${'That is not a link to a merge request of this GitLab.'}
        ${'MERGE_REQUEST_NOT_FOUND'} | ${'GitLab shows you no merge request there.'}
        ${'GITLAB_UNAVAILABLE'}      | ${'GitLab did not answer'}
      `('should explain $code and keep the link', async ({ code, text }) => {
        followLinkSpy.mockRejectedValue(new ApiError(code));
        open();

        await follow('something');

        expect((await screen.findByRole('alert')).textContent).toContain(text);
        expect(screen.getByRole<HTMLInputElement>('textbox').value).toBe(
          'something',
        );
      });
    });
  });

  describe('branches are watched', () => {
    describe('display', () => {
      it('should show the queue first and add the branches', async () => {
        let resolve: (loaded: Deliveries) => void = () => {};
        fetchDeliveriesSpy.mockReturnValue(
          new Promise((resolvePromise) => {
            resolve = resolvePromise;
          }),
        );
        open();
        await waitFor(() => expect(titles()).toHaveLength(3));
        expect(screen.queryByText('On beta')).toBeNull();

        resolve({ '1': [{ name: 'beta', state: 'CURRENT' }] });

        const text = await screen.findByText('On beta');
        expect(text.closest('li')?.textContent).toContain('Add export');
      });

      it('should say when they could not be checked', async () => {
        fetchDeliveriesSpy.mockRejectedValue(
          new ApiError('GITLAB_UNAVAILABLE'),
        );
        open();

        expect(
          await screen.findByText(
            'The watched branches could not be checked. Refresh to try again.',
          ),
        ).toBeDefined();
        expect(titles()).toHaveLength(3);
      });
    });

    describe('event', () => {
      it('should blame only the queue when nothing answers', async () => {
        open();
        const refresh = await screen.findByRole('button', { name: 'Refresh' });
        fetchQueueSpy.mockRejectedValue(new ApiError('NO_REPLY'));
        fetchDeliveriesSpy.mockRejectedValue(new ApiError('NO_REPLY'));

        await userEvent.click(refresh);

        expect(await screen.findByRole('alert')).toBeDefined();
        expect(screen.queryByText(/could not be checked/)).toBeNull();
      });

      it('should not check them again because a row comes back', async () => {
        fetchDeliveriesSpy.mockRejectedValue(new ApiError('NO_REPLY'));
        open();
        await screen.findByText(/could not be checked/);
        const field = screen.getByRole('searchbox');

        await userEvent.type(field, 'maps');
        await userEvent.clear(field);

        await waitFor(() => expect(titles()).toHaveLength(3));
        expect(fetchDeliveriesSpy).toHaveBeenCalledTimes(1);
      });

      it('should check them again for a refresh', async () => {
        open();

        await userEvent.click(
          await screen.findByRole('button', { name: 'Refresh' }),
        );

        await waitFor(() =>
          expect(fetchDeliveriesSpy).toHaveBeenCalledTimes(2),
        );
      });
    });
  });
});
