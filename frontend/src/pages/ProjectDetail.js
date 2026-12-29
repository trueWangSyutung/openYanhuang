import React, { useCallback, useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Button,
  Col,
  Descriptions,
  Row,
  Space,
  Spin,
  Tabs,
  message,
} from 'antd';
import {
  ApiOutlined,
  ArrowLeftOutlined,
  AuditOutlined,
  ClusterOutlined,
  DatabaseOutlined,
  ExperimentOutlined,
  GlobalOutlined,
  MobileOutlined,
  ReloadOutlined,
  SettingOutlined,
  SlidersOutlined,
} from '@ant-design/icons';
import { MetricCard, PageShell, SectionCard, StatusTag } from '../components';
import {
  appApi,
  approvalApi,
  auditLogApi,
  configGroupApi,
  deviceApi,
  environmentApi,
  experimentApi,
  projectApi,
} from '../api/api';
import {
  APPROVAL_STATUS_LABELS,
  APPROVAL_TYPE_LABELS,
  getErrorMessage,
} from '../utils/labels';
import { spacing } from '../theme/tokens';

function ProjectDetail() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [project, setProject] = useState(null);
  const [loading, setLoading] = useState(true);
  const [overview, setOverview] = useState({
    environments: [],
    apps: [],
    groups: [],
    experiments: [],
    approvals: [],
    activities: [],
    deviceStats: null,
  });

  const fetchProject = useCallback(async () => {
    setLoading(true);
    try {
      const res = await projectApi.getById(id);
      setProject(res.data);
    } catch (error) {
      message.error(getErrorMessage(error, '获取项目详情失败'));
    } finally {
      setLoading(false);
    }
  }, [id]);

  const fetchOverview = useCallback(async () => {
    const requests = await Promise.allSettled([
      environmentApi.listByProject(id, { page: 1, page_size: 100 }),
      appApi.listByProject(id, { page: 1, page_size: 100 }),
      configGroupApi.listByProject(id, { page: 1, page_size: 100 }),
      experimentApi.listByProject(id, { page: 1, page_size: 100 }),
      approvalApi.listByProject(id, { page: 1, page_size: 10 }),
      deviceApi.stats({ project_id: id }),
      auditLogApi.list({ resource_type: 'project', resource_id: id, page: 1, page_size: 10 }),
    ]);
    const value = (index) => requests[index].status === 'fulfilled' ? requests[index].value?.data : null;
    setOverview({
      environments: value(0)?.items || [],
      apps: value(1)?.items || [],
      groups: value(2)?.items || [],
      experiments: value(3)?.items || [],
      approvals: value(4)?.items || [],
      deviceStats: value(5),
      activities: value(6)?.items || [],
    });
  }, [id]);

  const refresh = useCallback(async () => {
    await Promise.all([fetchProject(), fetchOverview()]);
  }, [fetchOverview, fetchProject]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  if (loading) {
    return <div style={{ minHeight: 320, display: 'grid', placeItems: 'center' }}><Spin size="large" /></div>;
  }
  if (!project) return null;

  const runningExperiments = overview.experiments.filter((item) => item.status === 'running').length;
  const pendingApprovals = overview.approvals.filter((item) => item.status === 'pending').length;

  const tabItems = [
    {
      key: 'overview',
      label: '项目概览',
      children: (
        <Space direction="vertical" size={spacing.md} style={{ width: '100%' }}>
          <Row gutter={[spacing.md, spacing.md]}>
            <Col xs={12} lg={6}><MetricCard title="环境" value={overview.environments.length} /></Col>
            <Col xs={12} lg={6}><MetricCard title="应用" value={overview.apps.length} /></Col>
            <Col xs={12} lg={6}><MetricCard title="运行实验" value={runningExperiments} tone="success" /></Col>
            <Col xs={12} lg={6}><MetricCard title="待审批" value={pendingApprovals} tone="warning" /></Col>
            <Col xs={12} lg={6}><MetricCard title="设备总量" value={overview.deviceStats?.total_registered || 0} /></Col>
            <Col xs={12} lg={6}><MetricCard title="在线设备" value={overview.deviceStats?.online_devices || 0} tone="success" /></Col>
            <Col xs={12} lg={6}><MetricCard title="7 日活跃" value={overview.deviceStats?.active_7d || 0} /></Col>
            <Col xs={12} lg={6}><MetricCard title="24 小时事件" value={overview.deviceStats?.events_24h || 0} /></Col>
          </Row>
          <SectionCard title="最近审批">
            {overview.approvals.length ? overview.approvals.slice(0, 8).map((item) => (
              <div key={item.id} style={{ display: 'flex', justifyContent: 'space-between', padding: '10px 0', borderBottom: '1px solid #F2F4F7' }}>
                <span>{APPROVAL_TYPE_LABELS[item.type] || item.type}</span>
                <StatusTag value={item.status} label={APPROVAL_STATUS_LABELS[item.status]} />
              </div>
            )) : <div style={{ color: '#667085' }}>暂无审批记录</div>}
          </SectionCard>
        </Space>
      ),
    },
    { key: 'config-groups', icon: <SettingOutlined />, label: '配置中心', children: <Button type="primary" onClick={() => navigate(`/projects/${id}/config-groups`)}>管理配置组合与配置项</Button> },
    { key: 'strategies', icon: <SlidersOutlined />, label: '放量策略', children: <Button type="primary" onClick={() => navigate(`/projects/${id}/release-strategies`)}>管理放量策略</Button> },
    { key: 'experiments', icon: <ExperimentOutlined />, label: 'AB 实验', children: <Button type="primary" onClick={() => navigate(`/projects/${id}/experiments`)}>管理实验与指标看板</Button> },
    { key: 'devices', icon: <MobileOutlined />, label: '设备与埋点', children: <Button type="primary" onClick={() => navigate(`/devices?project_id=${id}`)}>查看设备 360 与埋点分析</Button> },
    { key: 'analytics', icon: <DatabaseOutlined />, label: '数据分析', children: <Button type="primary" onClick={() => navigate(`/analytics?project_id=${id}`)}>进入 SQL、漏斗、留存与导出</Button> },
    { key: 'environments', icon: <GlobalOutlined />, label: '环境管理', children: <Button type="primary" onClick={() => navigate('/environments')}>管理环境和同步</Button> },
    { key: 'apps', icon: <ApiOutlined />, label: '应用接入', children: <Button type="primary" onClick={() => navigate(`/projects/${id}/apps`)}>管理应用与 App Key</Button> },
    { key: 'approvals', icon: <AuditOutlined />, label: '审批记录', children: <Button type="primary" onClick={() => navigate('/approvals')}>进入审批中心</Button> },
    { key: 'ip-groups', icon: <ClusterOutlined />, label: 'IP 地址组', children: <Button type="primary" onClick={() => navigate('/ip-groups')}>管理 IP 地址组</Button> },
  ];

  return (
    <PageShell
      title={project.name}
      description={project.description || '项目 360 视图'}
      actions={(
        <Space>
          <Button icon={<ArrowLeftOutlined />} onClick={() => navigate('/projects')}>返回列表</Button>
          <Button icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>
        </Space>
      )}
    >
      <SectionCard title="基本信息" style={{ marginBottom: spacing.md }}>
        <Descriptions column={{ xs: 1, md: 2, xl: 4 }}>
          <Descriptions.Item label="项目编码">{project.code}</Descriptions.Item>
          <Descriptions.Item label="状态"><StatusTag value={project.status || 'active'} label={project.status === 'active' ? '启用' : project.status} /></Descriptions.Item>
          <Descriptions.Item label="配置组">{overview.groups.length}</Descriptions.Item>
          <Descriptions.Item label="创建时间">{new Date(project.created_at).toLocaleString()}</Descriptions.Item>
        </Descriptions>
      </SectionCard>
      <SectionCard>
        <Tabs items={tabItems} />
      </SectionCard>
    </PageShell>
  );
}

export default ProjectDetail;
