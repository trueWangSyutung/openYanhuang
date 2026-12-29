import React, { useState, useEffect, useCallback } from 'react';
import {
  Alert,
  Table,
  Button,
  Space,
  Modal,
  Input,
  message,
  Tag,
  Tabs,
} from 'antd';
import {
  CheckCircleOutlined,
  CloseCircleOutlined,
  CommentOutlined,
  DiffOutlined,
  ReloadOutlined,
} from '@ant-design/icons';
import { aiApi, approvalApi } from '../api/api';
import { AIMarkdown, DataTable, PageShell, SectionCard, StatusTag } from '../components';
import { useAuthStore } from '../stores/auth';
import { hasPermission } from '../utils/permissions';
import {
  APPROVAL_STATUS_LABELS,
  APPROVAL_TYPE_LABELS,
  ENV_COLORS,
  ENV_LABELS,
  PRIORITY_COLORS,
  PRIORITY_LABELS,
  getErrorMessage,
} from '../utils/labels';


function ApprovalList({ projectId: fixedProjectId, embedded = false }) {
  const [approvals, setApprovals] = useState([]);
  const [loading, setLoading] = useState(false);
  const [activeTab, setActiveTab] = useState(fixedProjectId ? 'project' : 'pending');
  const [commentModalVisible, setCommentModalVisible] = useState(false);
  const [selectedTicket, setSelectedTicket] = useState(null);
  const [comment, setComment] = useState('');
  const [actionModalVisible, setActionModalVisible] = useState(false);
  const [actionType, setActionType] = useState('approve');
  const [actionTicket, setActionTicket] = useState(null);
  const [actionComment, setActionComment] = useState('');
  const [actionSubmitting, setActionSubmitting] = useState(false);
  const [diffModalVisible, setDiffModalVisible] = useState(false);
  const [diffItems, setDiffItems] = useState([]);
  const [diffLoading, setDiffLoading] = useState(false);
  const [diffTicketId, setDiffTicketId] = useState(null);
  const [aiSummary, setAiSummary] = useState(null);
  const [aiSummaryLoading, setAiSummaryLoading] = useState(false);
  const [aiSummaryError, setAiSummaryError] = useState('');
  const { user } = useAuthStore();
  const canApprove = hasPermission(user, 'approval', 'approve');
  const canReject = hasPermission(user, 'approval', 'reject');

  const fetchApprovals = useCallback(async () => {
    setLoading(true);
    try {
      let res;
      if (fixedProjectId) {
        res = await approvalApi.listByProject(fixedProjectId, { page: 1, page_size: 100 });
      } else if (activeTab === 'pending') {
        res = await approvalApi.listPending({ page: 1, page_size: 100 });
      } else {
        res = await approvalApi.listMy({ page: 1, page_size: 100 });
      }
      setApprovals(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取审批列表失败'));
    } finally {
      setLoading(false);
    }
  }, [activeTab, fixedProjectId]);

  useEffect(() => {
    fetchApprovals();
  }, [fetchApprovals]);

  const openActionModal = (record, type) => {
    setActionTicket(record);
    setActionType(type);
    setActionComment('');
    setActionModalVisible(true);
  };

  const handleSubmitAction = async () => {
    if (!actionTicket) return;
    if (actionType === 'reject' && !actionComment.trim()) {
      message.warning('请填写驳回原因');
      return;
    }
    setActionSubmitting(true);
    try {
      if (actionType === 'approve') {
        await approvalApi.approve(actionTicket.id, { comment: actionComment.trim() });
        message.success('审批通过');
      } else {
        await approvalApi.reject(actionTicket.id, { comment: actionComment.trim() });
        message.success('已驳回');
      }
      setActionModalVisible(false);
      fetchApprovals();
    } catch (error) {
      message.error(getErrorMessage(error, '操作失败'));
    } finally {
      setActionSubmitting(false);
    }
  };

  const handleComment = (record) => {
    setSelectedTicket(record);
    setComment('');
    setCommentModalVisible(true);
  };

  const handleSubmitComment = async () => {
    if (!comment.trim()) {
      message.warning('请输入评论内容');
      return;
    }
    try {
      await approvalApi.comment(selectedTicket.id, { comment: comment.trim() });
      message.success('评论成功');
      setCommentModalVisible(false);
      fetchApprovals();
    } catch (error) {
      message.error(getErrorMessage(error, '评论失败'));
    }
  };

  const openFieldDiff = async (record) => {
    setDiffModalVisible(true);
    setDiffLoading(true);
    setDiffItems([]);
    setDiffTicketId(record.id);
    setAiSummary(null);
    setAiSummaryError('');
    try {
      const res = await approvalApi.fieldDiff(record.id);
      setDiffItems(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取字段差异失败'));
    } finally {
      setDiffLoading(false);
    }
  };

  const generateApprovalSummary = async () => {
    if (!diffTicketId) return;
    setAiSummaryLoading(true);
    setAiSummaryError('');
    try {
      const res = await aiApi.approvalSummary(diffTicketId);
      setAiSummary(res.data);
    } catch (error) {
      setAiSummaryError(error?.response?.data?.error || error.message || 'AI 摘要不可用');
    } finally {
      setAiSummaryLoading(false);
    }
  };

  const columns = [
    {
      title: '类型',
      dataIndex: 'type',
      key: 'type',
      render: (text) => APPROVAL_TYPE_LABELS[text] || text,
    },
    {
      title: '环境',
      dataIndex: 'environment',
      key: 'environment',
      render: (text) => (
        <Tag color={ENV_COLORS[text]}>{ENV_LABELS[text] || text}</Tag>
      ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (text) => <StatusTag value={text} label={APPROVAL_STATUS_LABELS[text] || text} />,
    },
    {
      title: '优先级',
      dataIndex: 'priority',
      key: 'priority',
      render: (text) => (
        <Tag color={PRIORITY_COLORS[text]}>{PRIORITY_LABELS[text] || text}</Tag>
      ),
    },
    {
      title: '提交原因',
      dataIndex: 'submit_reason',
      key: 'submit_reason',
      ellipsis: true,
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      render: (text) => new Date(text).toLocaleString(),
    },
    {
      title: '操作',
      key: 'action',
      render: (_, record) => (
        <Space>
          {record.status === 'pending' && activeTab === 'pending' && (
            <>
              {canApprove && (
                <Button
                  type="link"
                  icon={<CheckCircleOutlined />}
                  onClick={() => openActionModal(record, 'approve')}
                >
                  通过
                </Button>
              )}
              {canReject && (
                <Button
                  type="link"
                  danger
                  icon={<CloseCircleOutlined />}
                  onClick={() => openActionModal(record, 'reject')}
                >
                  驳回
                </Button>
              )}
            </>
          )}
          <Button
            type="link"
            icon={<DiffOutlined />}
            onClick={() => openFieldDiff(record)}
          >
            字段差异
          </Button>
          <Button
            type="link"
            icon={<CommentOutlined />}
            onClick={() => handleComment(record)}
          >
            评论
          </Button>
        </Space>
      ),
    },
  ];

  const tabItems = fixedProjectId ? [
    { key: 'project', label: '项目审批' },
  ] : [
    {
      key: 'pending',
      label: '待我审批',
    },
    {
      key: 'my',
      label: '我发起的',
    },
  ];

  const content = (
    <>
      <Tabs activeKey={activeTab} onChange={setActiveTab} items={tabItems} />
      <SectionCard>
        <DataTable columns={columns} dataSource={approvals} loading={loading} />
      </SectionCard>

      <Modal
        title="字段级变更审查"
        open={diffModalVisible}
        onCancel={() => setDiffModalVisible(false)}
        footer={<Button onClick={() => setDiffModalVisible(false)}>关闭</Button>}
        width={900}
      >
        <Space direction="vertical" size={12} style={{ width: '100%' }}>
          <Button type="primary" loading={aiSummaryLoading} onClick={generateApprovalSummary}>生成 AI 变更摘要</Button>
          {aiSummaryError && (
            <Alert type="warning" showIcon message="AI 摘要暂不可用" description={`${aiSummaryError}。字段级 diff 仍可正常审查。`} />
          )}
          {aiSummary && (
            <>
              {aiSummary.fallback && <Alert type="info" showIcon message="AI Provider 不可用，已降级为本地规则摘要" />}
              <AIMarkdown content={aiSummary.markdown} />
            </>
          )}
        </Space>
        <Table
          rowKey="field"
          loading={diffLoading}
          dataSource={diffItems}
          pagination={false}
          columns={[
            { title: '字段', dataIndex: 'field', key: 'field' },
            { title: '变更前', dataIndex: 'before', key: 'before', render: (value) => value || '-' },
            { title: '变更后', dataIndex: 'after', key: 'after', render: (value) => value || '-' },
            { title: '类型', dataIndex: 'kind', key: 'kind', render: (value) => <Tag>{value}</Tag> },
          ]}
        />
      </Modal>

      <Modal
        title={actionType === 'approve' ? '通过审批' : '驳回审批'}
        open={actionModalVisible}
        onCancel={() => setActionModalVisible(false)}
        onOk={handleSubmitAction}
        okText={actionType === 'approve' ? '确认通过' : '确认驳回'}
        okButtonProps={{ danger: actionType === 'reject' }}
        confirmLoading={actionSubmitting}
      >
        <Input.TextArea
          value={actionComment}
          onChange={(e) => setActionComment(e.target.value)}
          placeholder={
            actionType === 'reject' ? '请输入驳回原因' : '可填写审批意见（可选）'
          }
          rows={4}
        />
      </Modal>

      <Modal
        title="添加评论"
        open={commentModalVisible}
        onCancel={() => setCommentModalVisible(false)}
        onOk={handleSubmitComment}
      >
        <Input.TextArea
          value={comment}
          onChange={(e) => setComment(e.target.value)}
          placeholder="请输入评论"
          rows={4}
        />
      </Modal>
    </>
  );

  if (embedded) return content;

  return (
    <PageShell
      title="审批中心"
      description="按流程节点审查字段级变更，并在通过或驳回前确认风险。"
      actions={<Button icon={<ReloadOutlined />} onClick={fetchApprovals}>刷新</Button>}
    >
      {content}
    </PageShell>
  );
}

export default ApprovalList;
