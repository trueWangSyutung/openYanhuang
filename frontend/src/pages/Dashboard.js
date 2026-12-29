import React, { useCallback, useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Alert,
  Button,
  Col,
  Empty,
  List,
  Row,
  Space,
  Spin,
  Timeline,
  Typography,
  message,
} from 'antd';
import {
  AuditOutlined,
  CheckCircleOutlined,
  ExperimentOutlined,
  MobileOutlined,
  ProjectOutlined,
  ReloadOutlined,
  RiseOutlined,
  SafetyCertificateOutlined,
} from '@ant-design/icons';
import { MetricCard, PageShell, SectionCard, StatusTag } from '../components';
import { statsApi } from '../api/api';
import {
  APPROVAL_STATUS_LABELS,
  APPROVAL_TYPE_LABELS,
  getErrorMessage,
} from '../utils/labels';
import { spacing } from '../theme/tokens';

const { Text } = Typography;

function Dashboard() {
  const navigate = useNavigate();
  const [loading, setLoading] = useState(true);
  const [summary, setSummary] = useState(null);
  const [activity, setActivity] = useState({ approvals: [], activities: [] });

  const fetchData = useCallback(async () => {
    setLoading(true);
    try {
      const [summaryRes, activityRes] = await Promise.all([
        statsApi.dashboardSummary(),
        statsApi.dashboardActivity({ limit: 12 }),
      ]);
      setSummary(summaryRes.data);
      setActivity(activityRes.data || { approvals: [], activities: [] });
    } catch (error) {
      message.error(getErrorMessage(error, '获取工作台数据失败'));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchData();
  }, [fetchData]);

  const riskCount = (summary?.pending_approvals || 0) + (summary?.device_survival_rate < 10 ? 1 : 0);

  return (
    <PageShell
      title="运营工作台"
      description="集中查看项目健康度、设备活跃、实验运行和待办风险。"
      actions={<Button icon={<ReloadOutlined />} onClick={fetchData}>刷新数据</Button>}
    >
      {loading ? (
        <div style={{ minHeight: 300, display: 'grid', placeItems: 'center' }}><Spin size="large" /></div>
      ) : (
        <>
          <Row gutter={[spacing.md, spacing.md]} className="responsive-metric-grid">
            <Col xs={24} sm={12} lg={6}><MetricCard title="项目数量" value={summary?.projects || 0} icon={<ProjectOutlined />} tone="brand" /></Col>
            <Col xs={24} sm={12} lg={6}><MetricCard title="待审批" value={summary?.pending_approvals || 0} icon={<AuditOutlined />} tone="warning" /></Col>
            <Col xs={24} sm={12} lg={6}><MetricCard title="运行实验" value={summary?.running_experiments || 0} icon={<ExperimentOutlined />} tone="success" /></Col>
            <Col xs={24} sm={12} lg={6}><MetricCard title="24 小时事件" value={summary?.events_24h || 0} icon={<RiseOutlined />} tone="default" /></Col>
            <Col xs={24} sm={12} lg={6}><MetricCard title="设备总量" value={summary?.device_total || 0} icon={<MobileOutlined />} /></Col>
            <Col xs={24} sm={12} lg={6}><MetricCard title="在线设备" value={summary?.device_online || 0} icon={<MobileOutlined />} tone="success" /></Col>
            <Col xs={24} sm={12} lg={6}><MetricCard title="设备存活率" value={Number(summary?.device_survival_rate || 0).toFixed(1)} suffix="%" icon={<SafetyCertificateOutlined />} tone="brand" /></Col>
            <Col xs={24} sm={12} lg={6}><MetricCard title="7 日新增设备" value={summary?.device_new_7d || 0} icon={<RiseOutlined />} /></Col>
          </Row>

          <Row gutter={[spacing.md, spacing.md]} style={{ marginTop: spacing.md }}>
            <Col xs={24} lg={14}>
              <SectionCard
                title="待我审批"
                extra={<Button type="link" onClick={() => navigate('/approvals')}>进入审批中心</Button>}
              >
                {activity.approvals?.length ? (
                  <List
                    dataSource={activity.approvals}
                    renderItem={(item) => (
                      <List.Item
                        actions={[<StatusTag key="status" value={item.status} label={APPROVAL_STATUS_LABELS[item.status]} />]}
                      >
                        <List.Item.Meta
                          title={APPROVAL_TYPE_LABELS[item.type] || item.type}
                          description={<Text type="secondary">{item.reason || '未填写提交原因'}</Text>}
                        />
                      </List.Item>
                    )}
                  />
                ) : <Empty description="暂无待审批事项" />}
              </SectionCard>
            </Col>
            <Col xs={24} lg={10}>
              <SectionCard title="平台动态">
                {riskCount > 0 && (
                  <Alert
                    type="warning"
                    showIcon
                    style={{ marginBottom: spacing.md }}
                    message={`${riskCount} 项流程或设备指标需要关注`}
                  />
                )}
                {activity.activities?.length ? (
                  <Timeline
                    items={activity.activities.map((item) => ({
                      dot: <CheckCircleOutlined />,
                      children: (
                        <Space direction="vertical" size={0}>
                          <Text strong>{item.action}</Text>
                          <Text type="secondary">{item.resource_type} · {new Date(item.created_at).toLocaleString()}</Text>
                        </Space>
                      ),
                    }))}
                  />
                ) : <Empty description="暂无平台动态" />}
              </SectionCard>
            </Col>
          </Row>
        </>
      )}
    </PageShell>
  );
}

export default Dashboard;
