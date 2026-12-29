import React, { useEffect, useMemo, useState } from 'react';
import {
  ArrowRightOutlined,
  CheckCircleOutlined,
  ClockCircleOutlined,
  DiffOutlined,
  ReloadOutlined,
  SwapOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import { Button, Col, Empty, Progress, Row, Select, Space, Spin, Table, Tooltip, message } from 'antd';
import { useNavigate } from 'react-router-dom';
import {
  Bar,
  BarChart,
  CartesianGrid,
  ComposedChart,
  Legend,
  Line,
  LineChart,
  ResponsiveContainer,
  Tooltip as RechartsTooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { diffRecordApi, taskApi } from '../api';
import PageHeader from '../components/PageHeader';
import { DiffOpPill, TaskStagePill } from '../components/StatusBadge';
import { COLORS, STAGE_STYLE } from '../theme';
import type {
  DiffRecord,
  DiffStatistics,
  MigrationTask,
  MigrationTaskStatus,
} from '../types/migration';

interface TaskMetricRow {
  migration_key: string;
  total_count: number;
  diff_count: number;
  clean_count: number;
  consistency_rate: number;
  avg_old_ms: number;
  avg_new_ms: number;
}

interface TimeBucketRow {
  time: string;
  total_count: number;
  clean_count: number;
  diff_count: number;
  consistency_rate: number;
  avg_old_ms: number;
  avg_new_ms: number;
}

function buildTimeSeries(records: DiffRecord[]): TimeBucketRow[] {
  if (!records || records.length === 0) return [];
  const buckets = new Map<
    string,
    { sortKey: number; clean: number; diff: number; sumOld: number; sumNew: number }
  >();

  for (const r of records) {
    const dt = new Date(r.create_time);
    if (Number.isNaN(dt.getTime())) continue;
    // Bucket by minute: MM-DD HH:mm
    const mm = String(dt.getMonth() + 1).padStart(2, '0');
    const dd = String(dt.getDate()).padStart(2, '0');
    const hh = String(dt.getHours()).padStart(2, '0');
    const mi = String(dt.getMinutes()).padStart(2, '0');
    const label = `${mm}-${dd} ${hh}:${mi}`;
    const minuteEpoch = Math.floor(dt.getTime() / 60000);

    const cur = buckets.get(label) ?? { sortKey: minuteEpoch, clean: 0, diff: 0, sumOld: 0, sumNew: 0 };
    if (r.has_diff) {
      cur.diff += 1;
    } else {
      cur.clean += 1;
    }
    cur.sumOld += r.old_cost_time_ms ?? 0;
    cur.sumNew += r.new_cost_time_ms ?? 0;
    buckets.set(label, cur);
  }

  return Array.from(buckets.entries())
    .sort((a, b) => a[1].sortKey - b[1].sortKey)
    .map(([time, b]) => {
      const total = b.clean + b.diff;
      return {
        time,
        total_count: total,
        clean_count: b.clean,
        diff_count: b.diff,
        consistency_rate: total > 0 ? Number(((b.clean / total) * 100).toFixed(1)) : 100,
        avg_old_ms: total > 0 ? Number((b.sumOld / total).toFixed(1)) : 0,
        avg_new_ms: total > 0 ? Number((b.sumNew / total).toFixed(1)) : 0,
      };
    });
}

const ALL_STAGES: MigrationTaskStatus[] = [1, 2, 3, 4, 5, 6, 7];

export default function DiffDashboardPage() {
  const navigate = useNavigate();
  const [tasks, setTasks] = useState<MigrationTask[]>([]);
  const [selectedKey, setSelectedKey] = useState<string>('');
  const [loading, setLoading] = useState(false);
  const [stats, setStats] = useState<DiffStatistics>({
    total_count: 0,
    diff_count: 0,
    diff_rate: 0,
    avg_old_cost_time_ms: 0,
    avg_new_cost_time_ms: 0,
    avg_total_cost_time_ms: 0,
  });
  const [taskMetrics, setTaskMetrics] = useState<TaskMetricRow[]>([]);
  const [timeSeries, setTimeSeries] = useState<TimeBucketRow[]>([]);
  const [recentDiffs, setRecentDiffs] = useState<DiffRecord[]>([]);

  const loadOverview = async (key: string, allTasks: MigrationTask[]) => {
    setLoading(true);
    try {
      const [summary, recent, taskHistory] = await Promise.all([
        diffRecordApi.statistics({ migration_key: key || undefined }),
        diffRecordApi.list({
          migration_key: key || undefined,
          has_diff: true,
          page: 1,
          page_size: 8,
        }),
        key
          ? diffRecordApi.list({ migration_key: key, page: 1, page_size: 200 })
          : Promise.resolve(null),
      ]);
      setStats(summary);
      setRecentDiffs(recent.records ?? []);
      setTimeSeries(taskHistory ? buildTimeSeries(taskHistory.records ?? []) : []);

      if (!key && allTasks.length > 0) {
        const perTask = await Promise.all(
          allTasks.map(async (t) => {
            const s = await diffRecordApi.statistics({ migration_key: t.migration_key });
            const clean = Math.max(0, s.total_count - s.diff_count);
            return {
              migration_key: t.migration_key,
              total_count: s.total_count,
              diff_count: s.diff_count,
              clean_count: clean,
              consistency_rate: s.total_count > 0 ? Number(((clean / s.total_count) * 100).toFixed(1)) : 100,
              avg_old_ms: Number(s.avg_old_cost_time_ms.toFixed(1)),
              avg_new_ms: Number(s.avg_new_cost_time_ms.toFixed(1)),
            };
          }),
        );
        setTaskMetrics(perTask);
      } else if (!key) {
        setTaskMetrics([]);
      }
    } catch (err) {
      message.error((err as Error).message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    taskApi
      .listAll()
      .then((list) => {
        setTasks(list);
        void loadOverview('', list);
      })
      .catch((err) => message.error((err as Error).message));
  }, []);

  const activeTask = tasks.find((t) => t.migration_key === selectedKey);

  const stageCounts = useMemo(() => {
    const map: Record<number, number> = { 1: 0, 2: 0, 3: 0, 4: 0, 5: 0, 6: 0, 7: 0 };
    for (const t of tasks) {
      map[t.status] = (map[t.status] ?? 0) + 1;
    }
    return map;
  }, [tasks]);

  const consistencyRate =
    stats.total_count > 0 ? Number(((1 - stats.diff_rate) * 100).toFixed(2)) : 100;

  const latencyDeltaPct =
    stats.avg_old_cost_time_ms > 0
      ? Number(
          (((stats.avg_new_cost_time_ms - stats.avg_old_cost_time_ms) / stats.avg_old_cost_time_ms) * 100).toFixed(1),
        )
      : 0;

  return (
    <div>
      <PageHeader
        title="统计大盘"
        subtitle="实时观测各迁移任务比对流量、数据一致率与新旧接口性能收益"
        extra={
          <Space size={10}>
            <Select
              allowClear
              showSearch
              optionFilterProp="label"
              style={{ width: 250 }}
              placeholder="全部迁移任务"
              value={selectedKey || undefined}
              options={tasks.map((t) => ({ label: t.migration_key, value: t.migration_key }))}
              onChange={(val) => {
                const next = val ?? '';
                setSelectedKey(next);
                void loadOverview(next, tasks);
              }}
            />
            <Button
              icon={<ReloadOutlined />}
              loading={loading}
              onClick={() => void loadOverview(selectedKey, tasks)}
            >
              刷新
            </Button>
            <Button type="primary" icon={<SwapOutlined />} onClick={() => navigate('/tasks')}>
              管理迁移任务
            </Button>
          </Space>
        }
      />

      <Spin spinning={loading}>
        {/* KPI Row */}
        <Row gutter={[16, 16]}>
          <Col xs={24} sm={12} xl={6}>
            <div className="mg-kpi-card">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                <span className="mg-kpi-label">比对总请求数</span>
                <span className="mg-kpi-icon" style={{ background: COLORS.primarySoft, color: COLORS.primary }}>
                  <DiffOutlined />
                </span>
              </div>
              <div className="mg-kpi-value" style={{ margin: '10px 0 8px' }}>
                {stats.total_count.toLocaleString()}
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 12, color: '#86909C' }}>
                <span>活跃迁移任务</span>
                <span className="mg-num" style={{ color: '#1D2129', fontWeight: 500 }}>
                  {tasks.length} 个
                </span>
              </div>
            </div>
          </Col>

          <Col xs={24} sm={12} xl={6}>
            <div className="mg-kpi-card">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                <span className="mg-kpi-label">数据一致率</span>
                <span
                  className="mg-kpi-icon"
                  style={{
                    background: consistencyRate >= 99 ? COLORS.successSoft : COLORS.warningSoft,
                    color: consistencyRate >= 99 ? COLORS.success : COLORS.warning,
                  }}
                >
                  <CheckCircleOutlined />
                </span>
              </div>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8, margin: '10px 0 6px' }}>
                <span className="mg-kpi-value">{consistencyRate}%</span>
                <span
                  className="mg-pill mg-num"
                  style={{
                    backgroundColor: stats.diff_count > 0 ? COLORS.dangerSoft : COLORS.successSoft,
                    color: stats.diff_count > 0 ? COLORS.danger : COLORS.success,
                    fontSize: 11.5,
                  }}
                >
                  {stats.diff_count} 差异
                </span>
              </div>
              <Progress
                percent={consistencyRate}
                showInfo={false}
                size="small"
                strokeColor={consistencyRate >= 99 ? COLORS.success : COLORS.warning}
                trailColor="#EEF0F4"
              />
            </div>
          </Col>

          <Col xs={24} sm={12} xl={6}>
            <div className="mg-kpi-card">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                <span className="mg-kpi-label">新接口平均耗时</span>
                <span className="mg-kpi-icon" style={{ background: COLORS.cyanSoft, color: '#087F7D' }}>
                  <ThunderboltOutlined />
                </span>
              </div>
              <div style={{ display: 'flex', alignItems: 'baseline', gap: 8, margin: '10px 0 8px' }}>
                <span className="mg-kpi-value">
                  {Number(stats.avg_new_cost_time_ms.toFixed(1))}
                  <span style={{ fontSize: 14, fontWeight: 500, color: '#86909C', marginLeft: 3 }}>ms</span>
                </span>
                {stats.avg_old_cost_time_ms > 0 && (
                  <span
                    className="mg-pill mg-num"
                    style={{
                      backgroundColor: latencyDeltaPct <= 0 ? COLORS.successSoft : COLORS.warningSoft,
                      color: latencyDeltaPct <= 0 ? COLORS.success : COLORS.warning,
                      fontSize: 11.5,
                    }}
                  >
                    {latencyDeltaPct <= 0 ? `${latencyDeltaPct}%` : `+${latencyDeltaPct}%`}
                  </span>
                )}
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between', fontSize: 12, color: '#86909C' }}>
                <span>旧接口均耗时</span>
                <span className="mg-num" style={{ color: '#4E5969', fontWeight: 500 }}>
                  {Number(stats.avg_old_cost_time_ms.toFixed(1))} ms
                </span>
              </div>
            </div>
          </Col>

          <Col xs={24} sm={12} xl={6}>
            <div className="mg-kpi-card">
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
                <span className="mg-kpi-label">双跑平均总耗时</span>
                <span className="mg-kpi-icon" style={{ background: COLORS.purpleSoft, color: COLORS.purple }}>
                  <ClockCircleOutlined />
                </span>
              </div>
              <div className="mg-kpi-value" style={{ margin: '10px 0 8px' }}>
                {Number(stats.avg_total_cost_time_ms.toFixed(1))}
                <span style={{ fontSize: 14, fontWeight: 500, color: '#86909C', marginLeft: 3 }}>ms</span>
              </div>
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', fontSize: 12, color: '#86909C' }}>
                <span>当前范围</span>
                <span className="mg-mono" style={{ color: '#1D2129', maxWidth: 150, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  {selectedKey || '全部任务'}
                </span>
              </div>
            </div>
          </Col>
        </Row>

        {/* 7-Stage Pipeline */}
        <div className="mg-card" style={{ marginTop: 16 }}>
          <div className="mg-card-header">
            <div>
              <div className="mg-card-title">
                {activeTask ? `切流进度 · ${activeTask.migration_key}` : '7 阶段渐进切流全景'}
              </div>
              <div className="mg-card-subtitle">
                {activeTask
                  ? STAGE_STYLE[activeTask.status].desc
                  : '展示当前所有迁移任务在 7 个标准生命周期阶段的分布情况'}
              </div>
            </div>
            {activeTask ? (
              <TaskStagePill status={activeTask.status} showCode />
            ) : (
              <Button size="small" type="link" onClick={() => navigate('/tasks')}>
                前往切流管理 <ArrowRightOutlined />
              </Button>
            )}
          </div>
          <div className="mg-card-body">
            <div className="mg-pipeline">
              {ALL_STAGES.map((stage) => {
                const st = STAGE_STYLE[stage];
                const isActive = activeTask ? activeTask.status === stage : false;
                const isPassed = activeTask ? stage < activeTask.status : false;
                const count = stageCounts[stage] ?? 0;

                return (
                  <Tooltip key={stage} title={`${st.code}：${st.desc}`}>
                    <div
                      className={`mg-stage-node ${isActive ? 'is-active' : isPassed ? 'is-passed' : ''}`}
                    >
                      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 6 }}>
                        <span
                          className="mg-mono"
                          style={{
                            fontSize: 11,
                            fontWeight: 600,
                            padding: '1px 6px',
                            borderRadius: 4,
                            background: isActive ? COLORS.primary : st.bgColor,
                            color: isActive ? '#FFFFFF' : st.textColor,
                          }}
                        >
                          L{stage}
                        </span>
                        {!activeTask && (
                          <span
                            className="mg-num"
                            style={{
                              fontSize: 12,
                              fontWeight: 600,
                              color: count > 0 ? '#1D2129' : '#C9CDD4',
                            }}
                          >
                            {count} 任务
                          </span>
                        )}
                        {isActive && (
                          <span
                            style={{
                              fontSize: 11,
                              fontWeight: 600,
                              color: COLORS.primary,
                            }}
                          >
                            当前
                          </span>
                        )}
                      </div>
                      <div style={{ fontSize: 13, fontWeight: 600, color: '#1D2129' }}>{st.shortTitle}</div>
                      <div
                        className="mg-mono"
                        style={{
                          fontSize: 10.5,
                          color: '#86909C',
                          marginTop: 2,
                          overflow: 'hidden',
                          textOverflow: 'ellipsis',
                          whiteSpace: 'nowrap',
                        }}
                      >
                        {st.code}
                      </div>
                    </div>
                  </Tooltip>
                );
              })}
            </div>
          </div>
        </div>

        {/* Charts Row */}
        <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
          <Col xs={24} lg={12}>
            <div className="mg-card">
              <div className="mg-card-header">
                <div>
                  <div className="mg-card-title">
                    {selectedKey ? `比对量与一致率趋势 · ${selectedKey}` : '各任务比对量与一致率分布'}
                  </div>
                  <div className="mg-card-subtitle">
                    {selectedKey
                      ? '按时间维度观测一致/差异请求量（左轴）与 Diff 一致率（右轴）'
                      : '按任务对比一致/差异请求量（左轴）与 Diff 一致率（右轴）'}
                  </div>
                </div>
              </div>
              <div className="mg-card-body" style={{ paddingTop: 14 }}>
                {(selectedKey ? timeSeries.length === 0 : taskMetrics.length === 0) ? (
                  <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无统计数据" style={{ padding: '44px 0' }} />
                ) : (
                  <ResponsiveContainer width="100%" height={270}>
                    <ComposedChart
                      data={(selectedKey ? timeSeries : taskMetrics) as unknown as Record<string, unknown>[]}
                      margin={{ top: 8, right: 8, left: -12, bottom: 4 }}
                      maxBarSize={32}
                    >
                      <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="#EEF0F4" />
                      <XAxis
                        dataKey={selectedKey ? 'time' : 'migration_key'}
                        tick={{ fontSize: 12, fill: '#4E5969' }}
                        axisLine={{ stroke: '#E5E8EF' }}
                        tickLine={false}
                      />
                      <YAxis
                        yAxisId="left"
                        allowDecimals={false}
                        tick={{ fontSize: 12, fill: '#86909C' }}
                        axisLine={false}
                        tickLine={false}
                      />
                      <YAxis
                        yAxisId="right"
                        orientation="right"
                        domain={[0, 100]}
                        unit="%"
                        tick={{ fontSize: 12, fill: '#165DFF' }}
                        axisLine={false}
                        tickLine={false}
                      />
                      <RechartsTooltip
                        contentStyle={{
                          background: '#0F172A',
                          border: 'none',
                          borderRadius: 8,
                          color: '#F8FAFC',
                          fontSize: 12,
                          boxShadow: '0 8px 20px rgba(15, 23, 42, 0.2)',
                        }}
                        itemStyle={{ color: '#E2E8F0' }}
                        cursor={{ fill: 'rgba(22, 93, 255, 0.05)' }}
                      />
                      <Legend iconType="circle" wrapperStyle={{ fontSize: 12, paddingTop: 8 }} />
                      <Bar yAxisId="left" dataKey="clean_count" name="一致次数" stackId="a" fill="#00B42A" radius={[0, 0, 4, 4]} />
                      <Bar yAxisId="left" dataKey="diff_count" name="差异次数" stackId="a" fill="#F53F3F" radius={[4, 4, 0, 0]} />
                      <Line
                        yAxisId="right"
                        type="monotone"
                        dataKey="consistency_rate"
                        name="Diff 一致率 (%)"
                        stroke="#165DFF"
                        strokeWidth={2.2}
                        dot={{ r: 3.5, fill: '#165DFF' }}
                        activeDot={{ r: 5 }}
                      />
                    </ComposedChart>
                  </ResponsiveContainer>
                )}
              </div>
            </div>
          </Col>

          <Col xs={24} lg={12}>
            <div className="mg-card">
              <div className="mg-card-header">
                <div>
                  <div className="mg-card-title">
                    {selectedKey ? `新旧接口耗时趋势 (ms) · ${selectedKey}` : '新旧接口平均耗时对比 (ms)'}
                  </div>
                  <div className="mg-card-subtitle">
                    {selectedKey
                      ? '按时间维度跟踪迁移前后接口 RT 性能变化'
                      : '直观对比迁移前后接口 RT 性能收益'}
                  </div>
                </div>
              </div>
              <div className="mg-card-body" style={{ paddingTop: 14 }}>
                {(selectedKey ? timeSeries.length === 0 : taskMetrics.length === 0) ? (
                  <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无耗时数据" style={{ padding: '44px 0' }} />
                ) : selectedKey ? (
                  <ResponsiveContainer width="100%" height={270}>
                    <LineChart data={timeSeries} margin={{ top: 8, right: 12, left: -12, bottom: 4 }}>
                      <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="#EEF0F4" />
                      <XAxis dataKey="time" tick={{ fontSize: 12, fill: '#4E5969' }} axisLine={{ stroke: '#E5E8EF' }} tickLine={false} />
                      <YAxis tick={{ fontSize: 12, fill: '#86909C' }} axisLine={false} tickLine={false} />
                      <RechartsTooltip
                        contentStyle={{
                          background: '#0F172A',
                          border: 'none',
                          borderRadius: 8,
                          color: '#F8FAFC',
                          fontSize: 12,
                          boxShadow: '0 8px 20px rgba(15, 23, 42, 0.2)',
                        }}
                        itemStyle={{ color: '#E2E8F0' }}
                      />
                      <Legend iconType="circle" wrapperStyle={{ fontSize: 12, paddingTop: 8 }} />
                      <Line type="monotone" dataKey="avg_old_ms" name="旧接口 (ms)" stroke="#94A3B8" strokeWidth={2} dot={{ r: 3 }} />
                      <Line type="monotone" dataKey="avg_new_ms" name="新接口 (ms)" stroke="#165DFF" strokeWidth={2.2} dot={{ r: 3.5 }} />
                    </LineChart>
                  </ResponsiveContainer>
                ) : (
                  <ResponsiveContainer width="100%" height={270}>
                    <BarChart data={taskMetrics} margin={{ top: 8, right: 12, left: -12, bottom: 4 }} maxBarSize={24}>
                      <CartesianGrid strokeDasharray="3 3" vertical={false} stroke="#EEF0F4" />
                      <XAxis dataKey="migration_key" tick={{ fontSize: 12, fill: '#4E5969' }} axisLine={{ stroke: '#E5E8EF' }} tickLine={false} />
                      <YAxis tick={{ fontSize: 12, fill: '#86909C' }} axisLine={false} tickLine={false} />
                      <RechartsTooltip
                        contentStyle={{
                          background: '#0F172A',
                          border: 'none',
                          borderRadius: 8,
                          color: '#F8FAFC',
                          fontSize: 12,
                          boxShadow: '0 8px 20px rgba(15, 23, 42, 0.2)',
                        }}
                        itemStyle={{ color: '#E2E8F0' }}
                        cursor={{ fill: 'rgba(22, 93, 255, 0.05)' }}
                      />
                      <Legend iconType="circle" wrapperStyle={{ fontSize: 12, paddingTop: 8 }} />
                      <Bar dataKey="avg_old_ms" name="旧接口 (ms)" fill="#94A3B8" radius={[4, 4, 0, 0]} />
                      <Bar dataKey="avg_new_ms" name="新接口 (ms)" fill="#165DFF" radius={[4, 4, 0, 0]} />
                    </BarChart>
                  </ResponsiveContainer>
                )}
              </div>
            </div>
          </Col>
        </Row>

        {/* Recent Diffs Table */}
        <div className="mg-card mg-table-card" style={{ marginTop: 16, overflow: 'hidden' }}>
          <div className="mg-card-header">
            <div>
              <div className="mg-card-title">最新差异记录速览</div>
              <div className="mg-card-subtitle">最近 8 条存在字段差异的比对记录</div>
            </div>
            <Button type="link" size="small" onClick={() => navigate('/diff-records')}>
              进入 Diff 明细页 <ArrowRightOutlined />
            </Button>
          </div>
          <Table<DiffRecord>
            size="middle"
            rowKey="id"
            pagination={false}
            dataSource={recentDiffs}
            locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无差异记录，数据完全一致" /> }}
            columns={[
              {
                title: 'ID',
                dataIndex: 'id',
                width: 80,
                render: (v) => <span className="mg-mono mg-num" style={{ color: '#86909C' }}>#{v}</span>,
              },
              {
                title: 'Migration Key',
                dataIndex: 'migration_key',
                width: 220,
                render: (v) => <span className="mg-code-chip">{v}</span>,
              },
              {
                title: 'Trace ID',
                dataIndex: 'trace_id',
                width: 190,
                ellipsis: true,
                render: (v) => <span className="mg-mono" style={{ color: '#4E5969' }}>{v || '-'}</span>,
              },
              {
                title: '差异类型',
                dataIndex: 'diff_type',
                width: 120,
                render: (v) => <DiffOpPill op={v || 'DIFF'} />,
              },
              {
                title: '耗时对比 (旧 → 新)',
                width: 170,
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
                width: 180,
                render: (v) => <span className="mg-num" style={{ color: '#4E5969' }}>{v}</span>,
              },
            ]}
          />
        </div>
      </Spin>
    </div>
  );
}
