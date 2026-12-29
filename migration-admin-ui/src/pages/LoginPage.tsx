import React, { useState } from 'react';
import {
  ArrowRightOutlined,
  CheckCircleOutlined,
  LockOutlined,
  RadarChartOutlined,
  SafetyCertificateOutlined,
  SwapOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { Button, Form, Input, message } from 'antd';
import { useNavigate } from 'react-router-dom';
import { authApi, setStoredToken } from '../api';

const CAPABILITIES = [
  {
    icon: <SwapOutlined />,
    title: '7 阶段渐进式切流',
    desc: '从仅调旧、灰度验证、全量切流到安全下线，每一步可观测、可回滚。',
  },
  {
    icon: <RadarChartOutlined />,
    title: '毫秒级并发异步 Diff',
    desc: '新旧接口并发双跑，支持字段忽略、数值容差、数组排序与 CEL 沙箱规则。',
  },
  {
    icon: <SafetyCertificateOutlined />,
    title: '精准灰度与实时告警',
    desc: '百分比、白黑名单、表达式多维灰度匹配，差异异常秒级触达飞书。',
  },
];

const PIPELINE_STEPS = [
  { code: 'L1', name: '仅旧接口' },
  { code: 'L2', name: '灰度验证' },
  { code: 'L3', name: '全量验证' },
  { code: 'L4', name: '灰度切流' },
  { code: 'L5', name: '全量切流' },
  { code: 'L6', name: '灰度下线' },
  { code: 'L7', name: '全量下线' },
];

export default function LoginPage() {
  const navigate = useNavigate();
  const [submitting, setSubmitting] = useState(false);

  const onFinish = async (values: { username: string; password: string }) => {
    setSubmitting(true);
    try {
      const res = await authApi.login(values.username, values.password);
      setStoredToken(res.token);
      message.success(`欢迎回来，${res.display_name || res.username}`);
      navigate('/dashboard', { replace: true });
    } catch (err) {
      message.error((err as Error).message || '登录失败，请检查账号或密码');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="mg-login-root">
      {/* Left Enterprise Showcase Panel */}
      <section className="mg-login-showcase">
        <div style={{ position: 'relative', zIndex: 1 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <img
              src="/logo.png"
              alt="Migration"
              style={{
                width: 36,
                height: 36,
                borderRadius: 9,
                background: 'rgba(255,255,255,0.1)',
                padding: 3,
              }}
            />
            <div>
              <div style={{ fontSize: 18, fontWeight: 600, letterSpacing: '-0.01em', color: '#FFFFFF' }}>
                Migration 迁移平台
              </div>
              <div style={{ fontSize: 12, color: '#94A3B8' }}>
                Enterprise API Migration & Diff Control Plane
              </div>
            </div>
          </div>
        </div>

        <div style={{ position: 'relative', zIndex: 1, maxWidth: 520, margin: '40px 0' }}>
          <div
            style={{
              display: 'inline-flex',
              alignItems: 'center',
              gap: 6,
              padding: '4px 12px',
              borderRadius: 999,
              background: 'rgba(22, 93, 255, 0.2)',
              border: '1px solid rgba(96, 165, 250, 0.35)',
              color: '#93C5FD',
              fontSize: 12,
              fontWeight: 500,
              marginBottom: 20,
            }}
          >
            <CheckCircleOutlined />
            <span>高可靠后端接口平滑迁移方案</span>
          </div>

          <h1
            style={{
              margin: '0 0 14px',
              fontSize: 34,
              fontWeight: 700,
              lineHeight: 1.25,
              letterSpacing: '-0.025em',
              color: '#F8FAFC',
            }}
          >
            让核心接口重构切流
            <br />
            <span style={{ color: '#60A5FA' }}>零感知、可验证、随时回退</span>
          </h1>

          <p style={{ margin: '0 0 32px', fontSize: 14.5, lineHeight: 1.7, color: '#94A3B8' }}>
            通过统一控制面管理迁移任务、灰度规则与实时响应 Diff 比对，以数据驱动每一次流量切换决策。
          </p>

          {/* Mini 7-stage pipeline preview */}
          <div
            style={{
              background: 'rgba(15, 23, 42, 0.65)',
              border: '1px solid rgba(148, 163, 184, 0.16)',
              borderRadius: 12,
              padding: '16px 18px',
              marginBottom: 28,
              backdropFilter: 'blur(8px)',
            }}
          >
            <div
              style={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                marginBottom: 12,
                fontSize: 12,
                color: '#94A3B8',
              }}
            >
              <span>7 阶段切流状态机</span>
              <span className="mg-mono" style={{ color: '#64748B', fontSize: 11.5 }}>
                OLD → DECOMMISSIONING_ALL
              </span>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(7, minmax(0, 1fr))', gap: 6 }}>
              {PIPELINE_STEPS.map((st) => (
                <div
                  key={st.code}
                  style={{
                    padding: '8px 4px',
                    borderRadius: 7,
                    textAlign: 'center',
                    background: 'rgba(255, 255, 255, 0.04)',
                    border: '1px solid rgba(255, 255, 255, 0.08)',
                  }}
                >
                  <div
                    className="mg-mono"
                    style={{
                      fontSize: 11,
                      fontWeight: 600,
                      color: '#93C5FD',
                    }}
                  >
                    {st.code}
                  </div>
                  <div
                    style={{
                      fontSize: 10.5,
                      marginTop: 3,
                      color: '#CBD5E1',
                      whiteSpace: 'nowrap',
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                    }}
                  >
                    {st.name}
                  </div>
                </div>
              ))}
            </div>
          </div>

          {/* 3 Capabilities */}
          <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
            {CAPABILITIES.map((cap) => (
              <div key={cap.title} style={{ display: 'flex', gap: 14, alignItems: 'flex-start' }}>
                <div
                  style={{
                    width: 34,
                    height: 34,
                    borderRadius: 8,
                    background: 'rgba(255, 255, 255, 0.07)',
                    border: '1px solid rgba(255, 255, 255, 0.1)',
                    color: '#60A5FA',
                    display: 'inline-flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    fontSize: 15,
                    flexShrink: 0,
                    marginTop: 2,
                  }}
                >
                  {cap.icon}
                </div>
                <div>
                  <div style={{ fontSize: 14, fontWeight: 600, color: '#F1F5F9', marginBottom: 2 }}>
                    {cap.title}
                  </div>
                  <div style={{ fontSize: 12.5, color: '#94A3B8', lineHeight: 1.55 }}>{cap.desc}</div>
                </div>
              </div>
            ))}
          </div>
        </div>

        <div
          style={{
            position: 'relative',
            zIndex: 1,
            display: 'flex',
            justifyContent: 'space-between',
            fontSize: 12,
            color: '#64748B',
          }}
        >
          <span>Migration Go v2 · Control Plane</span>
        </div>
      </section>

      {/* Right Sign-In Form Panel */}
      <section className="mg-login-form-panel">
        <div style={{ width: '100%', maxWidth: 380 }}>
          <div style={{ marginBottom: 32 }}>
            <div style={{ fontSize: 24, fontWeight: 700, color: '#1D2129', letterSpacing: '-0.02em' }}>
              登录控制台
            </div>
            <div style={{ marginTop: 8, fontSize: 13.5, color: '#86909C' }}>
              请输入管理员账号以进入 Migration 迁移管理平台
            </div>
          </div>

          <Form layout="vertical" size="large" onFinish={onFinish} autoComplete="off" requiredMark={false}>
            <Form.Item
              label={<span style={{ fontSize: 13, fontWeight: 500, color: '#1D2129' }}>用户名</span>}
              name="username"
              rules={[{ required: true, message: '请输入用户名' }]}
            >
              <Input
                prefix={<UserOutlined style={{ color: '#86909C' }} />}
                placeholder="请输入管理员用户名"
                style={{ height: 42, borderRadius: 8 }}
              />
            </Form.Item>

            <Form.Item
              label={<span style={{ fontSize: 13, fontWeight: 500, color: '#1D2129' }}>密码</span>}
              name="password"
              rules={[{ required: true, message: '请输入密码' }]}
            >
              <Input.Password
                prefix={<LockOutlined style={{ color: '#86909C' }} />}
                placeholder="请输入登录密码"
                style={{ height: 42, borderRadius: 8 }}
              />
            </Form.Item>

            <Form.Item style={{ marginTop: 28, marginBottom: 0 }}>
              <Button
                type="primary"
                htmlType="submit"
                block
                loading={submitting}
                icon={<ArrowRightOutlined />}
                iconPosition="end"
                style={{ height: 44, borderRadius: 8, fontSize: 14.5, fontWeight: 600 }}
              >
                登录控制台
              </Button>
            </Form.Item>
          </Form>

          <div
            style={{
              marginTop: 28,
              paddingTop: 20,
              borderTop: '1px solid #EEF0F4',
              display: 'flex',
              justifyContent: 'space-between',
              fontSize: 12,
              color: '#86909C',
            }}
          >
            <span>JWT 鉴权保护</span>
            <span>仅限内部研发与运维访问</span>
          </div>
        </div>
      </section>
    </div>
  );
}
