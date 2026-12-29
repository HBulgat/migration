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
  InputNumber,
  Modal,
  Popconfirm,
  Select,
  Space,
  Switch,
  Table,
  Tooltip,
  message,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { grayRuleApi, taskApi } from '../api';
import CodeEditor from '../components/CodeEditor';
import PageHeader from '../components/PageHeader';
import { GrayRuleTypePill } from '../components/StatusBadge';
import TaskSelectorBar from '../components/TaskSelectorBar';
import type { GrayRule, GrayRuleType, MigrationTask } from '../types/migration';

const RULE_TYPE_META: Record<GrayRuleType, { label: string; placeholder: string; hint: string }> = {
  PERCENTAGE: {
    label: 'PERCENTAGE（百分比 0-100）',
    placeholder: '例如：20（表示 20% 流量命中灰度）',
    hint: '填写 0 到 100 之间的整数，基于用户标识哈希分流',
  },
  WHITELIST: {
    label: 'WHITELIST（白名单 JSON 数组）',
    placeholder: '例如：["user_1001", "user_1002"]',
    hint: '命中的用户将优先进入灰度链路，格式为 JSON 字符串数组',
  },
  BLACKLIST: {
    label: 'BLACKLIST（黑名单 JSON 数组）',
    placeholder: '例如：["vip_001", "test_999"]',
    hint: '命中的用户将被排除出灰度链路，格式为 JSON 字符串数组',
  },
  EXPRESSION: {
    label: 'EXPRESSION（JMESPath 表达式）',
    placeholder: '例如：region == `cn` && tier == `pro`',
    hint: '使用 JMESPath 对上下文参数进行条件匹配',
  },
};

export default function GrayRulePage() {
  const [tasks, setTasks] = useState<MigrationTask[]>([]);
  const [selectedKey, setSelectedKey] = useState<string>('');
  const [rules, setRules] = useState<GrayRule[]>([]);
  const [loading, setLoading] = useState(false);

  const [editing, setEditing] = useState<GrayRule | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [form] = Form.useForm();
  const watchRuleType = (Form.useWatch('rule_type', form) as GrayRuleType | undefined) ?? 'PERCENTAGE';

  const loadRules = async (key: string) => {
    if (!key) {
      setRules([]);
      return;
    }
    setLoading(true);
    try {
      setRules((await grayRuleApi.list(key)) ?? []);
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
    form.setFieldsValue({ rule_type: 'PERCENTAGE', enable: true });
    setModalOpen(true);
  };

  const openEdit = (r: GrayRule) => {
    setEditing(r);
    form.setFieldsValue({
      rule_type: r.rule_type,
      rule_value: r.rule_value,
      enable: r.enable,
    });
    setModalOpen(true);
  };

  const handleSave = async () => {
    try {
      const values = await form.validateFields();
      const ruleValue = String(values.rule_value ?? '').trim();
      if (values.rule_type === 'WHITELIST' || values.rule_type === 'BLACKLIST') {
        try {
          const parsed = JSON.parse(ruleValue);
          if (!Array.isArray(parsed)) {
            message.error('白名单/黑名单必须是合法的 JSON 数组，如 ["u1", "u2"]');
            return;
          }
        } catch {
          message.error('规则值不是合法的 JSON 格式');
          return;
        }
      }
      setSaving(true);
      const payload = { ...values, rule_value: ruleValue };
      if (editing) {
        await grayRuleApi.update({ ...editing, ...payload });
      } else {
        await grayRuleApi.create({ migration_key: selectedKey, ...payload });
      }
      message.success('灰度规则保存成功');
      setModalOpen(false);
      void loadRules(selectedKey);
    } catch (err) {
      if ((err as { errorFields?: unknown })?.errorFields) return;
      message.error((err as Error).message);
    } finally {
      setSaving(false);
    }
  };

  const columns: ColumnsType<GrayRule> = [
    {
      title: 'Rule ID',
      dataIndex: 'rule_id',
      width: 220,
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
      width: 190,
      render: (type: GrayRuleType) => <GrayRuleTypePill type={type} />,
    },
    {
      title: '规则值',
      dataIndex: 'rule_value',
      ellipsis: true,
      render: (val: string) => <span className="mg-code-chip">{val}</span>,
    },
    {
      title: '启用状态',
      dataIndex: 'enable',
      width: 100,
      render: (checked: boolean, r) => (
        <Switch
          size="small"
          checked={checked}
          onChange={async (next) => {
            try {
              await grayRuleApi.updateEnable(r.migration_key, r.rule_id, next);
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
            title="确认删除该灰度规则？"
            okText="删除"
            okButtonProps={{ danger: true }}
            cancelText="取消"
            onConfirm={async () => {
              try {
                await grayRuleApi.delete(r.migration_key, r.rule_id);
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
        title="灰度规则管理"
        subtitle="配置百分比放量、白黑名单与表达式规则，精准控制灰度流量命中范围"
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
              新增灰度规则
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
        <Table<GrayRule>
          rowKey="rule_id"
          loading={loading}
          dataSource={rules}
          columns={columns}
          scroll={{ x: 820 }}
          pagination={false}
          locale={{
            emptyText: (
              <Empty
                image={Empty.PRESENTED_IMAGE_SIMPLE}
                description={selectedKey ? '当前任务暂无灰度规则' : '请先选择迁移任务'}
              />
            ),
          }}
        />
      </div>

      <Modal
        title={editing ? '编辑灰度规则' : '新增灰度规则'}
        open={modalOpen}
        onCancel={() => setModalOpen(false)}
        onOk={handleSave}
        confirmLoading={saving}
        okText="保存"
        cancelText="取消"
        width={620}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="rule_type" label="规则类型" rules={[{ required: true }]}>
            <Select
              options={(Object.keys(RULE_TYPE_META) as GrayRuleType[]).map((k) => ({
                value: k,
                label: RULE_TYPE_META[k].label,
              }))}
            />
          </Form.Item>
          <Form.Item
            name="rule_value"
            label={
              watchRuleType === 'PERCENTAGE'
                ? '放量百分比'
                : watchRuleType === 'EXPRESSION'
                  ? 'JMESPath 表达式（Monaco 编辑器）'
                  : '名单列表（Monaco JSON 编辑器）'
            }
            rules={[{ required: true, message: '请输入规则值' }]}
            extra={RULE_TYPE_META[watchRuleType]?.hint}
          >
            {watchRuleType === 'PERCENTAGE' ? (
              <InputNumber min={0} max={100} precision={0} addonAfter="%" style={{ width: 180 }} />
            ) : (
              <CodeEditor
                language={watchRuleType === 'EXPRESSION' ? 'javascript' : 'json'}
                height={180}
                showFormatJSON={watchRuleType === 'WHITELIST' || watchRuleType === 'BLACKLIST'}
              />
            )}
          </Form.Item>
          <Form.Item name="enable" label="立即启用" valuePropName="checked">
            <Switch />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
