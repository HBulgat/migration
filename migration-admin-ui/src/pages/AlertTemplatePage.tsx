import React, { useEffect, useMemo, useState } from 'react';
import Editor from '@monaco-editor/react';
import {
  CheckCircleOutlined,
  CloseCircleOutlined,
  CopyOutlined,
  EditOutlined,
  FormatPainterOutlined,
  PlusOutlined,
  ReloadOutlined,
} from '@ant-design/icons';
import {
  Button,
  Empty,
  Form,
  Input,
  Modal,
  Select,
  Space,
  Table,
  Tooltip,
  message,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import { alertTemplateApi } from '../api';
import PageHeader from '../components/PageHeader';
import { ChannelPill } from '../components/StatusBadge';
import { COLORS } from '../theme';
import type { AlertTemplate } from '../types/migration';

const DEFAULT_TEMPLATE = JSON.stringify(
  {
    msg_type: 'interactive',
    card: {
      config: { wide_screen_mode: true, enable_forward: true },
      header: {
        template: '${alertTheme}',
        title: { tag: 'plain_text', content: '🚨 接口迁移告警｜${migrationKey}' },
      },
      elements: [
        {
          tag: 'div',
          fields: [
            { is_short: true, text: { tag: 'lark_md', content: '**告警级别**\n${alertLevel}' } },
            { is_short: true, text: { tag: 'lark_md', content: '**迁移阶段**\n${stageLabel}' } },
            { is_short: true, text: { tag: 'lark_md', content: '**旧接口状态**\n${oldStatusLabel}（${oldCostTimeMs} ms）' } },
            { is_short: true, text: { tag: 'lark_md', content: '**新接口状态**\n${newStatusLabel}（${newCostTimeMs} ms）' } },
            { is_short: true, text: { tag: 'lark_md', content: '**差异项数**\n**${diffItemCount}** 项' } },
            { is_short: true, text: { tag: 'lark_md', content: '**灰度命中**\n${grayHitLabel}' } },
          ],
        },
        { tag: 'hr' },
        { tag: 'markdown', content: '**异常汇总**：${errorSummary}\n\n**差异明细**：\n${diffDetails}' },
        { tag: 'hr' },
        {
          tag: 'note',
          elements: [{ tag: 'plain_text', content: 'TraceID: ${traceId}  ｜  时间: ${alertTime}  ｜  Powered by bulgat' }],
        },
      ],
    },
  },
  null,
  2,
);

const TEMPLATE_VARS = [
  '${migrationKey}',
  '${traceId}',
  '${alertTheme}',
  '${alertLevel}',
  '${stageLabel}',
  '${oldStatusLabel}',
  '${newStatusLabel}',
  '${oldCostTimeMs}',
  '${newCostTimeMs}',
  '${grayHitLabel}',
  '${diffItemCount}',
  '${diffDetails}',
  '${errorSummary}',
  '${alertTime}',
  '${consoleUrl}',
  '${diffDetailUrl}',
];

function formatJSONString(raw: string): string {
  try {
    return JSON.stringify(JSON.parse(raw), null, 2);
  } catch {
    return raw;
  }
}

export default function AlertTemplatePage() {
  const [templates, setTemplates] = useState<AlertTemplate[]>([]);
  const [loading, setLoading] = useState(false);

  const [editing, setEditing] = useState<AlertTemplate | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const [editorValue, setEditorValue] = useState<string>(DEFAULT_TEMPLATE);
  const [form] = Form.useForm();

  const load = async () => {
    setLoading(true);
    try {
      setTemplates(await alertTemplateApi.list());
    } catch (err) {
      message.error((err as Error).message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void load();
  }, []);

  const jsonValid = useMemo(() => {
    try {
      JSON.parse(editorValue);
      return true;
    } catch {
      return false;
    }
  }, [editorValue]);

  const openCreate = () => {
    setEditing(null);
    form.resetFields();
    form.setFieldsValue({ channel: 'FEISHU' });
    setEditorValue(DEFAULT_TEMPLATE);
    setModalOpen(true);
  };

  const openEdit = (tpl: AlertTemplate) => {
    setEditing(tpl);
    form.setFieldsValue({
      template_key: tpl.template_key,
      name: tpl.name,
      channel: tpl.channel,
    });
    setEditorValue(formatJSONString(tpl.template || DEFAULT_TEMPLATE));
    setModalOpen(true);
  };

  const handleSave = async () => {
    try {
      const values = await form.validateFields();
      try {
        JSON.parse(editorValue);
      } catch (err) {
        message.error('模板内容不是合法 JSON：' + (err as Error).message);
        return;
      }
      setSaving(true);
      const payload = { ...values, template: editorValue };
      if (editing) {
        await alertTemplateApi.update({ ...editing, ...payload });
      } else {
        await alertTemplateApi.create(payload);
      }
      message.success('告警模板保存成功');
      setModalOpen(false);
      void load();
    } catch (err) {
      if ((err as { errorFields?: unknown })?.errorFields) return;
      message.error((err as Error).message);
    } finally {
      setSaving(false);
    }
  };

  const columns: ColumnsType<AlertTemplate> = [
    {
      title: 'Template Key',
      dataIndex: 'template_key',
      width: 220,
      render: (k: string) => (
        <Space size={4}>
          <span className="mg-code-chip">{k}</span>
          <Tooltip title="复制 Key">
            <Button
              type="text"
              size="small"
              icon={<CopyOutlined style={{ fontSize: 12, color: '#86909C' }} />}
              onClick={() => {
                void navigator.clipboard?.writeText(k);
                message.success('已复制 Template Key');
              }}
            />
          </Tooltip>
        </Space>
      ),
    },
    {
      title: '模板名称',
      dataIndex: 'name',
      width: 190,
      render: (v: string) => <span style={{ fontWeight: 500, color: '#1D2129' }}>{v}</span>,
    },
    {
      title: '渠道',
      dataIndex: 'channel',
      width: 150,
      render: (ch: string) => <ChannelPill channel={ch} />,
    },
    {
      title: '模板 JSON 预览',
      dataIndex: 'template',
      ellipsis: true,
      render: (t: string) => (
        <span className="mg-mono" style={{ color: '#4E5969', fontSize: 12 }}>
          {t}
        </span>
      ),
    },
    {
      title: '操作',
      width: 90,
      fixed: 'right',
      render: (_, r) => (
        <Button type="link" size="small" icon={<EditOutlined />} onClick={() => openEdit(r)}>
          编辑
        </Button>
      ),
    },
  ];

  return (
    <div>
      <PageHeader
        title="告警模板管理"
        subtitle="通过 Monaco JSON 编辑器定制飞书消息卡片与动态变量占位符"
        badge={
          <span className="mg-pill mg-num" style={{ background: '#E8F3FF', color: COLORS.primary }}>
            共 {templates.length} 个模板
          </span>
        }
        extra={
          <Space>
            <Button icon={<ReloadOutlined />} loading={loading} onClick={() => void load()}>
              刷新
            </Button>
            <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
              新增模板
            </Button>
          </Space>
        }
      />

      <div className="mg-card mg-table-card" style={{ overflow: 'hidden' }}>
        <Table<AlertTemplate>
          rowKey="template_key"
          loading={loading}
          dataSource={templates}
          columns={columns}
          scroll={{ x: 880 }}
          pagination={false}
          locale={{ emptyText: <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无告警模板" /> }}
        />
      </div>

      <Modal
        title={editing ? `编辑模板 · ${editing.template_key}` : '新增告警模板'}
        width={780}
        open={modalOpen}
        onCancel={() => setModalOpen(false)}
        onOk={handleSave}
        confirmLoading={saving}
        okText="保存模板"
        cancelText="取消"
        destroyOnClose
      >
        <Form form={form} layout="vertical" style={{ marginTop: 16 }}>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 180px', gap: 12 }}>
            <Form.Item
              name="template_key"
              label="Template Key"
              rules={[{ required: true, message: '请输入 Template Key' }]}
            >
              <Input disabled={Boolean(editing)} className="mg-mono" placeholder="feishu_diff_alert" />
            </Form.Item>
            <Form.Item
              name="name"
              label="模板名称"
              rules={[{ required: true, message: '请输入模板名称' }]}
            >
              <Input placeholder="飞书差异默认模板" />
            </Form.Item>
            <Form.Item name="channel" label="渠道" rules={[{ required: true }]}>
              <Select options={[{ label: 'FEISHU', value: 'FEISHU' }]} />
            </Form.Item>
          </div>

          <Form.Item label="模板 JSON 内容" required style={{ marginBottom: 0 }}>
            <div
              style={{
                display: 'flex',
                flexWrap: 'wrap',
                alignItems: 'center',
                gap: 6,
                marginBottom: 10,
              }}
            >
              <span style={{ fontSize: 12, color: '#86909C', marginRight: 2 }}>点击复制可用变量：</span>
              {TEMPLATE_VARS.map((v) => (
                <span
                  key={v}
                  className="mg-code-chip"
                  style={{ cursor: 'pointer', fontSize: 11.5 }}
                  onClick={() => {
                    void navigator.clipboard?.writeText(v);
                    message.info(`已复制 ${v}`);
                  }}
                >
                  {v}
                </span>
              ))}
            </div>

            <div className="mg-ide-frame">
              <div className="mg-ide-header">
                <Space size={8}>
                  <span style={{ fontWeight: 600, color: '#1D2129' }}>JSON Template</span>
                  {jsonValid ? (
                    <span style={{ color: COLORS.success, display: 'inline-flex', alignItems: 'center', gap: 4 }}>
                      <CheckCircleOutlined /> 语法合法
                    </span>
                  ) : (
                    <span style={{ color: COLORS.danger, display: 'inline-flex', alignItems: 'center', gap: 4 }}>
                      <CloseCircleOutlined /> JSON 语法错误
                    </span>
                  )}
                </Space>
                <Button
                  size="small"
                  icon={<FormatPainterOutlined />}
                  onClick={() => {
                    try {
                      setEditorValue(JSON.stringify(JSON.parse(editorValue), null, 2));
                      message.success('已格式化 JSON');
                    } catch {
                      message.error('JSON 语法有误，无法格式化');
                    }
                  }}
                >
                  格式化
                </Button>
              </div>
              <Editor
                height="300px"
                defaultLanguage="json"
                theme="vs-light"
                value={editorValue}
                onChange={(v) => setEditorValue(v ?? '')}
                options={{
                  minimap: { enabled: false },
                  fontSize: 13,
                  tabSize: 2,
                  lineNumbers: 'off',
                  glyphMargin: false,
                  folding: false,
                  lineDecorationsWidth: 12,
                  lineNumbersMinChars: 0,
                  formatOnPaste: true,
                  scrollBeyondLastLine: false,
                  automaticLayout: true,
                  padding: { top: 10, bottom: 10 },
                }}
              />
            </div>
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}
