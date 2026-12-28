import React, { useCallback, useEffect, useState } from 'react';
import {
  Button,
  Card,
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
  Typography,
  message,
} from 'antd';
import { PlusOutlined, ReloadOutlined, SyncOutlined } from '@ant-design/icons';
import { environmentApi, projectApi } from '../api/api';
import { ENV_LABELS, getErrorMessage } from '../utils/labels';

const { Title } = Typography;

function EnvironmentList() {
  const [form] = Form.useForm();
  const [syncForm] = Form.useForm();
  const [projects, setProjects] = useState([]);
  const [environments, setEnvironments] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [syncOpen, setSyncOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const projectId = Form.useWatch('project_id', form);

  const fetchProjects = useCallback(async () => {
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
  }, [form]);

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

  useEffect(() => {
    fetchProjects();
  }, [fetchProjects]);

  useEffect(() => {
    if (projectId) {
      fetchEnvironments();
    }
  }, [fetchEnvironments, projectId]);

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

  const handleSync = async (values) => {
    try {
      const res = await environmentApi.sync(values.project_id, values);
      message.success(`同步完成：新增 ${res.data.created}，更新 ${res.data.updated}`);
      setSyncOpen(false);
    } catch (error) {
      message.error(getErrorMessage(error, '环境同步失败'));
    }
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
    { title: '状态', dataIndex: 'status', key: 'status', render: (value) => <Tag color={value === 'active' ? 'green' : 'red'}>{value}</Tag> },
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

  return (
    <div>
      <Title level={4}>环境管理</Title>
      <Card style={{ marginBottom: 16 }}>
        <Form form={form} layout="inline">
          <Form.Item name="project_id" label="项目" rules={[{ required: true }]}>
            <Select
              showSearch
              optionFilterProp="label"
              style={{ width: 260 }}
              options={projects.map((item) => ({ value: item.id, label: item.name }))}
            />
          </Form.Item>
          <Form.Item>
            <Space>
              <Button icon={<ReloadOutlined />} onClick={fetchEnvironments}>刷新</Button>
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
          </Form.Item>
        </Form>
      </Card>
      <Table rowKey="id" loading={loading} columns={columns} dataSource={environments} pagination={false} />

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

      <Modal title="跨环境同步" open={syncOpen} onCancel={() => setSyncOpen(false)} onOk={() => syncForm.submit()}>
        <Form form={syncForm} layout="vertical" onFinish={handleSync}>
          <Form.Item name="project_id" hidden><Input /></Form.Item>
          <Form.Item name="source_environment" label="源环境" rules={[{ required: true }]}>
            <Select options={environments.map((item) => ({ value: item.code, label: item.name }))} />
          </Form.Item>
          <Form.Item name="target_environment" label="目标环境" rules={[{ required: true }]}>
            <Select options={environments.map((item) => ({ value: item.code, label: item.name }))} />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

export default EnvironmentList;
