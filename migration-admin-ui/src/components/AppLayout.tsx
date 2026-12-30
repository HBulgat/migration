import React, { useEffect, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import {
  AlertOutlined,
  ApartmentOutlined,
  DashboardOutlined,
  DiffOutlined,
  FileTextOutlined,
  FilterOutlined,
  KeyOutlined,
  LogoutOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
  SwapOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { Avatar, Button, Dropdown, Layout, Tooltip, message } from 'antd';
import { authApi, clearStoredToken } from '../api';

const { Sider, Content, Footer } = Layout;

interface NavItem {
  path: string;
  label: string;
  icon: React.ReactNode;
}

interface NavGroup {
  group: string;
  items: NavItem[];
}

const NAV_GROUPS: NavGroup[] = [
  {
    group: '观测与分析',
    items: [
      { path: '/dashboard', label: '统计大盘', icon: <DashboardOutlined /> },
      { path: '/diff-records', label: 'Diff 记录', icon: <DiffOutlined /> },
    ],
  },
  {
    group: '迁移与流量',
    items: [
      { path: '/tasks', label: '迁移任务', icon: <SwapOutlined /> },
      { path: '/gray-rules', label: '灰度规则', icon: <ApartmentOutlined /> },
      { path: '/diff-rules', label: 'Diff 规则', icon: <FilterOutlined /> },
    ],
  },
  {
    group: '监控与告警',
    items: [
      { path: '/alert-rules', label: '告警规则', icon: <AlertOutlined /> },
      { path: '/alert-templates', label: '告警模板', icon: <FileTextOutlined /> },
    ],
  },
  {
    group: '接入与安全',
    items: [
      { path: '/sdk-tokens', label: 'SDK 凭证', icon: <KeyOutlined /> },
    ],
  },
];

const ROUTE_BREADCRUMB: Record<string, { group: string; title: string }> = {
  '/dashboard': { group: '观测与分析', title: '统计大盘' },
  '/diff-records': { group: '观测与分析', title: 'Diff 比对记录' },
  '/tasks': { group: '迁移与流量', title: '迁移任务管理' },
  '/gray-rules': { group: '迁移与流量', title: '灰度规则管理' },
  '/diff-rules': { group: '迁移与流量', title: 'Diff 规则管理' },
  '/alert-rules': { group: '监控与告警', title: '告警规则管理' },
  '/alert-templates': { group: '监控与告警', title: '告警模板管理' },
  '/sdk-tokens': { group: '接入与安全', title: 'SDK 凭证管理' },
};

export default function AppLayout({ children }: { children: React.ReactNode }) {
  const location = useLocation();
  const navigate = useNavigate();
  const [collapsed, setCollapsed] = useState(false);
  const [displayName, setDisplayName] = useState('管理员');

  useEffect(() => {
    authApi
      .currentUser()
      .then((u) => {
        if (u?.display_name || u?.username) {
          setDisplayName(u.display_name || u.username);
        }
      })
      .catch(() => {
        // fallback to default display name
      });
  }, []);

  const handleLogout = async () => {
    try {
      await authApi.logout();
    } catch {
      // ignore logout error
    }
    clearStoredToken();
    message.success('已退出登录');
    navigate('/login', { replace: true });
  };

  const siderWidth = collapsed ? 68 : 232;
  const crumb = ROUTE_BREADCRUMB[location.pathname] ?? { group: '控制台', title: '概览' };

  return (
    <Layout style={{ minHeight: '100vh', background: '#F4F6F9' }}>
      <Sider
        className="mg-shell-sider"
        width={232}
        collapsedWidth={68}
        collapsed={collapsed}
        trigger={null}
      >
        <div
          className="mg-sider-brand"
          style={{ justifyContent: collapsed ? 'center' : 'flex-start', padding: collapsed ? 0 : '0 18px' }}
          onClick={() => navigate('/dashboard')}
        >
          <img
            src="/logo.png"
            alt="Migration"
            style={{
              width: 30,
              height: 30,
              borderRadius: 7,
              objectFit: 'contain',
              flexShrink: 0,
              background: 'rgba(255,255,255,0.08)',
              padding: 2,
            }}
          />
          {!collapsed && (
            <div style={{ overflow: 'hidden' }}>
              <div
                style={{
                  color: '#F8FAFC',
                  fontSize: 15,
                  fontWeight: 600,
                  lineHeight: 1.2,
                  letterSpacing: '-0.01em',
                }}
              >
                Migration
              </div>
              <div style={{ color: '#64748B', fontSize: 11, lineHeight: 1.3 }}>
                Traffic Control Plane
              </div>
            </div>
          )}
        </div>

        <nav className="mg-sider-nav">
          {NAV_GROUPS.map((grp) => (
            <div key={grp.group} style={{ marginBottom: 6 }}>
              {!collapsed && <div className="mg-nav-group-label">{grp.group}</div>}
              {grp.items.map((item) => {
                const active = location.pathname === item.path;
                const el = (
                  <div
                    key={item.path}
                    className={`mg-nav-item ${active ? 'is-active' : ''} ${collapsed ? 'is-collapsed' : ''}`}
                    onClick={() => navigate(item.path)}
                  >
                    <span style={{ fontSize: 15, display: 'inline-flex' }}>{item.icon}</span>
                    {!collapsed && <span>{item.label}</span>}
                  </div>
                );
                return collapsed ? (
                  <Tooltip key={item.path} title={item.label} placement="right">
                    {el}
                  </Tooltip>
                ) : (
                  el
                );
              })}
            </div>
          ))}
        </nav>

        <div className="mg-sider-footer" style={{ justifyContent: collapsed ? 'center' : 'space-between' }}>
          {!collapsed && (
            <div style={{ display: 'flex', alignItems: 'center', gap: 7 }}>
              <span
                style={{
                  width: 7,
                  height: 7,
                  borderRadius: '50%',
                  background: '#00B42A',
                  boxShadow: '0 0 0 3px rgba(0, 180, 42, 0.2)',
                }}
              />
              <span style={{ color: '#94A3B8', fontSize: 12 }}>Control Plane v2.0</span>
            </div>
          )}
          <Tooltip title={collapsed ? '展开侧边栏' : '收起侧边栏'} placement="right">
            <Button
              type="text"
              size="small"
              onClick={() => setCollapsed((c) => !c)}
              icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
              style={{ color: '#94A3B8' }}
            />
          </Tooltip>
        </div>
      </Sider>

      <Layout style={{ marginLeft: siderWidth, transition: 'margin-left 0.2s cubic-bezier(0.2, 0, 0, 1)', background: '#F4F6F9' }}>
        <header className="mg-shell-header">
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 13 }}>
            <span style={{ color: '#86909C' }}>{crumb.group}</span>
            <span style={{ color: '#C9CDD4' }}>/</span>
            <span style={{ color: '#1D2129', fontWeight: 500 }}>{crumb.title}</span>
          </div>

          <div style={{ display: 'flex', alignItems: 'center', gap: 14 }}>
            <span
              className="mg-pill"
              style={{ backgroundColor: '#F2F4F7', color: '#4E5969', fontSize: 12 }}
            >
              <span className="mg-pill-dot" style={{ backgroundColor: '#00B42A' }} />
              生产控制台
            </span>

            <Dropdown
              placement="bottomRight"
              menu={{
                items: [
                  {
                    key: 'logout',
                    icon: <LogoutOutlined />,
                    label: '退出登录',
                    danger: true,
                    onClick: handleLogout,
                  },
                ],
              }}
            >
              <div
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  gap: 8,
                  padding: '4px 8px',
                  borderRadius: 8,
                  cursor: 'pointer',
                  transition: 'background 0.15s',
                }}
              >
                <Avatar
                  size={28}
                  style={{
                    background: 'linear-gradient(135deg, #165DFF 0%, #4080FF 100%)',
                    fontSize: 13,
                  }}
                  icon={<UserOutlined />}
                />
                <span style={{ fontSize: 13, fontWeight: 500, color: '#1D2129' }}>{displayName}</span>
              </div>
            </Dropdown>
          </div>
        </header>

        <Content className="mg-shell-content">{children}</Content>

        <Footer
          style={{
            textAlign: 'center',
            padding: '16px 24px 20px',
            background: 'transparent',
            color: '#86909C',
            fontSize: 12,
          }}
        >
          Powered by bulgat
        </Footer>
      </Layout>
    </Layout>
  );
}
