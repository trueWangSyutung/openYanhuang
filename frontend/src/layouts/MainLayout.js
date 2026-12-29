import React, { useEffect, useState } from 'react';
import { Outlet, useNavigate, useLocation } from 'react-router-dom';
import {
  Layout,
  Menu,
  Button,
  Avatar,
  Dropdown,
  Space,
  Input,
  Modal,
  Typography,
  message,
} from 'antd';
import {
  DashboardOutlined,
  ProjectOutlined,
  AuditOutlined,
  UserOutlined,
  LogoutOutlined,
  MobileOutlined,
  DatabaseOutlined,
  RobotOutlined,
  ThunderboltOutlined,
  EnvironmentOutlined,
  GlobalOutlined,
  ControlOutlined,
  SafetyCertificateOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
} from '@ant-design/icons';
import { useAuthStore } from '../stores/auth';
import { authApi, twoFactorApi } from '../api/api';
import { getErrorMessage } from '../utils/labels';
import { hasPermission } from '../utils/permissions';
import { colors } from '../theme/tokens';
import AIAgentDrawer from '../components/AIAgentDrawer';

const { Header, Sider, Content } = Layout;

const menuItems = [
  {
    key: '/',
    icon: <DashboardOutlined />,
    label: '工作台',
  },
  {
    key: '/projects',
    icon: <ProjectOutlined />,
    label: '项目管理',
    requires: ['project', 'read'],
  },
  {
    key: '/devices',
    icon: <MobileOutlined />,
    label: '设备与埋点',
    requires: ['device', 'read'],
  },
  {
    key: '/analytics',
    icon: <DatabaseOutlined />,
    label: '数据分析',
    requires: ['analytics', 'read'],
  },
  {
    key: '/ai-management',
    icon: <RobotOutlined />,
    label: 'AI 管理',
    requires: ['ai_model', 'read'],
  },
  {
    key: '/ai-usage',
    icon: <ThunderboltOutlined />,
    label: 'AI 消耗统计',
    requires: ['ai_model', 'read'],
  },
  {
    key: '/environments',
    icon: <EnvironmentOutlined />,
    label: '环境管理',
    requires: ['environment', 'read'],
  },
  {
    key: '/ip-groups',
    icon: <GlobalOutlined />,
    label: 'IP 地址组',
    requires: ['ip_group', 'read'],
  },
  {
    key: '/platform-settings',
    icon: <ControlOutlined />,
    label: '流程与通知',
    requires: ['approval_rule', 'read'],
  },
  {
    key: '/sub-users',
    icon: <SafetyCertificateOutlined />,
    label: '子用户权限',
    requires: ['role', 'read'],
  },
  {
    key: '/approvals',
    icon: <AuditOutlined />,
    label: '审批中心',
    requires: ['approval', 'read'],
  },
  {
    key: '/users',
    icon: <UserOutlined />,
    label: '用户管理',
    requires: ['user', 'manage'],
  },
];

function selectedMenuKey(pathname) {
  if (pathname.startsWith('/projects')) return '/projects';
  if (pathname.startsWith('/devices')) return '/devices';
  if (pathname.startsWith('/analytics')) return '/analytics';
  if (pathname.startsWith('/ai-management')) return '/ai-management';
  if (pathname.startsWith('/ai-usage')) return '/ai-usage';
  if (pathname.startsWith('/environments')) return '/environments';
  if (pathname.startsWith('/ip-groups')) return '/ip-groups';
  if (pathname.startsWith('/platform-settings')) return '/platform-settings';
  if (pathname.startsWith('/sub-users')) return '/sub-users';
  if (pathname.startsWith('/approvals')) return '/approvals';
  if (pathname.startsWith('/users')) return '/users';
  return '/';
}

function MainLayout() {
  const [collapsed, setCollapsed] = useState(false);
  const [twoFactorOpen, setTwoFactorOpen] = useState(false);
  const [twoFactorSetup, setTwoFactorSetup] = useState(null);
  const [twoFactorCode, setTwoFactorCode] = useState('');
  const [twoFactorPassword, setTwoFactorPassword] = useState('');
  const [twoFactorLoading, setTwoFactorLoading] = useState(false);
  const [agentOpen, setAgentOpen] = useState(false);
  const navigate = useNavigate();
  const location = useLocation();
  const { user, setUser, logout } = useAuthStore();
  const projectMatch = location.pathname.match(/^\/projects\/([0-9a-fA-F-]{36})/);
  const contextProjectId = projectMatch?.[1] || new URLSearchParams(location.search).get('project_id') || undefined;

  useEffect(() => {
    authApi
      .getCurrentUser()
      .then((res) => {
        if (res?.data) {
          setUser(res.data);
        }
      })
      .catch(() => {});
  }, [setUser]);

  const visibleMenuItems = menuItems.filter(
    (item) => !item.requires || hasPermission(user, item.requires[0], item.requires[1])
  );

  const handleMenuClick = ({ key }) => {
    navigate(key);
  };

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  const openTwoFactor = async () => {
    setTwoFactorOpen(true);
    setTwoFactorSetup(null);
    if (!user?.totp_enabled) {
      try {
        const res = await twoFactorApi.setup();
        setTwoFactorSetup(res.data);
      } catch (error) {
        message.error(getErrorMessage(error, '获取两步验证配置失败'));
      }
    }
  };

  const enableTwoFactor = async () => {
    setTwoFactorLoading(true);
    try {
      await twoFactorApi.enable({ code: twoFactorCode });
      const res = await authApi.getCurrentUser();
      if (res?.data) setUser(res.data);
      setTwoFactorOpen(false);
      message.success('两步验证已启用');
    } catch (error) {
      message.error(getErrorMessage(error, '启用两步验证失败'));
    } finally {
      setTwoFactorLoading(false);
    }
  };

  const disableTwoFactor = async () => {
    setTwoFactorLoading(true);
    try {
      await twoFactorApi.disable({ password: twoFactorPassword });
      const res = await authApi.getCurrentUser();
      if (res?.data) setUser(res.data);
      setTwoFactorOpen(false);
      message.success('两步验证已关闭');
    } catch (error) {
      message.error(getErrorMessage(error, '关闭两步验证失败'));
    } finally {
      setTwoFactorLoading(false);
    }
  };

  const userMenuItems = [
    {
      key: 'profile',
      icon: <UserOutlined />,
      label: '个人信息',
    },
    {
      key: 'two-factor',
      icon: <SafetyCertificateOutlined />,
      label: user?.totp_enabled ? '两步验证（已启用）' : '两步验证',
      onClick: openTwoFactor,
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: '退出登录',
      onClick: handleLogout,
    },
  ];

  return (
    <Layout style={{ minHeight: '100vh', background: colors.pageBackground }}>
      <Sider trigger={null} collapsible collapsed={collapsed} width={232} style={{ boxShadow: '1px 0 0 rgba(255,255,255,.06)' }}>
        <div
          style={{
            height: 64,
            padding: '0 18px',
            display: 'flex',
            alignItems: 'center',
            gap: 10,
            color: 'white',
            fontWeight: 700,
            fontSize: collapsed ? 15 : 18,
            borderBottom: '1px solid rgba(255,255,255,.08)',
          }}
        >
          <img src={`${process.env.PUBLIC_URL}/logo.png`} alt="YanHuang logo" style={{ width: 32, height: 32, objectFit: 'contain' }} />
          {!collapsed && <span>炎黄 YanHuang</span>}
        </div>
        <Menu
          theme="dark"
          mode="inline"
          selectedKeys={[selectedMenuKey(location.pathname)]}
          items={visibleMenuItems}
          onClick={handleMenuClick}
          style={{ borderInlineEnd: 'none', paddingTop: 8 }}
        />
      </Sider>
      <Layout style={{ background: colors.pageBackground }}>
        <Header
          style={{
            position: 'sticky',
            top: 0,
            zIndex: 20,
            padding: '0 20px',
            background: 'rgba(255,255,255,.94)',
            backdropFilter: 'blur(10px)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            borderBottom: `1px solid ${colors.border}`,
          }}
        >
          <Space>
            <Button
              type="text"
              aria-label={collapsed ? '展开侧边栏' : '收起侧边栏'}
              icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
              onClick={() => setCollapsed(!collapsed)}
              style={{ fontSize: 16, width: 44, height: 44 }}
            />
            <Typography.Text type="secondary">云配置 · AB 实验 · 设备治理 · 数据合规</Typography.Text>
          </Space>
          <Space size={12}>
            <Button
              type="primary"
              ghost
              icon={<RobotOutlined />}
              onClick={() => setAgentOpen(true)}
              aria-label="打开 AI Agent 对话"
            >
              AI 助手
            </Button>
            <Dropdown menu={{ items: userMenuItems }} placement="bottomRight">
              <Space style={{ cursor: 'pointer' }}>
                <Avatar style={{ backgroundColor: colors.brand }} icon={<UserOutlined />} />
                <span>{user?.username || '用户'}</span>
              </Space>
            </Dropdown>
          </Space>
        </Header>
        <Content style={{ margin: 20, padding: 0, minHeight: 280 }}>
          <Outlet />
        </Content>
      </Layout>
      <Modal
        title="两步验证"
        open={twoFactorOpen}
        onCancel={() => setTwoFactorOpen(false)}
        footer={null}
      >
        {user?.totp_enabled ? (
          <Space direction="vertical" style={{ width: '100%' }}>
            <Typography.Text>两步验证当前已启用。关闭需要输入当前登录密码。</Typography.Text>
            <Input.Password
              placeholder="当前密码"
              value={twoFactorPassword}
              onChange={(event) => setTwoFactorPassword(event.target.value)}
            />
            <Button danger loading={twoFactorLoading} onClick={disableTwoFactor}>关闭两步验证</Button>
          </Space>
        ) : (
          <Space direction="vertical" style={{ width: '100%' }}>
            <Typography.Text>在认证器中添加以下密钥，然后输入 6 位验证码启用：</Typography.Text>
            <Input readOnly value={twoFactorSetup?.secret || ''} />
            <Typography.Link copyable={{ text: twoFactorSetup?.url || '' }}>{twoFactorSetup?.url}</Typography.Link>
            <Input
              placeholder="6 位动态验证码"
              value={twoFactorCode}
              maxLength={6}
              onChange={(event) => setTwoFactorCode(event.target.value)}
            />
            <Button type="primary" loading={twoFactorLoading} disabled={!twoFactorCode} onClick={enableTwoFactor}>
              启用两步验证
            </Button>
          </Space>
        )}
      </Modal>
      <AIAgentDrawer
        open={agentOpen}
        onClose={() => setAgentOpen(false)}
        projectId={contextProjectId}
      />
    </Layout>
  );
}

export default MainLayout;