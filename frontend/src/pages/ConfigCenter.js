import React, { useCallback, useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { Button, Col, Row, Space, Typography, message } from 'antd';
import { DataTable, PageShell, SectionCard, StatusTag } from '../components';
import ConfigItemList from './ConfigItemList';
import { configGroupApi } from '../api/api';
import { getErrorMessage } from '../utils/labels';
import { spacing } from '../theme/tokens';

const { Text } = Typography;

function ConfigCenter({ projectId: fixedProjectId, embedded = false }) {
  const routeParams = useParams();
  const projectId = fixedProjectId || routeParams.projectId;
  const [groups, setGroups] = useState([]);
  const [selectedGroup, setSelectedGroup] = useState(null);
  const [loading, setLoading] = useState(false);

  const fetchGroups = useCallback(async () => {
    if (!projectId) return;
    setLoading(true);
    try {
      const res = await configGroupApi.listByProject(projectId, { page: 1, page_size: 100 });
      const items = res.data.items || [];
      setGroups(items);
      setSelectedGroup((current) => current || items[0] || null);
    } catch (error) {
      message.error(getErrorMessage(error, '获取配置组合失败'));
    } finally {
      setLoading(false);
    }
  }, [projectId]);

  useEffect(() => {
    fetchGroups();
  }, [fetchGroups]);

  const columns = [
    {
      title: '配置组合',
      dataIndex: 'name',
      key: 'name',
      render: (value, record) => (
        <Button type="link" style={{ padding: 0, height: 'auto' }} onClick={() => setSelectedGroup(record)}>
          {value}
        </Button>
      ),
    },
    { title: '编码', dataIndex: 'code', key: 'code' },
    { title: '状态', dataIndex: 'status', key: 'status', render: (value) => <StatusTag value={value} label={value === 'active' ? '启用' : value} /> },
  ];

  const content = (
    <Row gutter={[spacing.md, spacing.md]}>
      <Col xs={24} xl={8}>
        <SectionCard
          title="配置组合"
          extra={<Text type="secondary">{groups.length} 个</Text>}
        >
          <DataTable
            size="small"
            loading={loading}
            columns={columns}
            dataSource={groups}
            pagination={false}
            rowClassName={(record) => record.id === selectedGroup?.id ? 'ant-table-row-selected' : ''}
          />
        </SectionCard>
      </Col>
      <Col xs={24} xl={16}>
        <SectionCard
          title={selectedGroup ? `${selectedGroup.name} · 配置项` : '配置项'}
          description={selectedGroup?.description || '选择配置组合后在此区域维护键值、发布和版本。'}
        >
          {selectedGroup ? (
            <ConfigItemList groupId={selectedGroup.id} embedded />
          ) : <Space><Text type="secondary">暂无配置组合</Text></Space>}
        </SectionCard>
      </Col>
    </Row>
  );

  if (embedded) return content;

  return (
    <PageShell title="配置中心" description="在同一页面管理配置组合和配置项。">
      {content}
    </PageShell>
  );
}

export default ConfigCenter;
