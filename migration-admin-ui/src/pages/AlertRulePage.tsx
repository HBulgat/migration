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
import { alertRuleApi, alertTemplateApi, taskApi } from '../api';
import PageHeader from '../components/PageHeader';
import { ChannelPill } from '../components/StatusBadge';
import TaskSelectorBar from '../components/TaskSelectorBar';
import type { AlertRule, AlertTemplate, MigrationTask } from '../types/migration';

export default function AlertRulePage() {
  const [tasks, setTasks] = useState<MigrationTask[]>([]);
  const [templates, setTemplates] = useState<AlertTemplate[]>([]);
  const [selectedKey, setSelectedKey] = useState<string>('');
  const [rules, setRules] = useState<AlertRule[]>([]);
  const [loading, setLoading] = useState(false);

  const [editing, setEditing] = useState<AlertRule | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [form] = Form.useForm();

  const loadRules = async (key: string) => {
    if (!key) {
      setRules([]);
      return;
    }
    setLoading(true);
    try {
      setRules(await alertRuleApi.list(key));
    } catch (err) {
      message.error((err as Error).message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    alertTemplateApi.list().then(setTemplates).catch(() => {});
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
    form.setFieldsValue({ channel: 'FEISHU', enable: true });
    setModalOpen(true);
  };

  const openEdit = (r: AlertRule) => {
    setEditing(r);
    form.setFieldsValue({
      name: r.name,
      channel: r.channel,
      template_key: r.template_key || undefined,
      receivers_text: (r.receivers ?? []).join('\n'),
      enable: r.enable,
    });
    setModalOpen(true);
  };

  const handleSave = async () => {
    try {
      const values = await form.validateFields();
      const receivers = String(values.receivers_text || '')
        .split('\n')
        .map((s) => s.trim())
        .filter(Boolean);
      setSaving(true);
      if (editing) {
        await alertRuleApi.update({
          ...editing,
          name: values.name,
          channel: values.channel,
          template_key: values.template_key || '',
          enable: values.enable,
          receivers,
        });
      } else {
        await alertRuleApi.create({
          migration_key: selectedKey,
          name: values.name,
          channel: values.channel,
          template_key: values.template_key || '',
          enable: values.enable,
          receivers,
        });
      }
      message.success('告警规则保存成功');
      setModalOpen(false);
      void loadRules(selectedKey);
    } catch (err) {
      if ((err as { errorFields?: unknown })?.errorFields) return;
      message.error((err as Error).message);
    } finally {
      setSaving(false);
    }
  };

  const columns: ColumnsType<AlertRule> = [
    {
      title: 'Rule ID',
      dataIndex: 'rule_id',
      width: 210,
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
      title: '规则名称',
      dataIndex: 'name',
      width: 190,
      render: (name: string) => <span style={{ fontWeight: 500, color: '#1D2129' }}>{name}</span>,
    },
    {
      title: '告警渠道',
      dataIndex: 'channel',
      width: 150,
      render: (ch: string) => <ChannelPill channel={ch} />,
    },
    {
      title: '绑定模板',
      dataIndex: 'template_key',
      width: 180,
      render: (tpl: string) =>
        tpl ? <span className="mg-code-chip">{tpl}</span> : <span style={{ color: '#86909C' }}>默认模板</span>,
    },
    {
      title: '接收 Webhook',
      width: 140,
      render: (_, r) => {
        const list = r.receivers ?? [];
        return (
          <Tooltip
            title={
              list.length > 0 ? (
                <div className="mg-mono" style={{ fontSize: 11.5 }}>
                  {list.map((u, idx) => (
                    <div key={idx}>{u}</div>
                  ))}
                </div>
              ) : (
                '未配置'
              )
            }
          >
            <span className="mg-pill mg-num" style={{ background: '#F2F4F7', color: '#4E5969' }}>
              {list.length} 个地址
            </span>
          </Tooltip>
        );
      },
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
              await alertRuleApi.updateEnable(r.migration_key, r.rule_id, next);
              message.success(next ? '已启用告警规则' : '已停用告警规则');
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
            title="确认删除该告警规则？"
            okText="删除"
            okButtonProps={{ danger: true }}
            cancelText="取消"
            onConfirm={async () => {
              try {
                await alertRuleApi.delete(r.migration_key, r.rule_id);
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
        title="告警规则管理"
        subtitle="为迁移任务配置差异与异常告警通知策略，实时推送至飞书群机器人"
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
              新增告警规则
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
        <Table<AlertRule>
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
                description={selectedKey ? '当前任务暂无告警规则' : '请先选择迁移任务'}
              />
            ),
          }}
        />
      </div>

      <Modal
        title={editing ? '编辑告警规则' : '新增告警规则'}
        open={modalOpen}
        onCancel={() => setModalOpen(false)}
        onOk={handleSave}
        confirmLoading={saving}
        okText="保存"
        cancelText="取消"
        width={560}
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <Form.Item name="name" label="规则名称" rules={[{ required: true, message: '请输入规则名称' }]}>
            <Input placeholder="例如：核心下单接口差异告警" />
          </Form.Item>
          <Form.Item name="channel" label="告警渠道" rules={[{ required: true }]}>
            <Select options={[{ label: '飞书 Webhook (FEISHU)', value: 'FEISHU' }]} />
          </Form.Item>
          <Form.Item name="template_key" label="告警模板（留空使用系统默认模板）">
            <Select
              allowClear
              placeholder="选择已定义的告警模板"
              options={templates.map((t) => ({
                label: `${t.name} (${t.template_key})`,
                value: t.template_key,
              }))}
            />
          </Form.Item>
          <Form.Item
            name="receivers_text"
            label="Webhook 地址（每行一个）"
            rules={[{ required: true, message: '请至少填写一个 Webhook 地址' }]}
          >
            <Input.TextArea
              rows={3}
              className="mg-mono"
              placeholder="https://open.feishu.cn/open-apis/bot/v2/hook/..."
            />
          </Form.Item>
          <Form.Item name="enable" label="立即启用" valuePropName="checked">
            <Switch />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
