import { describe, expect, it } from 'vitest';

describe('stubReply()', async () => {
  const { default: stubReply } = await import('.');

  it('should reply to fetch with the body and the status', async () => {
    stubReply({ body: { name: 'Mint' }, status: 201 });

    const response = await fetch('/api/me');

    expect(response.status).toBe(201);
    expect(await response.json()).toEqual({ name: 'Mint' });
  });

  it('should reply with status 200 and no body when nothing is given', async () => {
    stubReply();

    const response = await fetch('/api/me');

    expect(response.status).toBe(200);
    expect(await response.text()).toBe('');
  });

  it('should list what was sent', async () => {
    const readRequests = stubReply();

    await fetch('/api/me', { method: 'PATCH', body: '{"name":"Mint"}' });
    await fetch('/api/course', { method: 'GET' });

    expect(readRequests()).toStrictEqual([
      { method: 'PATCH', url: '/api/me', body: { name: 'Mint' } },
      { method: 'GET', url: '/api/course', body: undefined },
    ]);
  });
});
