import React, { useCallback, useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { Button, Col, Input, Modal, Row, Space, Typography, message } from 'antd';
import { DataTable, PageShell, SectionCard, StatusTag } from '../components';
import ConfigItemList from './ConfigItemList';
import { aiApi, configGroupApi, configItemApi } from '../api/api';
import { getErrorMessage } from '../utils/labels';
import { spacing } from '../theme/tokens';

const { Text } = Typography;

function ConfigCenter({ projectId: fixedProjectId, embedded = false }) {
  const routeParams = useParams();
  const projectId = fixedProjectId || routeParams.projectId;
  const [groups, setGroups] = useState([]);
  const [selectedGroup, setSelectedGroup] = useState(null);
  const [loading, setLoading] = useState(false);
  const [proposalOpen, setProposalOpen] = useState(false);
  const [proposalInstruction, setProposalInstruction] = useState('');
  const [proposal, setProposal] = useState(null);
  const [proposalLoading, setProposalLoading] = useState(false);
  const [proposalSaving, setProposalSaving] = useState(false);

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

  const generateProposal = async () => {
    if (!selectedGroup) {
      message.warning('请先选择配置组合');
      return;
    }
    if (!proposalInstruction.trim()) {
      message.warning('请输入配置需求');
      return;
    }
    setProposalLoading(true);
    setProposal(null);
    try {
      const res = await aiApi.configProposal({
        project_id: projectId,
        group_id: selectedGroup.id,
        environment: 'production',
        instruction: proposalInstruction.trim(),
      });
      setProposal(res.data);
    } catch (error) {
      message.error(getErrorMessage(error, '生成配置提案失败'));
    } finally {
      setProposalLoading(false);
    }
  };

  const saveProposalAsDraft = async () => {
    if (!proposal || !selectedGroup) return;
    setProposalSaving(true);
    try {
      await configItemApi.create(selectedGroup.id, {
        key: proposal.key,
        value_type: proposal.value_type,
        default_value: proposal.default_value,
        description: proposal.description,
      });
      message.success('已创建配置项草稿，请到配置项列表继续编辑/审批');
      setProposalOpen(false);
      setProposal(null);
    } catch (error) {
      message.error(getErrorMessage(error, '创建配置项草稿失败'));
    } finally {
      setProposalSaving(false);
    }
  };

  const openProposal = () => {
    setProposalOpen(true);
    setProposal(null);
    setProposalInstruction('');
  };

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
          extra={<Button onClick={openProposal} disabled={!selectedGroup}>AI 配置提案</Button>}
        >
          {selectedGroup ? (
            <ConfigItemList groupId={selectedGroup.id} embedded />
          ) : <Space><Text type="secondary">暂无配置组合</Text></Space>}
        </SectionCard>
      </Col>

      <Modal
        title="AI 配置提案"
        open={proposalOpen}
        onCancel={() => setProposalOpen(false)}
        footer={proposal ? [
          <Button key="cancel" onClick={() => setProposalOpen(false)}>取消</Button>,
          <Button key="save" type="primary" loading={proposalSaving} onClick={saveProposalAsDraft}>创建草稿（仍需审批）</Button>,
        ] : null}
      >
        <Space direction="vertical" size={12} style={{ width: '100%' }}>
          <Input.TextArea
            rows={4}
            value={proposalInstruction}
            onChange={(e) => setProposalInstruction(e.target.value)}
            placeholder="例如：新增一个首页促销开关，默认关闭，布尔类型"
          />
          <Button type="primary" loading={proposalLoading} onClick={generateProposal}>生成提案</Button>
          {proposal && (
            <div style={{ background: '#F8FAFC', border: '1px solid #E4E7EC', borderRadius: 8, padding: 12 }}>
              <div><b>动作：</b>{proposal.action}</div>
              <div><b>Key：</b>{proposal.key}</div>
              <div><b>类型：</b>{proposal.value_type}</div>
              <div><b>默认值：</b>{proposal.default_value}</div>
              <div><b>描述：</b>{proposal.description}</div>
              <div style={{ marginTop: 8 }}><b>理由：</b>{proposal.rationale}</div>
            </div>
          )}
        </Space>
      </Modal>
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
