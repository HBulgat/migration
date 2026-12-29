import { describe, expect, it, vi } from 'vitest';
import { ApiError, createRequestClient } from './client';

describe('createRequestClient', () => {
  it('attaches Bearer token, encodes query params, and unwraps code 200 payload', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ code: 200, message: 'success', data: [{ migration_key: 'k1' }] }),
    });

    const client = createRequestClient({
      getToken: () => 'jwt-token',
      fetchImpl: fetchMock as unknown as typeof fetch,
    });

    const data = await client.get<{ migration_key: string }[]>('/api/v1/migration_task/list', {
      migration_key: 'k1',
      page: 1,
      empty: '',
    });

    expect(data).toEqual([{ migration_key: 'k1' }]);
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/v1/migration_task/list?migration_key=k1&page=1',
      expect.objectContaining({
        method: 'GET',
        headers: { Authorization: 'Bearer jwt-token' },
      }),
    );
  });

  it('invokes onUnauthorized and throws ApiError(401) when server returns HTTP 200 with code 401', async () => {
    const onUnauthorized = vi.fn();
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ code: 401, message: 'invalid token' }),
    });

    const client = createRequestClient({
      getToken: () => 'expired',
      onUnauthorized,
      fetchImpl: fetchMock as unknown as typeof fetch,
    });

    await expect(client.get('/api/v1/migration_task/list_all')).rejects.toThrow(ApiError);
    expect(onUnauthorized).toHaveBeenCalledTimes(1);
  });
});
