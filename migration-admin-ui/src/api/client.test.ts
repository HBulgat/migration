import { describe, expect, it, vi } from 'vitest';
import { computeLoginProof } from '../utils/crypto';
import { ApiError, createRequestClient } from './client';

const env = (globalThis as { process?: { env?: Record<string, string | undefined> } }).process?.env ?? {};
const serverAddr = env.TEST_SERVER_ADDR;
const adminUser = env.TEST_ADMIN_USER ?? 'admin';
const adminPass = env.TEST_ADMIN_PASS ?? 'admin123';

describe('createRequestClient (real migration-server)', () => {
  const runIfReal = serverAddr ? it : it.skip;

  runIfReal('invokes onUnauthorized and throws ApiError(401) against real server when unauthenticated', async () => {
    const onUnauthorized = vi.fn();
    const client = createRequestClient({
      baseUrl: serverAddr,
      getToken: () => null,
      onUnauthorized,
    });

    await expect(client.get('/api/v1/migration_task/list_all')).rejects.toThrow(ApiError);
    expect(onUnauthorized).toHaveBeenCalledTimes(1);
  });

  runIfReal('completes challenge-response login and queries real tasks with Bearer token', async () => {
    let token: string | null = null;
    const client = createRequestClient({
      baseUrl: serverAddr,
      getToken: () => token,
    });

    const { nonce } = await client.get<{ nonce: string; expires_in: number }>('/api/v1/auth/challenge');
    expect(nonce).toBeTruthy();

    const proof = await computeLoginProof(adminUser, adminPass, nonce);
    const loginRes = await client.post<{ token: string; username: string }>('/api/v1/auth/login', {
      username: adminUser,
      nonce,
      password_hash: proof,
    });
    expect(loginRes.token).toBeTruthy();
    token = loginRes.token;

    const tasks = await client.get<Array<{ migration_key: string }>>('/api/v1/migration_task/list_all');
    expect(Array.isArray(tasks)).toBe(true);
  });
});
