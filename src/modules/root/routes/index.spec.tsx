import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { createMemoryRouter, RouterProvider } from 'react-router';
import { beforeEach, describe, expect, it, vi } from 'vitest';

describe('routes', async () => {
  const QueuePageSpy = vi.fn(() => <h1>Queue page</h1>);

  vi.doMock('modules/queue/pages/QueuePage', () => ({
    default: QueuePageSpy,
  }));
  vi.doMock('modules/flow/pages/FlowPage', () => ({
    default: () => <h1>Flow page</h1>,
  }));
  const { default: routes } = await import('.');

  const open = (path: string) =>
    render(
      <RouterProvider
        router={createMemoryRouter(routes, { initialEntries: [path] })}
      />,
    );

  beforeEach(() => {
    vi.stubGlobal('scrollTo', vi.fn());
  });

  it('should open the queue and mark it in the navigation', () => {
    open('/');

    expect(screen.getByRole('heading').textContent).toBe('Queue page');
    expect(
      screen.getByRole('link', { name: 'Queue' }).getAttribute('aria-current'),
    ).toBe('page');
  });

  it('should open the flow from the navigation', async () => {
    open('/');

    await userEvent.click(screen.getByRole('link', { name: 'Flow' }));

    expect(screen.getByRole('heading').textContent).toBe('Flow page');
  });

  it('should lead back from an address without a page', () => {
    open('/nowhere');

    expect(screen.getByRole('heading').textContent).toBe(
      'There is no page at this address',
    );
    expect(
      screen
        .getByRole('link', { name: 'Go to the queue' })
        .getAttribute('href'),
    ).toBe('/');
  });

  it('should offer to load a broken page again and keep the navigation', () => {
    vi.spyOn(console, 'error').mockReturnValue();
    QueuePageSpy.mockImplementation(() => {
      throw new Error('broken');
    });

    open('/?project=a');

    expect(
      screen
        .getByRole('link', { name: 'Load the page again' })
        .getAttribute('href'),
    ).toBe('/?project=a');
    expect(screen.getByRole('navigation', { name: 'Main' })).toBeDefined();
  });
});
