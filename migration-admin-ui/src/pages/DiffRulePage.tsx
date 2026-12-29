import React, { useEffect, useState } from 'react';
import {
  CopyOutlined,
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  ReloadOutlined,
} from '@ant-design/icons';
import {
  Button,
  Empty,
  Form,
  Input,
  InputNumber,
  Modal,
  Popconfirm,
  Select,
  Space,
  Switch,
  Table,
  Tag,
  Tooltip,
  Typography,
  message,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { diffRuleApi, taskApi } from '../api';
import CodeEditor from '../components/CodeEditor';
import PageHeader from '../components/PageHeader';
import { DiffRuleTypePill } from '../components/StatusBadge';
import TaskSelectorBar from '../components/TaskSelectorBar';
import type { DiffRule, DiffRuleType, MigrationTask } from '../types/migration';

const DIFF_RULE_META: Record<DiffRuleType, { label: string; placeholder: string; hint: string }> = {
  IGNORE: {
    label: 'IGNORE（忽略差异）',
    placeholder: '无需填写规则值',
    hint: '匹配到指定字段路径时直接忽略差异，不上报',
  },
  TOLERANCE: {
    label: 'TOLERANCE（数值容差）',
    placeholder: '例如：0.01（允许数值误差范围）',
    hint: '仅对 MODIFY 类型数值字段生效，差值在阈值内视为一致',
  },
  SCRIPT: {
    label: 'SCRIPT（CEL 沙箱表达式）',
    placeholder: '例如：oldValue != newValue && diffType == "MODIFY"',
    hint: '可用变量：oldValue, newValue, fieldPath, diffType（返回 true 表示上报差异）',
  },
  SORT: {
    label: 'SORT（数组排序预处理）',
    placeholder: '例如：id（按数组元素的 id 字段排序）',
    hint: '比对前对待比对数组按指定字段排序，避免无序列表误报',
  },
};

export default function DiffRulePage() {
  const [tasks, setTasks] = useState<MigrationTask[]>([]);
  const [selectedKey, setSelectedKey] = useState<string>('');
  const [rules, setRules] = useState<DiffRule[]>([]);
  const [loading, setLoading] = useState(false);

  const [editing, setEditing] = useState<DiffRule | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [form] = Form.useForm();
  const watchRuleType = (Form.useWatch('rule_type', form) as DiffRuleType | undefined) ?? 'IGNORE';

  const loadRules = async (key: string) => {
    if (!key) {
      setRules([]);
      return;
    }
    setLoading(true);
    try {
      setRules((await diffRuleApi.list(key)) ?? []);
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
        if (list.length > 0) {
          setSelectedKey(list[0].migration_key);
          void loadRules(list[0].migration_key);
        }
      })
      .catch((err) => message.error((err as Error).message));
  }, []);

  const openCreate = () => {
    setEditing(null);
    form.resetFields();
    form.setFieldsValue({ rule_type: 'IGNORE', field_path: '$.', weight: 10, enable: true });
    setModalOpen(true);
  };

  const openEdit = (r: DiffRule) => {
    setEditing(r);
    form.setFieldsValue({
      rule_type: r.rule_type,
      field_path: r.field_path,
      rule_value: r.rule_value,
      weight: r.weight,
      enable: r.enable,
    });
    setModalOpen(true);
  };

  const handleSave = async () => {
    try {
      const values = await form.validateFields();
      setSaving(true);
      if (editing) {
        await diffRuleApi.update({ ...editing, ...values });
      } else {
        await diffRuleApi.create({ migration_key: selectedKey, ...values });
      }
      message.success('Diff 规则保存成功');
      setModalOpen(false);
      void loadRules(selectedKey);
    } catch (err) {
      if ((err as { errorFields?: unknown })?.errorFields) return;
      message.error((err as Error).message);
    } finally {
      setSaving(false);
    }
  };

  const columns: ColumnsType<DiffRule> = [
    {
      title: 'Rule ID',
      dataIndex: 'rule_id',
      width: 200,
      render: (id: string) => (
        <Space size={4}>
          <span className="mg-mono" style={{ color: '#4E5969' }}>{id}</span>
          <Tooltip title="复制 Rule ID">
            <Button
              type="text"
              size="small"
              icon={<CopyOutlined style={{ fontSize: 12, color: '#86909C' }} />}
              onClick={() => {
                void navigator.clipboard?.writeText(id);
                message.success('已复制 Rule ID');
              }}
            />
          </Tooltip>
        </Space>
      ),
    },
    {
      title: '规则类型',
      dataIndex: 'rule_type',
      width: 185,
      render: (type: DiffRuleType) => <DiffRuleTypePill type={type} />,
    },
    {
      title: '字段路径',
      dataIndex: 'field_path',
      width: 210,
      ellipsis: true,
      render: (p: string) => <span className="mg-code-chip">{p}</span>,
    },
    {
      title: '规则值 / 表达式',
      dataIndex: 'rule_value',
      ellipsis: true,
      render: (v: string) =>
        v ? <span className="mg-mono" style={{ color: '#1D2129' }}>{v}</span> : <span style={{ color: '#C9CDD4' }}>-</span>,
    },
    {
      title: '权重',
      dataIndex: 'weight',
      width: 85,
      render: (w: number) => (
        <span
          className="mg-pill mg-num"
          style={{ background: '#F2F4F7', color: '#4E5969', fontSize: 12 }}
        >
          {w}
        </span>
      ),
    },
    {
      title: '启用',
      dataIndex: 'enable',
      width: 85,
      render: (checked: boolean, r) => (
        <Switch
          size="small"
          checked={checked}
          onChange={async (next) => {
            try {
              await diffRuleApi.updateEnable(r.migration_key, r.rule_id, next);
              message.success(next ? '已启用规则' : '已停用规则');
              void loadRules(selectedKey);
            } catch (err) {
              message.error((err as Error).message);
            }
          }}
        />
      ),
    },
    {
      title: '操作',
      width: 120,
      fixed: 'right',
      render: (_, r) => (
        <Space size={4}>
          <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(r)}>
            编辑
          </Button>
          <Popconfirm
            title="确认删除该 Diff 规则？"
            okText="删除"
            okButtonProps={{ danger: true }}
            cancelText="取消"
            onConfirm={async () => {
              try {
                await diffRuleApi.delete(r.migration_key, r.rule_id);
                message.success('已删除');
                void loadRules(selectedKey);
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

  const enabledCount = rules.filter((r) => r.enable).length;

  return (
    <div>
      <PageHeader
        title="Diff 规则管理"
        subtitle="自定义字段忽略、数值容差、数组排序与 CEL 沙箱表达式，按权重降序过滤噪音差异"
        extra={
          <Space>
            <Button
              icon={<ReloadOutlined />}
              loading={loading}
              disabled={!selectedKey}
              onClick={() => void loadRules(selectedKey)}
            >
              刷新
            </Button>
            <Button
              type="primary"
              icon={<PlusOutlined />}
              disabled={!selectedKey}
              onClick={openCreate}
            >
              新增 Diff 规则
            </Button>
          </Space>
        }
      />

      <TaskSelectorBar
        tasks={tasks}
        selectedKey={selectedKey}
        onChange={(val) => {
          setSelectedKey(val);
          void loadRules(val);
        }}
        totalCount={rules.length}
        enabledCount={enabledCount}
      />

      <div className="mg-card mg-table-card" style={{ overflow: 'hidden' }}>
        <Table<DiffRule>
          rowKey="rule_id"
          loading={loading}
          dataSource={rules}
          columns={columns}
          scroll={{ x: 960 }}
          pagination={false}
          locale={{
            emptyText: (
              <Empty
                image={Empty.PRESENTED_IMAGE_SIMPLE}
                description={selectedKey ? '当前任务暂无 Diff 规则' : '请先选择迁移任务'}
              />
            ),
          }}
        />
      </div>

      <Modal
        title={editing ? '编辑 Diff 规则' : '新增 Diff 规则'}
        open={modalOpen}
        onCancel={() => setModalOpen(false)}
        onOk={handleSave}
        confirmLoading={saving}
        okText="保存"
        cancelText="取消"
        width={640}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="rule_type" label="规则类型" rules={[{ required: true }]}>
            <Select
              options={(Object.keys(DIFF_RULE_META) as DiffRuleType[]).map((k) => ({
                value: k,
                label: DIFF_RULE_META[k].label,
              }))}
            />
          </Form.Item>
          <Form.Item
            name="field_path"
            label="字段路径"
            rules={[{ required: true, message: '请输入字段路径' }]}
            extra="支持 $.trace_id、$.meta.*、$.items[*].ts 或 * 全匹配"
          >
            <Input className="mg-mono" placeholder="如 $.trace_id、$.items[*].ts" />
          </Form.Item>
          {watchRuleType === 'SCRIPT' && (
            <div style={{ marginBottom: 8 }}>
              <Typography.Text type="secondary" style={{ fontSize: 12, marginRight: 8 }}>
                CEL 可用变量：
              </Typography.Text>
              {['oldValue', 'newValue', 'fieldPath', 'diffType'].map((v) => (
                <Tag
                  key={v}
                  style={{ cursor: 'pointer' }}
                  onClick={() => {
                    void navigator.clipboard?.writeText(v);
                    message.info(`已复制 ${v}`);
                  }}
                >
                  {v}
                </Tag>
              ))}
            </div>
          )}
          <Form.Item
            name="rule_value"
            label={watchRuleType === 'SCRIPT' ? 'CEL 沙箱表达式（Monaco 编辑器）' : '规则值'}
            extra={DIFF_RULE_META[watchRuleType]?.hint}
          >
            {watchRuleType === 'SCRIPT' ? (
              <CodeEditor language="javascript" height={180} />
            ) : (
              <Input
                className="mg-mono"
                disabled={watchRuleType === 'IGNORE'}
                placeholder={DIFF_RULE_META[watchRuleType]?.placeholder}
              />
            )}
          </Form.Item>
          <Space size={24}>
            <Form.Item name="weight" label="权重（降序生效）">
              <InputNumber precision={0} style={{ width: 140 }} />
            </Form.Item>
            <Form.Item name="enable" label="立即启用" valuePropName="checked">
              <Switch />
            </Form.Item>
          </Space>
        </Form>
      </Modal>
    </div>
  );
}
