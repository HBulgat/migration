export interface ApiResult<T> {
  code: number;
  message: string;
  data: T;
}

export interface PageData<T> {
  total: number;
  page: number;
  page_size: number;
  records: T[];
}

export type MigrationTaskStatus = 1 | 2 | 3 | 4 | 5 | 6 | 7;

export const TASK_STATUS_META: Record<
  MigrationTaskStatus,
  { label: string; color: string; desc: string }
> = {
  1: { label: 'OLD', color: 'default', desc: '仅调旧接口' },
  2: { label: 'VALIDATION_GRAY', color: 'processing', desc: '灰度验证（旧为主+新异步Diff）' },
  3: { label: 'VALIDATION_ALL', color: 'blue', desc: '全量验证（旧为主+新异步Diff）' },
  4: { label: 'GO_LIVE_GRAY', color: 'cyan', desc: '灰度切流（命中新/未命中旧+Diff）' },
  5: { label: 'GO_LIVE_ALL', color: 'geekblue', desc: '全量切流（新为主+旧异步Diff）' },
  6: { label: 'DECOMMISSIONING_GRAY', color: 'purple', desc: '灰度下线（命中仅新/未命中新+旧Diff）' },
  7: { label: 'DECOMMISSIONING_ALL', color: 'success', desc: '全量下线（仅调新接口）' },
};

export interface MigrationTask {
  migration_key: string;
  status: MigrationTaskStatus;
  description: string;
  create_time: string;
  update_time: string;
}

export type GrayRuleType = 'PERCENTAGE' | 'WHITELIST' | 'BLACKLIST' | 'EXPRESSION';

export interface GrayRule {
  rule_id: string;
  migration_key: string;
  rule_type: GrayRuleType;
  rule_value: string;
  enable: boolean;
  create_time?: string;
  update_time?: string;
}

export type DiffRuleType = 'IGNORE' | 'TOLERANCE' | 'SCRIPT' | 'SORT';

export interface DiffRule {
  rule_id: string;
  migration_key: string;
  rule_type: DiffRuleType;
  field_path: string;
  rule_value: string;
  enable: boolean;
  weight: number;
  create_time?: string;
  update_time?: string;
}

export interface DiffItem {
  field_path: string;
  old_value: string | null;
  new_value: string | null;
  diff_type: 'ADD' | 'REMOVE' | 'MODIFY';
}

export interface DiffRecord {
  id: number;
  migration_key: string;
  trace_id: string;
  old_response: string;
  new_response: string;
  diff_results: string;
  has_diff: boolean;
  diff_type: string;
  gray_param: string;
  old_cost_time_ms: number;
  new_cost_time_ms: number;
  total_cost_time_ms: number;
  create_time: string;
  old_success?: boolean | null;
  new_success?: boolean | null;
  old_error_message?: string;
  new_error_message?: string;
  migration_status?: number | null;
  gray_hit?: boolean | null;
  fallback_triggered?: boolean | null;
}

export interface DiffStatistics {
  total_count: number;
  diff_count: number;
  diff_rate: number;
  avg_old_cost_time_ms: number;
  avg_new_cost_time_ms: number;
  avg_total_cost_time_ms: number;
}

export type AlertChannel = 'FEISHU' | 'EMAIL';

export interface AlertRule {
  rule_id: string;
  migration_key: string;
  name: string;
  enable: boolean;
  channel: AlertChannel;
  template_key: string;
  receivers: string[];
  create_time?: string;
  update_time?: string;
}

export interface AlertTemplate {
  template_key: string;
  name: string;
  channel: AlertChannel;
  template: string;
  create_time?: string;
  update_time?: string;
}

export interface LoginResponse {
  token: string;
  username: string;
  display_name: string;
}

export interface SDKToken {
  token_id: string;
  name: string;
  description: string;
  token_prefix: string;
  enable: boolean;
  expires_at?: string | null;
  create_time?: string;
  update_time?: string;
}

export interface SDKTokenCreateResult {
  token: SDKToken;
  plain_token: string;
}
