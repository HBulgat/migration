import React, { useCallback, useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { DiffEditor } from '@monaco-editor/react';
import {
  CopyOutlined,
  EyeOutlined,
  ReloadOutlined,
  SearchOutlined,
} from '@ant-design/icons';
import {
  Alert,
  Button,
  Drawer,
  Empty,
  Input,
  Segmented,
  Space,
  Table,
  Tooltip,
  message,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { diffRecordApi } from '../api';
import PageHeader from '../components/PageHeader';
import { DiffOpPill, DiffStatusPill } from '../components/StatusBadge';
import { COLORS } from '../theme';
import type { DiffItem, DiffRecord } from '../types/migration';

function prettyJSON(raw?: string) {
  if (!raw) return '';
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
}

function parseDiffItems(raw?: string): DiffItem[] {
  if (!raw) return [];
  try {
    const parsed = JSON.parse(raw);
    return Array.isArray(parsed) ? parsed : [];
  } catch {
    return [];
  }
}

type DiffFilter = 'all' | 'diff' | 'clean';

export default function DiffRecordPage() {
  const [searchParams] = useSearchParams();
  const [records, setRecords] = useState<DiffRecord[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(15);
  const [loading, setLoading] = useState(false);

  const [migrationKey, setMigrationKey] = useState(() => searchParams.get('migration_key') ?? '');
  const [traceId, setTraceId] = useState(() => searchParams.get('trace_id') ?? '');
  const [diffFilter, setDiffFilter] = useState<DiffFilter>('all');

  const [detail, setDetail] = useState<DiffRecord | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [sideBySide, setSideBySide] = useState(true);

  const loadData = useCallback(
    async (p: number, ps: number, key: string, tid: string, filter: DiffFilter) => {
      setLoading(true);
      try {
        const hasDiff = filter === 'diff' ? true : filter === 'clean' ? false : undefined;
        const res = await diffRecordApi.list({
          migration_key: key.trim() || undefined,
          trace_id: tid.trim() || undefined,
          has_diff: hasDiff,
          page: p,
          page_size: ps,
        });
        setRecords(res.records ?? []);
        setTotal(res.total ?? 0);
      } catch (err) {
        message.error((err as Error).message);
      } finally {
        setLoading(false);
      }
    },
    [],
  );

  useEffect(() => {
    void loadData(page, pageSize, migrationKey, traceId, diffFilter);
  }, [loadData, page, pageSize, diffFilter]);

  const openDetail = async (id: number) => {
    setDetailLoading(true);
    try {
      const full = await diffRecordApi.detail(id);
      setDetail(full);
    } catch (err) {
      message.error((err as Error).message);
    } finally {
      setDetailLoading(false);
    }
  };

  const columns: ColumnsType<DiffRecord> = [
    {
      title: 'ID',
      dataIndex: 'id',
      width: 80,
      render: (v: number) => <span className="mg-mono mg-num" style={{ color: '#86909C' }}>#{v}</span>,
    },
    {
      title: 'Migration Key',
      dataIndex: 'migration_key',
      width: 220,
      ellipsis: true,
      render: (v: string) => <span className="mg-code-chip">{v}</span>,
    },
    {
      title: 'Trace ID',
      dataIndex: 'trace_id',
      width: 195,
      ellipsis: true,
      render: (v: string) =>
        v ? (
          <Space size={4}>
            <span className="mg-mono" style={{ color: '#4E5969' }}>{v}</span>
            <Tooltip title="复制 Trace ID">
              <Button
                type="text"
                size="small"
                icon={<CopyOutlined style={{ fontSize: 12, color: '#86909C' }} />}
                onClick={(e) => {
                  e.stopPropagation();
                  void navigator.clipboard?.writeText(v);
                  message.success('已复制 Trace ID');
                }}
              />
            </Tooltip>
          </Space>
        ) : (
          <span style={{ color: '#C9CDD4' }}>-</span>
        ),
    },
    {
      title: '比对结果',
      dataIndex: 'has_diff',
      width: 115,
      render: (hasDiff: boolean) => <DiffStatusPill hasDiff={hasDiff} />,
    },
    {
      title: '耗时对比 (旧 → 新)',
      width: 175,
      render: (_, r) => {
        const faster = r.new_cost_time_ms <= r.old_cost_time_ms;
        return (
          <span className="mg-num" style={{ fontSize: 12.5 }}>
            <span style={{ color: '#86909C' }}>{r.old_cost_time_ms}ms</span>
            <span style={{ margin: '0 6px', color: '#C9CDD4' }}>→</span>
            <span style={{ color: faster ? COLORS.success : COLORS.warning, fontWeight: 500 }}>
              {r.new_cost_time_ms}ms
            </span>
          </span>
        );
      },
    },
    {
      title: '比对时间',
      dataIndex: 'create_time',
      width: 175,
      render: (v: string) => <span className="mg-num" style={{ color: '#4E5969' }}>{v}</span>,
    },
    {
      title: '操作',
      width: 105,
      fixed: 'right',
      render: (_, r) => (
        <Button
          type="link"
          size="small"
          icon={<EyeOutlined />}
          loading={detailLoading && detail?.id === r.id}
          onClick={() => void openDetail(r.id)}
        >
          检视 Diff
        </Button>
      ),
    },
  ];

  const diffItems = detail ? parseDiffItems(detail.diff_results) : [];

  return (
    <div>
      <PageHeader
        title="Diff 比对记录"
        subtitle="按任务、Trace ID 与差异状态检索比对明细，支持 Monaco 左右逐行高亮对比"
        badge={
          <span className="mg-pill mg-num" style={{ background: '#E8F3FF', color: COLORS.primary }}>
            共 {total} 条
          </span>
        }
      />

      <div className="mg-card mg-table-card" style={{ overflow: 'hidden' }}>
        <div className="mg-toolbar">
          <Space size={10} wrap>
            <Input
              allowClear
              style={{ width: 220 }}
              prefix={<SearchOutlined style={{ color: '#86909C' }} />}
              placeholder="Migration Key"
              value={migrationKey}
              onChange={(e) => setMigrationKey(e.target.value)}
              onPressEnter={() => {
                setPage(1);
                void loadData(1, pageSize, migrationKey, traceId, diffFilter);
              }}
            />
            <Input
              allowClear
              style={{ width: 210 }}
              placeholder="Trace ID"
              className="mg-mono"
              value={traceId}
              onChange={(e) => setTraceId(e.target.value)}
              onPressEnter={() => {
                setPage(1);
                void loadData(1, pageSize, migrationKey, traceId, diffFilter);
              }}
            />
            <Segmented
              value={diffFilter}
              onChange={(v) => {
                setPage(1);
                setDiffFilter(v as DiffFilter);
              }}
              options={[
                { label: '全部', value: 'all' },
                { label: '仅看有差异', value: 'diff' },
                { label: '仅看一致', value: 'clean' },
              ]}
            />
            <Button
              type="primary"
              ghost
              onClick={() => {
                setPage(1);
                void loadData(1, pageSize, migrationKey, traceId, diffFilter);
              }}
            >
              查询
            </Button>
          </Space>

          <Button
            icon={<ReloadOutlined />}
            loading={loading}
            onClick={() => void loadData(page, pageSize, migrationKey, traceId, diffFilter)}
          >
            刷新
          </Button>
        </div>

        <Table<DiffRecord>
          rowKey="id"
          loading={loading}
          dataSource={records}
          columns={columns}
          scroll={{ x: 960 }}
          locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无符合条件的比对记录" /> }}
          pagination={{
            current: page,
            pageSize,
            total,
            showSizeChanger: true,
            showTotal: (t) => `共 ${t} 条记录`,
            onChange: (p, ps) => {
              setPage(p);
              setPageSize(ps);
            },
          }}
        />
      </div>

      {/* Enterprise Diff Inspector Drawer */}
      <Drawer
        title={
          detail ? (
            <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
              <span className="mg-mono" style={{ color: '#86909C', fontSize: 13 }}>#{detail.id}</span>
              <span className="mg-code-chip" style={{ fontSize: 13 }}>{detail.migration_key}</span>
              <DiffStatusPill hasDiff={detail.has_diff} />
            </div>
          ) : (
            'Diff 详情'
          )
        }
        width={1080}
        open={Boolean(detail)}
        onClose={() => setDetail(null)}
        destroyOnClose
        styles={{ body: { background: '#F7F8FA', padding: 20 } }}
      >
        {detail && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
            {/* Metadata Grid */}
            <div
              className="mg-card"
              style={{
                padding: '14px 18px',
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))',
                gap: 14,
              }}
            >
              <div>
                <div style={{ fontSize: 11.5, color: '#86909C', marginBottom: 4 }}>Trace ID</div>
                <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                  <span className="mg-mono" style={{ fontSize: 12.5, color: '#1D2129', wordBreak: 'break-all' }}>
                    {detail.trace_id || '-'}
                  </span>
                  {detail.trace_id && (
                    <Button
                      type="text"
                      size="small"
                      icon={<CopyOutlined style={{ fontSize: 12 }} />}
                      onClick={() => {
                        void navigator.clipboard?.writeText(detail.trace_id);
                        message.success('已复制 Trace ID');
                      }}
                    />
                  )}
                </div>
              </div>
              <div>
                <div style={{ fontSize: 11.5, color: '#86909C', marginBottom: 4 }}>旧接口耗时</div>
                <div className="mg-num" style={{ fontSize: 16, fontWeight: 600, color: '#4E5969' }}>
                  {detail.old_cost_time_ms} <span style={{ fontSize: 12, fontWeight: 400 }}>ms</span>
                </div>
              </div>
              <div>
                <div style={{ fontSize: 11.5, color: '#86909C', marginBottom: 4 }}>新接口耗时</div>
                <div
                  className="mg-num"
                  style={{
                    fontSize: 16,
                    fontWeight: 600,
                    color: detail.new_cost_time_ms <= detail.old_cost_time_ms ? COLORS.success : COLORS.warning,
                  }}
                >
                  {detail.new_cost_time_ms} <span style={{ fontSize: 12, fontWeight: 400 }}>ms</span>
                </div>
              </div>
              <div>
                <div style={{ fontSize: 11.5, color: '#86909C', marginBottom: 4 }}>比对时间</div>
                <div className="mg-num" style={{ fontSize: 13, fontWeight: 500, color: '#1D2129' }}>
                  {detail.create_time}
                </div>
              </div>
            </div>

            {(detail.old_error_message || detail.new_error_message) && (
              <Alert
                type="error"
                showIcon
                message="接口调用异常信息"
                description={
                  <div className="mg-mono" style={{ fontSize: 12 }}>
                    {detail.old_error_message && <div>旧接口错误：{detail.old_error_message}</div>}
                    {detail.new_error_message && <div>新接口错误：{detail.new_error_message}</div>}
                  </div>
                }
              />
            )}

            {/* Diff Field Table */}
            <div className="mg-card mg-table-card" style={{ overflow: 'hidden' }}>
              <div className="mg-card-header" style={{ padding: '12px 18px' }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                  <span className="mg-card-title">差异字段明细</span>
                  <span
                    className="mg-pill mg-num"
                    style={{
                      background: diffItems.length > 0 ? COLORS.dangerSoft : COLORS.successSoft,
                      color: diffItems.length > 0 ? COLORS.danger : COLORS.success,
                      fontSize: 11.5,
                    }}
                  >
                    {diffItems.length} 项
                  </span>
                </div>
              </div>
              <Table<DiffItem>
                size="small"
                rowKey={(r, i) => `${r.field_path}-${i}`}
                pagination={false}
                dataSource={diffItems}
                locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="无字段差异" /> }}
                columns={[
                  {
                    title: '字段路径',
                    dataIndex: 'field_path',
                    width: 240,
                    render: (v: string) => <span className="mg-code-chip">{v}</span>,
                  },
                  {
                    title: '变更类型',
                    dataIndex: 'diff_type',
                    width: 110,
                    render: (v: string) => <DiffOpPill op={v} />,
                  },
                  {
                    title: '旧值 (Original)',
                    dataIndex: 'old_value',
                    ellipsis: true,
                    render: (v: string | null) => (
                      <span className="mg-mono" style={{ color: '#D92D20' }}>{v ?? 'null'}</span>
                    ),
                  },
                  {
                    title: '新值 (Modified)',
                    dataIndex: 'new_value',
                    ellipsis: true,
                    render: (v: string | null) => (
                      <span className="mg-mono" style={{ color: '#009A29' }}>{v ?? 'null'}</span>
                    ),
                  },
                ]}
              />
            </div>

            {/* Monaco Diff IDE Frame */}
            <div className="mg-ide-frame">
              <div className="mg-ide-header">
                <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                  <span style={{ fontWeight: 600, color: '#1D2129' }}>JSON 响应逐行对比</span>
                  <span style={{ color: '#86909C' }}>左：旧接口响应 / 右：新接口响应</span>
                </div>
                <Segmented
                  size="small"
                  value={sideBySide ? 'split' : 'inline'}
                  onChange={(v) => setSideBySide(v === 'split')}
                  options={[
                    { label: '左右分栏', value: 'split' },
                    { label: '行内对比', value: 'inline' },
                  ]}
                />
              </div>
              <DiffEditor
                height="440px"
                language="json"
                theme="vs-light"
                original={prettyJSON(detail.old_response)}
                modified={prettyJSON(detail.new_response)}
                options={{
                  readOnly: true,
                  renderSideBySide: sideBySide,
                  minimap: { enabled: false },
                  fontSize: 13,
                  scrollBeyondLastLine: false,
                  automaticLayout: true,
                }}
              />
            </div>
          </div>
        )}
      </Drawer>
    </div>
  );
}
