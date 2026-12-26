import { vi } from 'vitest';
import type { SentRequest, StubReplyParams } from './types';

/**
 * Replaces `fetch` so that every request gets the same reply.
 *
 * @returns Lists the requests sent since, with their bodies parsed
 *
 * @example
 * ```ts
 * const readRequests = stubReply({ status: 204 })
 * ```
 */
export default function stubReply({
  body,
  status = 200,
}: StubReplyParams = {}): () => SentRequest[] {
  const fetchSpy = vi.fn<
    (url: string, init?: RequestInit) => Promise<Response>
  >(
    async () =>
      new Response(body === undefined ? null : JSON.stringify(body), {
        status,
      }),
  );
  vi.stubGlobal('fetch', fetchSpy);

  return () =>
    fetchSpy.mock.calls.map(([url, init]) => ({
      method: init?.method,
      url,
      body: init?.body ? JSON.parse(String(init.body)) : undefined,
    }));
}
