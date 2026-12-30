import { createRequestClient } from './client';
import { computeLoginProof } from '../utils/crypto';
import type {
  AlertRule,
  AlertTemplate,
  DiffRecord,
  DiffRule,
  DiffStatistics,
  GrayRule,
  LoginResponse,
  MigrationTask,
  MigrationTaskStatus,
  PageData,
  SDKToken,
  SDKTokenCreateResult,
} from '../types/migration';

const TOKEN_KEY = 'migration_jwt_token';

export function getStoredToken(): string | null {
  return localStorage.getItem(TOKEN_KEY);
}

export function setStoredToken(token: string) {
  localStorage.setItem(TOKEN_KEY, token);
}

export function clearStoredToken() {
  localStorage.removeItem(TOKEN_KEY);
}

const http = createRequestClient({
  getToken: getStoredToken,
  onUnauthorized: () => {
    clearStoredToken();
    if (window.location.pathname !== '/login') {
      window.location.href = '/login';
    }
  },
});

export const authApi = {
  challenge: () => http.get<{ nonce: string; expires_in: number }>('/api/v1/auth/challenge'),
  login: async (username: string, password: string) => {
    const { nonce } = await http.get<{ nonce: string; expires_in: number }>('/api/v1/auth/challenge');
    const password_hash = await computeLoginProof(username, password, nonce);
    return http.post<LoginResponse>('/api/v1/auth/login', { username, nonce, password_hash });
  },
  logout: () => http.post<boolean>('/api/v1/auth/logout'),
  currentUser: () => http.get<{ username: string; display_name: string }>('/api/v1/auth/query_current_user'),
};

export const taskApi = {
  list: (params: { migration_key?: string; page?: number; page_size?: number }) =>
    http.get<PageData<MigrationTask>>('/api/v1/migration_task/list', params),
  listAll: () => http.get<MigrationTask[]>('/api/v1/migration_task/list_all'),
  create: (body: { migration_key: string; status?: MigrationTaskStatus; description?: string }) =>
    http.post<MigrationTask>('/api/v1/migration_task/create', body),
  update: (body: { migration_key: string; status?: MigrationTaskStatus; description?: string }) =>
    http.post<MigrationTask>('/api/v1/migration_task/update', body),
  updateStatus: (migration_key: string, status: MigrationTaskStatus) =>
    http.post<MigrationTask>('/api/v1/migration_task/update_status', { migration_key, status }),
  delete: (migration_key: string) =>
    http.post<boolean>('/api/v1/migration_task/delete', { migration_key }),
};

export const grayRuleApi = {
  list: (migration_key: string) => http.get<GrayRule[]>('/api/v1/gray_rule/list', { migration_key }),
  create: (body: Omit<GrayRule, 'rule_id'> & { rule_id?: string }) =>
    http.post<GrayRule>('/api/v1/gray_rule/create', body),
  update: (body: GrayRule) => http.post<GrayRule>('/api/v1/gray_rule/update', body),
  updateEnable: (migration_key: string, rule_id: string, enable: boolean) =>
    http.post<GrayRule>('/api/v1/gray_rule/update_enable', { migration_key, rule_id, enable }),
  delete: (migration_key: string, rule_id: string) =>
    http.post<boolean>('/api/v1/gray_rule/delete', { migration_key, rule_id }),
};

export const diffRuleApi = {
  list: (migration_key: string) => http.get<DiffRule[]>('/api/v1/diff_rule/list', { migration_key }),
  create: (body: Omit<DiffRule, 'rule_id'> & { rule_id?: string }) =>
    http.post<DiffRule>('/api/v1/diff_rule/create', body),
  update: (body: DiffRule) => http.post<DiffRule>('/api/v1/diff_rule/update', body),
  updateEnable: (migration_key: string, rule_id: string, enable: boolean) =>
    http.post<DiffRule>('/api/v1/diff_rule/update_enable', { migration_key, rule_id, enable }),
  delete: (migration_key: string, rule_id: string) =>
    http.post<boolean>('/api/v1/diff_rule/delete', { migration_key, rule_id }),
};

export const diffRecordApi = {
  list: (params: {
    migration_key?: string;
    trace_id?: string;
    has_diff?: boolean;
    page?: number;
    page_size?: number;
  }) => http.get<PageData<DiffRecord>>('/api/v1/diff_record/list', params),
  detail: (id: number) => http.get<DiffRecord>('/api/v1/diff_record/detail', { id }),
  statistics: (params: { migration_key?: string; start_time?: string; end_time?: string }) =>
    http.get<DiffStatistics>('/api/v1/diff_record/statistics', params),
};

export const alertRuleApi = {
  list: (migration_key: string) => http.post<AlertRule[]>('/api/v1/alert-rules/list', { migration_key }),
  create: (body: Omit<AlertRule, 'rule_id'> & { rule_id?: string }) =>
    http.post<AlertRule>('/api/v1/alert-rules/create', body),
  update: (body: AlertRule) => http.post<AlertRule>('/api/v1/alert-rules/update', body),
  updateEnable: (migration_key: string, rule_id: string, enable: boolean) =>
    http.post<AlertRule>('/api/v1/alert-rules/update-enable', { migration_key, rule_id, enable }),
  delete: (migration_key: string, rule_id: string) =>
    http.post<boolean>('/api/v1/alert-rules/delete', { migration_key, rule_id }),
};

export const alertTemplateApi = {
  list: () => http.post<AlertTemplate[]>('/api/v1/alert-templates/list', {}),
  create: (body: AlertTemplate) => http.post<AlertTemplate>('/api/v1/alert-templates/create', body),
  update: (body: AlertTemplate) => http.post<AlertTemplate>('/api/v1/alert-templates/update', body),
};

export const sdkTokenApi = {
  list: () => http.get<SDKToken[]>('/api/v1/sdk_token/list'),
  create: (body: { name: string; description?: string; expires_at?: string | null }) =>
    http.post<SDKTokenCreateResult>('/api/v1/sdk_token/create', body),
  updateEnable: (token_id: string, enable: boolean) =>
    http.post<SDKToken>('/api/v1/sdk_token/update_enable', { token_id, enable }),
  delete: (token_id: string) =>
    http.post<boolean>('/api/v1/sdk_token/delete', { token_id }),
};
