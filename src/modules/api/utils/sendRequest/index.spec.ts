import * as v from 'valibot';
import { describe, expect, it, vi } from 'vitest';
import stubReply from 'modules/api/testUtils/stubReply';

describe('sendRequest()', async () => {
  const { default: ApiError } = await import('modules/api/utils/ApiError');
  const { default: sendRequest } = await import('.');

  const schema = v.object({ name: v.string() });
  const send = (signal = new AbortController().signal) =>
    sendRequest({ method: 'GET', path: '/queue', signal, schema });

  it('should resolve with the decoded reply of a request under /api', async () => {
    const readRequests = stubReply({ body: { name: 'mint', extra: 1 } });

    expect(await send()).toStrictEqual({ name: 'mint' });
    expect(readRequests()).toStrictEqual([
      { method: 'GET', url: '/api/queue', body: undefined },
    ]);
  });

  it.each`
    case                                 | status | body                                         | code
    ${'the server refuses'}              | ${502} | ${{ error: { code: 'GITLAB_UNAVAILABLE' } }} | ${'GITLAB_UNAVAILABLE'}
    ${'the refusal has an unknown code'} | ${502} | ${{ error: { code: 'NEWER' } }}              | ${'UNEXPECTED'}
    ${'the refusal is not JSON'}         | ${502} | ${undefined}                                 | ${'UNEXPECTED'}
    ${'the reply breaks the contract'}   | ${200} | ${{ name: 1 }}                               | ${'REPLY_UNREADABLE'}
    ${'the reply has no body'}           | ${200} | ${undefined}                                 | ${'REPLY_UNREADABLE'}
  `('should reject with $code when $case', async ({ status, body, code }) => {
    stubReply({ status, body });

    const reply = send();

    await expect(reply).rejects.toBeInstanceOf(ApiError);
    await expect(reply).rejects.toHaveProperty('code', code);
  });

  it('should reject with NO_REPLY when nothing answers', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('down')));

    await expect(send()).rejects.toHaveProperty('code', 'NO_REPLY');
  });

  it('should reject with NO_REPLY when the reply takes too long', async () => {
    const timeoutSpy = vi
      .spyOn(AbortSignal, 'timeout')
      .mockReturnValue(AbortSignal.abort());
    vi.stubGlobal(
      'fetch',
      vi.fn(async (_url: string, init: RequestInit) => {
        init.signal?.throwIfAborted();
        return new Response('{"name":"mint"}');
      }),
    );

    await expect(send()).rejects.toHaveProperty('code', 'NO_REPLY');
    expect(timeoutSpy).toHaveBeenCalledExactlyOnceWith(90_000);
  });

  it('should reject as aborted when the caller cancelled', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('down')));

    await expect(send(AbortSignal.abort())).rejects.toHaveProperty(
      'name',
      'AbortError',
    );
  });
});
