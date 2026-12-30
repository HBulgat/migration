import React, { useEffect, useState } from 'react';
import {
  CopyOutlined,
  DeleteOutlined,
  KeyOutlined,
  PlusOutlined,
  ReloadOutlined,
} from '@ant-design/icons';
import {
  Alert,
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
  Tag,
  Typography,
  message,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { sdkTokenApi } from '../api';
import PageHeader from '../components/PageHeader';
import type { SDKToken, SDKTokenCreateResult } from '../types/migration';

const EXPIRE_OPTIONS = [
  { label: '永不过期', value: 0 },
  { label: '30 天', value: 30 },
  { label: '90 天', value: 90 },
  { label: '180 天', value: 180 },
  { label: '365 天', value: 365 },
];

export default function SDKTokenPage() {
  const [tokens, setTokens] = useState<SDKToken[]>([]);
  const [loading, setLoading] = useState(false);
  const [createOpen, setCreateOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [issued, setIssued] = useState<SDKTokenCreateResult | null>(null);
  const [form] = Form.useForm();

  const load = async () => {
    setLoading(true);
    try {
      setTokens((await sdkTokenApi.list()) ?? []);
    } catch (err) {
      message.error((err as Error).message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void load();
  }, []);

  const handleCreate = async () => {
    try {
      const values = await form.validateFields();
      setSaving(true);
      let expiresAt: string | null = null;
      if (values.expire_days > 0) {
        const dt = new Date(Date.now() + values.expire_days * 24 * 3600 * 1000);
        expiresAt = dt.toISOString();
      }
      const res = await sdkTokenApi.create({
        name: values.name,
        description: values.description || '',
        expires_at: expiresAt,
      });
      setCreateOpen(false);
      form.resetFields();
      setIssued(res);
      void load();
    } catch (err) {
      if ((err as { errorFields?: unknown }).errorFields) return;
      message.error((err as Error).message);
    } finally {
      setSaving(false);
    }
  };

  const handleToggle = async (record: SDKToken, checked: boolean) => {
    try {
      await sdkTokenApi.updateEnable(record.token_id, checked);
      message.success(checked ? '凭证已启用' : '凭证已停用');
      void load();
    } catch (err) {
      message.error((err as Error).message);
    }
  };

  const handleDelete = async (tokenID: string) => {
    try {
      await sdkTokenApi.delete(tokenID);
      message.success('凭证已永久吊销');
      void load();
    } catch (err) {
      message.error((err as Error).message);
    }
  };

  const copyPlainToken = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text);
      message.success('已复制到剪贴板');
    } catch {
      message.warning('复制失败，请手动选中复制');
    }
  };

  const columns: ColumnsType<SDKToken> = [
    {
      title: '服务名称',
      dataIndex: 'name',
      width: 220,
      render: (v: string, r) => (
        <div>
          <div style={{ fontWeight: 600 }}>{v}</div>
          {r.description && <div style={{ fontSize: 12, color: '#86909C' }}>{r.description}</div>}
        </div>
      ),
    },
    {
      title: '凭证前缀（脱敏）',
      dataIndex: 'token_prefix',
      width: 200,
      render: (v: string) => (
        <Tag icon={<KeyOutlined />} className="mg-mono" color="blue">
          {v}
        </Tag>
      ),
    },
    {
      title: '状态',
      dataIndex: 'enable',
      width: 110,
      render: (v: boolean, r) => (
        <Switch checked={v} onChange={(checked) => void handleToggle(r, checked)} />
      ),
    },
    {
      title: '过期时间',
      dataIndex: 'expires_at',
      width: 180,
      render: (v?: string | null) => {
        if (!v) return <Tag color="green">长期有效</Tag>;
        const expired = new Date(v).getTime() < Date.now();
        return (
          <Tag color={expired ? 'red' : 'default'}>
            {new Date(v).toLocaleString()} {expired ? '(已过期)' : ''}
          </Tag>
        );
      },
    },
    {
      title: '创建时间',
      dataIndex: 'create_time',
      width: 180,
      render: (v?: string) => (v ? new Date(v).toLocaleString() : '-'),
    },
    {
      title: '操作',
      width: 100,
      render: (_, r) => (
        <Popconfirm
          title="确认永久吊销并删除该 SDK 凭证？"
          description="使用该凭证的线上服务将立即无法拉取配置与上报 Diff。"
          onConfirm={() => void handleDelete(r.token_id)}
        >
          <Button type="link" danger size="small" icon={<DeleteOutlined />}>
            吊销
          </Button>
        </Popconfirm>
      ),
    },
  ];

  return (
    <div>
      <PageHeader
        title="SDK 凭证管理"
        subtitle="为线上业务服务签发专用 SDK 接入凭证（仅限配置只读查询与 Diff 上报，不可访问管理端或 MCP）"
        extra={
          <Space>
            <Button icon={<ReloadOutlined />} onClick={() => void load()} loading={loading}>
              刷新
            </Button>
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                form.setFieldsValue({ expire_days: 0 });
                setCreateOpen(true);
              }}
            >
              生成 SDK 凭证
            </Button>
          </Space>
        }
      />

      <Alert
        type="info"
        showIcon
        style={{ marginBottom: 16 }}
        message="安全边界说明"
        description="SDK 凭证仅持久化 SHA-256 哈希，明文只在生成时展示一次。线上 Go / Java 服务通过 X-Internal-Token 携带此凭证接入，不能用于登录控制台、调用管理 API 或访问 /mcp。"
      />

      <Table<SDKToken>
        rowKey="token_id"
        loading={loading}
        columns={columns}
        dataSource={tokens}
        pagination={false}
        locale={{ emptyText: <Empty description="暂未签发 SDK 凭证，点击右上角「生成 SDK 凭证」创建" /> }}
      />

      <Modal
        title="生成线上服务 SDK 凭证"
        open={createOpen}
        onCancel={() => setCreateOpen(false)}
        onOk={() => void handleCreate()}
        confirmLoading={saving}
        okText="立即生成"
      >
        <Form form={form} layout="vertical">
          <Form.Item
            name="name"
            label="服务名称"
            rules={[{ required: true, message: '请输入线上服务名称，如 order-service-prod' }]}
          >
            <Input placeholder="例如：order-service-prod" />
          </Form.Item>
          <Form.Item name="description" label="用途备注">
            <Input placeholder="例如：订单中心生产环境 Go SDK 接入" />
          </Form.Item>
          <Form.Item name="expire_days" label="有效期" initialValue={0}>
            <Select options={EXPIRE_OPTIONS} />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="SDK 凭证已生成（仅展示一次）"
        open={!!issued}
        onCancel={() => setIssued(null)}
        footer={[
          <Button
            key="copy"
            type="primary"
            icon={<CopyOutlined />}
            onClick={() => issued && void copyPlainToken(issued.plain_token)}
          >
            复制凭证
          </Button>,
          <Button key="close" onClick={() => setIssued(null)}>
            我已保存，关闭
          </Button>,
        ]}
      >
        {issued && (
          <Space direction="vertical" style={{ width: '100%' }} size="middle">
            <Alert
              type="warning"
              showIcon
              message="请立即妥善保存此明文凭证，关闭弹窗后服务端不再保留明文，无法再次查看。"
            />
            <div>
              <Typography.Text type="secondary">服务名称：</Typography.Text>
              <Typography.Text strong>{issued.token.name}</Typography.Text>
            </div>
            <Input.TextArea
              readOnly
              autoSize={{ minRows: 2, maxRows: 3 }}
              value={issued.plain_token}
              className="mg-mono"
            />
            <Typography.Paragraph type="secondary" style={{ marginBottom: 0, fontSize: 12 }}>
              接入方式：将其配置为 Go SDK 的 <code>InternalToken</code> 或 Java SDK 的{' '}
              <code>migration.config-center.internal-token</code> / <code>migration.diff.internal-token</code>。
            </Typography.Paragraph>
          </Space>
        )}
      </Modal>
    </div>
  );
}
