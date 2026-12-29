import type { ApiResult } from '../types/migration';

export class ApiError extends Error {
  readonly code: number;

  constructor(code: number, message: string) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
  }
}

export interface RequestClientOptions {
  baseUrl?: string;
  getToken: () => string | null;
  onUnauthorized?: () => void;
  fetchImpl?: typeof fetch;
}

export function createRequestClient(opts: RequestClientOptions) {
  const baseUrl = (opts.baseUrl ?? '').replace(/\/$/, '');
  const fetchFn = opts.fetchImpl ?? fetch;

  async function request<T>(
    path: string,
    init: { method?: 'GET' | 'POST'; body?: unknown; query?: Record<string, string | number | boolean | undefined> } = {},
  ): Promise<T> {
    let url = `${baseUrl}${path}`;
    if (init.query) {
      const qs = new URLSearchParams();
      for (const [k, v] of Object.entries(init.query)) {
        if (v !== undefined && v !== '') {
          qs.set(k, String(v));
        }
      }
      const encoded = qs.toString();
      if (encoded) {
        url += `?${encoded}`;
      }
    }

    const headers: Record<string, string> = {};
    const token = opts.getToken();
    if (token) {
      headers.Authorization = `Bearer ${token}`;
    }
    let body: string | undefined;
    if (init.body !== undefined) {
      headers['Content-Type'] = 'application/json';
      body = JSON.stringify(init.body);
    }

    const res = await fetchFn(url, {
      method: init.method ?? 'GET',
      headers,
      body,
    });
    if (!res.ok) {
      throw new ApiError(res.status, `HTTP ${res.status}`);
    }

    const payload = (await res.json()) as ApiResult<T>;
    if (payload.code === 401) {
      opts.onUnauthorized?.();
      throw new ApiError(401, payload.message || 'Unauthorized');
    }
    if (payload.code !== 200) {
      throw new ApiError(payload.code, payload.message || 'Request failed');
    }
    return payload.data;
  }

  return {
    get: <T>(path: string, query?: Record<string, string | number | boolean | undefined>) =>
      request<T>(path, { method: 'GET', query }),
    post: <T>(path: string, body?: unknown) =>
      request<T>(path, { method: 'POST', body }),
  };
}
