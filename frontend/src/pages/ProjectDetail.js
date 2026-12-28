import React, { useState, useEffect, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Card, Tabs, Typography, Descriptions, Button, Space, Spin, message } from 'antd';
import {
  ApiOutlined,
  ClusterOutlined,
  GlobalOutlined,
  SettingOutlined,
  ExperimentOutlined,
  SlidersOutlined,
  AuditOutlined,
  MobileOutlined,
} from '@ant-design/icons';
import { projectApi } from '../api/api';
import { getErrorMessage } from '../utils/labels';

const { Title } = Typography;

function ProjectDetail() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [project, setProject] = useState(null);
  const [loading, setLoading] = useState(true);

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

  useEffect(() => {
    fetchProject();
  }, [fetchProject]);

  if (loading) {
    return (
      <div style={{ padding: 48, textAlign: 'center' }}>
        <Spin />
      </div>
    );
  }

  if (!project) {
    return null;
  }

  const tabItems = [
    {
      key: 'config-groups',
      icon: <SettingOutlined />,
      label: '配置组合',
      children: (
        <div>
          <Button
            type="primary"
            onClick={() => navigate(`/projects/${id}/config-groups`)}
          >
            管理配置组合
          </Button>
        </div>
      ),
    },
    {
      key: 'release-strategies',
      icon: <SlidersOutlined />,
      label: '放量策略',
      children: (
        <div>
          <Button
            type="primary"
            onClick={() => navigate(`/projects/${id}/release-strategies`)}
          >
            管理放量策略
          </Button>
        </div>
      ),
    },
    {
      key: 'experiments',
      icon: <ExperimentOutlined />,
      label: 'AB实验',
      children: (
        <div>
          <Button
            type="primary"
            onClick={() => navigate(`/projects/${id}/experiments`)}
          >
            管理实验
          </Button>
        </div>
      ),
    },
    {
      key: 'apps',
      icon: <MobileOutlined />,
      label: '应用管理',
      children: (
        <div>
          <Button
            type="primary"
            onClick={() => navigate(`/projects/${id}/apps`)}
          >
            管理应用
          </Button>
        </div>
      ),
    },
    {
      key: 'devices',
      icon: <ApiOutlined />,
      label: '设备与埋点',
      children: (
        <div>
          <Button
            type="primary"
            onClick={() => navigate(`/devices?project_id=${id}`)}
          >
            查看设备注册、存活与埋点指标
          </Button>
        </div>
      ),
    },
    {
      key: 'environments',
      icon: <GlobalOutlined />,
      label: '环境管理',
      children: (
        <div>
          <Button type="primary" onClick={() => navigate('/environments')}>
            管理项目环境
          </Button>
        </div>
      ),
    },
    {
      key: 'ip-groups',
      icon: <ClusterOutlined />,
      label: 'IP 地址组',
      children: (
        <div>
          <Button type="primary" onClick={() => navigate('/ip-groups')}>
            管理 IP 地址组
          </Button>
        </div>
      ),
    },
    {
      key: 'approvals',
      icon: <AuditOutlined />,
      label: '审批单',
      children: (
        <div>
          <Button
            type="primary"
            onClick={() => navigate(`/approvals?projectId=${id}`)}
          >
            查看审批单
          </Button>
        </div>
      ),
    },
  ];

  return (
    <div>
      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          marginBottom: 16,
        }}
      >
        <Title level={4}>{project.name}</Title>
        <Space>
          <Button onClick={() => navigate('/projects')}>返回列表</Button>
        </Space>
      </div>

      <Card style={{ marginBottom: 16 }}>
        <Descriptions title="项目信息" column={2}>
          <Descriptions.Item label="项目编码">{project.code}</Descriptions.Item>
          <Descriptions.Item label="创建时间">
            {new Date(project.created_at).toLocaleString()}
          </Descriptions.Item>
          <Descriptions.Item label="描述" span={2}>
            {project.description || '无描述'}
          </Descriptions.Item>
        </Descriptions>
      </Card>

      <Card>
        <Tabs items={tabItems} />
      </Card>
    </div>
  );
}

export default ProjectDetail;