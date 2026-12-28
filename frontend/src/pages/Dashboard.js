import React, { useState, useEffect } from 'react';
import { Row, Col, Card, Statistic, List, Tag, Typography, message } from 'antd';
import {
  ProjectOutlined,
  ExperimentOutlined,
  AuditOutlined,
} from '@ant-design/icons';
import { statsApi, approvalApi } from '../api/api';
import {
  APPROVAL_STATUS_COLORS,
  APPROVAL_STATUS_LABELS,
  APPROVAL_TYPE_LABELS,
  getErrorMessage,
} from '../utils/labels';

const { Title } = Typography;

function Dashboard() {
  const [stats, setStats] = useState({
    projects: 0,
    pendingApprovals: 0,
    runningExperiments: 0,
  });
  const [recentApprovals, setRecentApprovals] = useState([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    fetchData();
  }, []);

  const fetchData = async () => {
    setLoading(true);
    try {
      const [statsRes, approvalsRes] = await Promise.all([
        statsApi.overview(),
        approvalApi
          .listPending({ page: 1, page_size: 5 })
          .catch(() => ({ data: { items: [] } })),
      ]);

      setStats({
        projects: statsRes.data.projects || 0,
        pendingApprovals: statsRes.data.pending_approvals || 0,
        runningExperiments: statsRes.data.running_experiments || 0,
      });
      setRecentApprovals(approvalsRes?.data?.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取工作台数据失败'));
    } finally {
      setLoading(false);
    }
  };

  return (
    <div>
      <Title level={4}>工作台</Title>
      <Row gutter={16} style={{ marginBottom: 24 }}>
        <Col span={8}>
          <Card loading={loading}>
            <Statistic
              title="项目数量"
              value={stats.projects}
              prefix={<ProjectOutlined />}
            />
          </Card>
        </Col>
        <Col span={8}>
          <Card loading={loading}>
            <Statistic
              title="待审批"
              value={stats.pendingApprovals}
              prefix={<AuditOutlined />}
              valueStyle={{ color: '#faad14' }}
            />
          </Card>
        </Col>
        <Col span={8}>
          <Card loading={loading}>
            <Statistic
              title="运行中实验"
              value={stats.runningExperiments}
              prefix={<ExperimentOutlined />}
              valueStyle={{ color: '#52c41a' }}
            />
          </Card>
        </Col>
      </Row>

      <Card title="待审批事项" loading={loading}>
        <List
          dataSource={recentApprovals}
          renderItem={(item) => (
            <List.Item
              actions={[
                <Tag key="status" color={APPROVAL_STATUS_COLORS[item.status]}>
                  {APPROVAL_STATUS_LABELS[item.status] || item.status}
                </Tag>,
              ]}
            >
              <List.Item.Meta
                title={APPROVAL_TYPE_LABELS[item.type] || item.type}
                description={item.submit_reason || '无描述'}
              />
            </List.Item>
          )}
          locale={{ emptyText: '暂无待审批事项' }}
        />
      </Card>
    </div>
  );
}

export default Dashboard;
