import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  CopyOutlined,
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  ReloadOutlined,
  SearchOutlined,
} from '@ant-design/icons';
import {
  Button,
  Col,
  Empty,
  Form,
  Input,
  Modal,
  Popconfirm,
  Row,
  Select,
  Space,
  Table,
  Tooltip,
  message,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { taskApi } from '../api';
import PageHeader from '../components/PageHeader';
import { TaskStagePill } from '../components/StatusBadge';
import { COLORS, STAGE_STYLE } from '../theme';
import type { MigrationTask, MigrationTaskStatus } from '../types/migration';

const ALL_STAGES: MigrationTaskStatus[] = [1, 2, 3, 4, 5, 6, 7];

function StageMiniBar({ status }: { status: MigrationTaskStatus }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 3, marginTop: 4 }}>
      {ALL_STAGES.map((s) => (
        <span
          key={s}
          style={{
            height: 4,
            width: 16,
            borderRadius: 2,
            background: s <= status ? STAGE_STYLE[status].dotColor : '#E5E8EF',
            transition: 'background 0.2s',
          }}
        />
      ))}
      <span className="mg-num" style={{ fontSize: 11, color: '#86909C', marginLeft: 4 }}>
        {status}/7
      </span>
    </div>
  );
}

export default function MigrationTaskPage() {
  const [records, setRecords] = useState<MigrationTask[]>([]);
  const [allTasks, setAllTasks] = useState<MigrationTask[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [keyword, setKeyword] = useState('');
  const [searchInput, setSearchInput] = useState('');
  const [loading, setLoading] = useState(false);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<MigrationTask | null>(null);
  const [saving, setSaving] = useState(false);
  const [form] = Form.useForm();

  const loadData = useCallback(async (targetPage: number, targetPageSize: number, targetKey: string) => {
    setLoading(true);
    try {
      const [pageRes, allRes] = await Promise.all([
        taskApi.list({
          migration_key: targetKey || undefined,
          page: targetPage,
          page_size: targetPageSize,
        }),
        taskApi.listAll().catch(() => [] as MigrationTask[]),
      ]);
      setRecords(pageRes.records ?? []);
      setTotal(pageRes.total ?? 0);
      setAllTasks(allRes);
    } catch (err) {
      message.error((err as Error).message);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadData(page, pageSize, keyword);
  }, [loadData, page, pageSize, keyword]);

  const phaseStats = useMemo(() => {
    const src = allTasks.length > 0 ? allTasks : records;
    return {
      prepare: src.filter((t) => t.status === 1).length,
      validate: src.filter((t) => t.status === 2 || t.status === 3).length,
      golive: src.filter((t) => t.status === 4 || t.status === 5).length,
      decommission: src.filter((t) => t.status === 6 || t.status === 7).length,
    };
  }, [allTasks, records]);

  const openCreate = () => {
    setEditing(null);
    form.resetFields();
    form.setFieldsValue({ status: 1 });
    setModalOpen(true);
  };

  const openEdit = (row: MigrationTask) => {
    setEditing(row);
    form.setFieldsValue({
      migration_key: row.migration_key,
      status: row.status,
      description: row.description,
    });
    setModalOpen(true);
  };

  const handleSave = async () => {
    try {
      const values = await form.validateFields();
      setSaving(true);
      if (editing) {
        await taskApi.update({
          migration_key: editing.migration_key,
          status: values.status,
          description: values.description,
        });
        message.success('任务更新成功');
      } else {
        await taskApi.create({
          migration_key: values.migration_key.trim(),
          status: values.status,
          description: values.description,
        });
        message.success('任务创建成功');
      }
      setModalOpen(false);
      void loadData(page, pageSize, keyword);
    } catch (err) {
      if ((err as { errorFields?: unknown })?.errorFields) return;
      message.error((err as Error).message);
    } finally {
      setSaving(false);
    }
  };

  const columns: ColumnsType<MigrationTask> = [
    {
      title: 'Migration Key',
      dataIndex: 'migration_key',
      width: 240,
      render: (key: string) => (
        <Space size={6}>
          <span className="mg-code-chip">{key}</span>
          <Tooltip title="复制 Key">
            <Button
              type="text"
              size="small"
              icon={<CopyOutlined style={{ fontSize: 12, color: '#86909C' }} />}
              onClick={() => {
                void navigator.clipboard?.writeText(key);
                message.success('已复制 Migration Key');
              }}
            />
          </Tooltip>
        </Space>
      ),
    },
    {
      title: '当前切流阶段',
      dataIndex: 'status',
      width: 250,
      render: (status: MigrationTaskStatus, row) => (
        <div>
          <Select
            size="small"
            style={{ width: 224 }}
            value={status}
            optionLabelProp="label"
            onChange={async (val) => {
              try {
                await taskApi.updateStatus(row.migration_key, val as MigrationTaskStatus);
                message.success(`已切换至 L${val} · ${STAGE_STYLE[val as MigrationTaskStatus].shortTitle}`);
                void loadData(page, pageSize, keyword);
              } catch (err) {
                message.error((err as Error).message);
              }
            }}
            options={ALL_STAGES.map((s) => ({
              value: s,
              label: <TaskStagePill status={s} withTooltip={false} />,
              title: `${STAGE_STYLE[s].code}：${STAGE_STYLE[s].desc}`,
            }))}
            optionRender={(opt) => {
              const s = opt.value as MigrationTaskStatus;
              return (
                <div style={{ padding: '2px 0' }}>
                  <TaskStagePill status={s} showCode withTooltip={false} />
                  <div style={{ fontSize: 11.5, color: '#86909C', marginTop: 3 }}>
                    {STAGE_STYLE[s].desc}
                  </div>
                </div>
              );
            }}
          />
          <StageMiniBar status={status} />
        </div>
      ),
    },
    {
      title: '任务描述',
      dataIndex: 'description',
      ellipsis: true,
      render: (desc: string) => (
        <span style={{ color: desc ? '#4E5969' : '#C9CDD4' }}>{desc || '暂无描述'}</span>
      ),
    },
    {
      title: '更新时间',
      dataIndex: 'update_time',
      width: 175,
      render: (v: string) => <span className="mg-num" style={{ color: '#4E5969' }}>{v || '-'}</span>,
    },
    {
      title: '操作',
      width: 120,
      fixed: 'right',
      render: (_, row) => (
        <Space size={4}>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(row)}>
            编辑
          </Button>
          <Popconfirm
            title="确认删除迁移任务？"
            description={`将删除任务 ${row.migration_key}，请确认无在线流量依赖。`}
            okText="确认删除"
            okButtonProps={{ danger: true }}
            cancelText="取消"
            onConfirm={async () => {
              try {
                await taskApi.delete(row.migration_key);
                message.success('任务已删除');
                void loadData(page, pageSize, keyword);
              } catch (err) {
                message.error((err as Error).message);
              }
            }}
          >
            <Button type="link" size="small" danger icon={<DeleteOutlined />}>
              删除
            </Button>
          </Popconfirm>
        </Space>
      ),
    },
  ];

  const summaryCards = [
    { label: '待迁移 (L1)', value: phaseStats.prepare, color: '#86909C', bg: '#F2F3F5' },
    { label: '验证阶段 (L2-L3)', value: phaseStats.validate, color: COLORS.primary, bg: COLORS.primarySoft },
    { label: '切流阶段 (L4-L5)', value: phaseStats.golive, color: '#087F7D', bg: COLORS.cyanSoft },
    { label: '下线阶段 (L6-L7)', value: phaseStats.decommission, color: COLORS.success, bg: COLORS.successSoft },
  ];

  return (
    <div>
      <PageHeader
        title="迁移任务管理"
        subtitle="通过 7 个标准生命周期阶段安全推进新旧接口验证、切流与下线"
        badge={
          <span className="mg-pill mg-num" style={{ background: '#E8F3FF', color: COLORS.primary }}>
            共 {total} 个任务
          </span>
        }
        extra={
          <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
            新建迁移任务
          </Button>
        }
      />

      {/* Phase Summary Strip */}
      <Row gutter={[14, 14]} style={{ marginBottom: 16 }}>
        {summaryCards.map((item) => (
          <Col key={item.label} xs={12} md={6}>
            <div className="mg-card" style={{ padding: '14px 18px', display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
              <div>
                <div style={{ fontSize: 12.5, color: '#86909C', marginBottom: 4 }}>{item.label}</div>
                <div className="mg-num" style={{ fontSize: 22, fontWeight: 600, color: '#1D2129' }}>
                  {item.value}
                </div>
              </div>
              <span
                style={{
                  width: 10,
                  height: 10,
                  borderRadius: '50%',
                  background: item.color,
                  boxShadow: `0 0 0 5px ${item.bg}`,
                }}
              />
            </div>
          </Col>
        ))}
      </Row>

      {/* Main Table Card */}
      <div className="mg-card mg-table-card" style={{ overflow: 'hidden' }}>
        <div className="mg-toolbar">
          <Space size={10} wrap>
            <Input
              allowClear
              style={{ width: 280 }}
              prefix={<SearchOutlined style={{ color: '#86909C' }} />}
              placeholder="按 Migration Key 搜索..."
              value={searchInput}
              onChange={(e) => {
                setSearchInput(e.target.value);
                if (!e.target.value) {
                  setPage(1);
                  setKeyword('');
                }
              }}
              onPressEnter={() => {
                setPage(1);
                setKeyword(searchInput.trim());
              }}
            />
            <Button
              type="primary"
              ghost
              onClick={() => {
                setPage(1);
                setKeyword(searchInput.trim());
              }}
            >
              查询
            </Button>
          </Space>

          <Button
            icon={<ReloadOutlined />}
            loading={loading}
            onClick={() => void loadData(page, pageSize, keyword)}
          >
            刷新
          </Button>
        </div>

        <Table<MigrationTask>
          rowKey="migration_key"
          loading={loading}
          dataSource={records}
          columns={columns}
          scroll={{ x: 940 }}
          locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无迁移任务，点击右上角新建" /> }}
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

      <Modal
        title={editing ? `编辑迁移任务 · ${editing.migration_key}` : '新建迁移任务'}
        open={modalOpen}
        onCancel={() => setModalOpen(false)}
        onOk={handleSave}
        confirmLoading={saving}
        okText="保存"
        cancelText="取消"
        width={540}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item
            name="migration_key"
            label="Migration Key"
            rules={[{ required: true, message: '请输入唯一的 migration_key' }]}
            extra="建议使用 service.method 格式，如 order.query_detail"
          >
            <Input
              disabled={Boolean(editing)}
              placeholder="例如：user.profile.get"
              className="mg-mono"
            />
          </Form.Item>
          <Form.Item
            name="status"
            label="迁移阶段"
            rules={[{ required: true, message: '请选择迁移阶段' }]}
          >
            <Select
              options={ALL_STAGES.map((s) => ({
                value: s,
                label: `L${s} · ${STAGE_STYLE[s].shortTitle} (${STAGE_STYLE[s].code})`,
              }))}
              optionRender={(opt) => {
                const s = opt.value as MigrationTaskStatus;
                return (
                  <div style={{ padding: '2px 0' }}>
                    <TaskStagePill status={s} showCode withTooltip={false} />
                    <div style={{ fontSize: 11.5, color: '#86909C', marginTop: 3 }}>
                      {STAGE_STYLE[s].desc}
                    </div>
                  </div>
                );
              }}
            />
          </Form.Item>
          <Form.Item name="description" label="描述说明">
            <Input.TextArea rows={3} placeholder="填写该接口迁移的背景、负责人或注意事项" />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
