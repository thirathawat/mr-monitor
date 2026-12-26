import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import readSample from 'modules/api/testUtils/readSample';
import stubReply from 'modules/api/testUtils/stubReply';

describe('<App />', async () => {
  const { default: App } = await import('.');

  afterEach(() => {
    window.dispatchEvent(new Event('online'));
  });

  describe('computer is offline', () => {
    describe('event', () => {
      it('should still ask the server, which runs on the same computer', async () => {
        vi.stubGlobal('scrollTo', vi.fn());
        const readRequests = stubReply({
          body: readSample('responses/queue.json'),
        });
        render(<App />);
        const button = await screen.findByRole('button', { name: 'Refresh' });
        window.dispatchEvent(new Event('offline'));

        await userEvent.click(button);

        const queueRequests = () =>
          readRequests().filter(({ url }) => url === '/api/queue');
        await waitFor(() => expect(queueRequests()).toHaveLength(2));
      });
    });
  });
});
