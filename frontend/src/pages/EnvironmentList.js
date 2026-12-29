import React, { useCallback, useEffect, useState } from 'react';
import {
  Button,
  Col,
  Form,
  Input,
  InputNumber,
  Modal,
  Row,
  Select,
  Space,
  Switch,
  Table,
  Tag,
  Alert,
  Descriptions,
  message,
} from 'antd';
import {
  EyeOutlined,
  PlusOutlined,
  ReloadOutlined,
  RollbackOutlined,
  SyncOutlined,
} from '@ant-design/icons';
import { environmentApi, projectApi } from '../api/api';
import { DataTable, FilterBar, PageShell, SectionCard, StatusTag } from '../components';
import { spacing } from '../theme/tokens';
import { ENV_LABELS, getErrorMessage } from '../utils/labels';


function EnvironmentList({ projectId: fixedProjectId, embedded = false }) {
  const [form] = Form.useForm();
  const [syncForm] = Form.useForm();
  const [projects, setProjects] = useState([]);
  const [environments, setEnvironments] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [syncOpen, setSyncOpen] = useState(false);
  const [syncPlan, setSyncPlan] = useState(null);
  const [syncRecords, setSyncRecords] = useState([]);
  const [syncLoading, setSyncLoading] = useState(false);
  const [editing, setEditing] = useState(null);
  const watchedProjectId = Form.useWatch('project_id', form);
  const projectId = fixedProjectId || watchedProjectId;

  const fetchProjects = useCallback(async () => {
    if (fixedProjectId) {
      form.setFieldValue('project_id', fixedProjectId);
      return;
    }
    try {
      const res = await projectApi.list({ page: 1, page_size: 100 });
      const items = res.data.items || [];
      setProjects(items);
      if (!form.getFieldValue('project_id') && items.length > 0) {
        form.setFieldValue('project_id', items[0].id);
      }
    } catch (error) {
      message.error(getErrorMessage(error, '获取项目失败'));
    }
  }, [fixedProjectId, form]);

  const fetchEnvironments = useCallback(async () => {
    const selected = form.getFieldValue('project_id');
    if (!selected) {
      setEnvironments([]);
      return;
    }
    setLoading(true);
    try {
      const res = await environmentApi.listByProject(selected, { page: 1, page_size: 100 });
      setEnvironments(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取环境列表失败'));
    } finally {
      setLoading(false);
    }
  }, [form]);

  const fetchSyncRecords = useCallback(async () => {
    const selected = form.getFieldValue('project_id');
    if (!selected) {
      setSyncRecords([]);
      return;
    }
    try {
      const res = await environmentApi.syncRecords(selected, { page: 1, page_size: 20 });
      setSyncRecords(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取同步记录失败'));
    }
  }, [form]);

  useEffect(() => {
    fetchProjects();
  }, [fetchProjects]);

  useEffect(() => {
    if (projectId) {
      fetchEnvironments();
      fetchSyncRecords();
    }
  }, [fetchEnvironments, fetchSyncRecords, projectId]);

  const handleSubmit = async (values) => {
    try {
      if (editing) {
        await environmentApi.update(editing.id, values);
        message.success('环境已更新');
      } else {
        await environmentApi.create(values.project_id, values);
        message.success('环境已创建');
      }
      setModalOpen(false);
      fetchEnvironments();
    } catch (error) {
      message.error(getErrorMessage(error, '保存环境失败'));
    }
  };

  const handleSync = async (values, force = false) => {
    setSyncLoading(true);
    try {
      const res = await environmentApi.sync(values.project_id, { ...values, force });
      message.success(`同步完成：新增 ${res.data.created}，更新 ${res.data.updated}`);
      setSyncOpen(false);
      setSyncPlan(null);
      await fetchSyncRecords();
    } catch (error) {
      message.error(getErrorMessage(error, '环境同步失败'));
    } finally {
      setSyncLoading(false);
    }
  };

  const handlePreview = async () => {
    const values = syncForm.getFieldsValue();
    if (!values.project_id || !values.source_environment || !values.target_environment) {
      message.warning('请先选择源环境和目标环境');
      return;
    }
    setSyncLoading(true);
    try {
      const res = await environmentApi.syncPreview(values.project_id, values);
      setSyncPlan(res.data);
    } catch (error) {
      message.error(getErrorMessage(error, '同步预览失败'));
    } finally {
      setSyncLoading(false);
    }
  };

  const rollbackSync = async (record) => {
    Modal.confirm({
      title: '回滚同步',
      content: `确认将 ${record.target_environment} 回滚到同步前状态吗？`,
      onOk: async () => {
        try {
          await environmentApi.rollbackSync(record.id);
          message.success('环境同步已回滚');
          await Promise.all([fetchEnvironments(), fetchSyncRecords()]);
        } catch (error) {
          message.error(getErrorMessage(error, '回滚失败'));
        }
      },
    });
  };

  const handleDelete = (record) => {
    Modal.confirm({
      title: '删除环境',
      content: `确认删除环境 ${record.name} 吗？`,
      onOk: async () => {
        try {
          await environmentApi.delete(record.id);
          message.success('环境已删除');
          fetchEnvironments();
        } catch (error) {
          message.error(getErrorMessage(error, '删除失败'));
        }
      },
    });
  };

  const columns = [
    { title: '排序', dataIndex: 'sort', key: 'sort', width: 80 },
    { title: '编码', dataIndex: 'code', key: 'code', render: (value) => ENV_LABELS[value] || value },
    { title: '名称', dataIndex: 'name', key: 'name' },
    { title: '状态', dataIndex: 'status', key: 'status', render: (value) => <StatusTag value={value} label={value === 'active' ? '启用' : value} /> },
    { title: '默认', dataIndex: 'is_default', key: 'is_default', render: (value) => value ? <Tag color="blue">默认</Tag> : '-' },
    {
      title: '操作',
      key: 'actions',
      render: (_, record) => (
        <Space>
          <Button type="link" onClick={() => {
            setEditing(record);
            form.setFieldsValue({ ...record });
            setModalOpen(true);
          }}>编辑</Button>
          <Button danger type="link" onClick={() => handleDelete(record)}>删除</Button>
        </Space>
      ),
    },
  ];

  const content = (
    <>
      <Space wrap style={{ marginBottom: spacing.md }}>
        <Button icon={<ReloadOutlined />} onClick={() => { fetchEnvironments(); fetchSyncRecords(); }}>刷新</Button>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => {
          setEditing(null);
          form.setFieldsValue({ status: 'active', sort: 100, is_default: false });
          setModalOpen(true);
        }}>创建环境</Button>
        <Button icon={<SyncOutlined />} onClick={() => {
          syncForm.setFieldsValue({ project_id: projectId });
          setSyncOpen(true);
        }}>跨环境同步</Button>
      </Space>
      {!fixedProjectId && (
        <FilterBar>
          <Form form={form} layout="inline">
            <Form.Item name="project_id" label="项目" rules={[{ required: true }]}>
              <Select
                showSearch
                optionFilterProp="label"
                style={{ width: 280 }}
                options={projects.map((item) => ({ value: item.id, label: item.name }))}
              />
            </Form.Item>
          </Form>
        </FilterBar>
      )}
      <Form form={form} hidden><Form.Item name="project_id"><Input /></Form.Item></Form>
      <SectionCard title="环境列表" style={{ marginBottom: spacing.md }}>
        <DataTable loading={loading} columns={columns} dataSource={environments} pagination={false} />
      </SectionCard>

      <SectionCard title="同步记录">
        <Table
          rowKey="id"
          size="small"
          dataSource={syncRecords}
          pagination={{ pageSize: 10 }}
          columns={[
            { title: '时间', dataIndex: 'created_at', key: 'created_at', render: (v) => new Date(v).toLocaleString() },
            { title: '源环境', dataIndex: 'source_environment', key: 'source' },
            { title: '目标环境', dataIndex: 'target_environment', key: 'target' },
            { title: '新增', dataIndex: 'created_count', key: 'created' },
            { title: '更新', dataIndex: 'updated_count', key: 'updated' },
            {
              title: '状态',
              dataIndex: 'status',
              key: 'status',
              render: (value) => <StatusTag value={value} label={value === 'applied' ? '已应用' : '已回滚'} />,
            },
            {
              title: '操作',
              key: 'actions',
              render: (_, record) => record.status === 'applied' ? (
                <Button danger size="small" icon={<RollbackOutlined />} onClick={() => rollbackSync(record)}>回滚</Button>
              ) : null,
            },
          ]}
        />
      </SectionCard>

      <Modal title={editing ? '编辑环境' : '创建环境'} open={modalOpen} onCancel={() => setModalOpen(false)} onOk={() => form.submit()}>
        <Form form={form} layout="vertical" onFinish={handleSubmit}>
          <Form.Item name="project_id" hidden><Input /></Form.Item>
          <Form.Item name="code" label="环境编码" rules={[{ required: true }]}><Input placeholder="production" /></Form.Item>
          <Form.Item name="name" label="环境名称" rules={[{ required: true }]}><Input placeholder="生产环境" /></Form.Item>
          <Form.Item name="description" label="描述"><Input.TextArea /></Form.Item>
          <Row gutter={12}>
            <Col span={12}><Form.Item name="sort" label="排序"><InputNumber style={{ width: '100%' }} /></Form.Item></Col>
            <Col span={12}><Form.Item name="is_default" label="默认环境" valuePropName="checked"><Switch /></Form.Item></Col>
          </Row>
        </Form>
      </Modal>

      <Modal
        title="跨环境同步"
        open={syncOpen}
        width={900}
        onCancel={() => {
          setSyncOpen(false);
          setSyncPlan(null);
        }}
        footer={[
          <Button key="preview" icon={<EyeOutlined />} loading={syncLoading} onClick={handlePreview}>预览差异</Button>,
          <Button key="cancel" onClick={() => setSyncOpen(false)}>取消</Button>,
          <Button
            key="apply"
            type="primary"
            loading={syncLoading}
            disabled={!syncPlan}
            onClick={() => handleSync(syncForm.getFieldsValue(), syncPlan.summary.conflict > 0)}
          >
            {syncPlan?.summary?.conflict > 0 ? '强制应用冲突' : '应用同步'}
          </Button>,
        ]}
      >
        <Form form={syncForm} layout="vertical">
          <Form.Item name="project_id" hidden><Input /></Form.Item>
          <Row gutter={12}>
            <Col span={12}>
              <Form.Item name="source_environment" label="源环境" rules={[{ required: true }]}>
                <Select options={environments.map((item) => ({ value: item.code, label: item.name }))} />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="target_environment" label="目标环境" rules={[{ required: true }]}>
                <Select options={environments.map((item) => ({ value: item.code, label: item.name }))} />
              </Form.Item>
            </Col>
          </Row>
        </Form>
        {syncPlan && (
          <>
            <Descriptions size="small" column={5} style={{ marginBottom: 16 }}>
              <Descriptions.Item label="资源">{syncPlan.summary.total}</Descriptions.Item>
              <Descriptions.Item label="新增">{syncPlan.summary.created}</Descriptions.Item>
              <Descriptions.Item label="更新">{syncPlan.summary.updated}</Descriptions.Item>
              <Descriptions.Item label="无变化">{syncPlan.summary.unchanged}</Descriptions.Item>
              <Descriptions.Item label="冲突">
                <Tag color={syncPlan.summary.conflict > 0 ? 'red' : 'green'}>{syncPlan.summary.conflict}</Tag>
              </Descriptions.Item>
            </Descriptions>
            {syncPlan.summary.conflict > 0 && (
              <Alert
                type="warning"
                showIcon
                message="目标环境存在冲突变更，强制应用会覆盖目标差异"
                style={{ marginBottom: 16 }}
              />
            )}
            <Table
              rowKey={(row) => `${row.resource}-${row.key}`}
              size="small"
              pagination={false}
              dataSource={syncPlan.conflicts.length ? syncPlan.conflicts : [...syncPlan.configs, ...syncPlan.strategies]}
              expandable={{
                expandedRowRender: (row) => (
                  <Table
                    rowKey="field"
                    size="small"
                    pagination={false}
                    dataSource={row.changes || []}
                    columns={[
                      { title: '字段', dataIndex: 'field', key: 'field' },
                      { title: '源值', dataIndex: 'source', key: 'source', render: (v) => String(v) },
                      { title: '目标值', dataIndex: 'target', key: 'target', render: (v) => String(v) },
                      { title: '类型', dataIndex: 'kind', key: 'kind' },
                    ]}
                  />
                ),
                rowExpandable: (row) => Array.isArray(row.changes) && row.changes.length > 0,
              }}
              columns={[
                { title: '资源', dataIndex: 'resource', key: 'resource' },
                { title: '标识', dataIndex: 'key', key: 'key' },
                { title: '名称', dataIndex: 'name', key: 'name' },
                {
                  title: '动作',
                  dataIndex: 'action',
                  key: 'action',
                  render: (value) => <Tag color={value === 'conflict' ? 'red' : value === 'create' ? 'blue' : 'gold'}>{value}</Tag>,
                },
              ]}
            />
          </>
        )}
      </Modal>
    </>
  );

  if (embedded) return content;

  return (
    <PageShell title="环境管理" description="管理项目环境、跨环境差异预览、同步记录和回滚。">
      {content}
    </PageShell>
  );
}

export default EnvironmentList;
