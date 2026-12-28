import React, { useState, useEffect, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Table,
  Button,
  Space,
  Modal,
  Form,
  Input,
  message,
  Typography,
  Tag,
  Tooltip,
} from 'antd';
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  ReloadOutlined,
  CopyOutlined,
  PlayCircleOutlined,
  StopOutlined,
} from '@ant-design/icons';
import { appApi } from '../api/api';
import { APP_STATUS_LABELS, getErrorMessage } from '../utils/labels';

const { Title, Text } = Typography;

function AppList() {
  const { projectId } = useParams();
  const navigate = useNavigate();
  const [apps, setApps] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingApp, setEditingApp] = useState(null);
  const [secretModalVisible, setSecretModalVisible] = useState(false);
  const [appSecret, setAppSecret] = useState('');
  const [form] = Form.useForm();

  const fetchApps = useCallback(async () => {
    setLoading(true);
    try {
      const res = await appApi.listByProject(projectId, {
        page: 1,
        page_size: 100,
      });
      setApps(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取应用列表失败'));
    } finally {
      setLoading(false);
    }
  }, [projectId]);

  useEffect(() => {
    fetchApps();
  }, [fetchApps]);

  const handleCreate = () => {
    setEditingApp(null);
    form.resetFields();
    setModalVisible(true);
  };

  const handleEdit = (record) => {
    setEditingApp(record);
    form.setFieldsValue(record);
    setModalVisible(true);
  };

  const handleDelete = async (id) => {
    Modal.confirm({
      title: '确认删除',
      content: '确定要删除该应用吗？删除后App Key将失效。',
      onOk: async () => {
        try {
          await appApi.delete(id);
          message.success('删除成功');
          fetchApps();
        } catch (error) {
          message.error(getErrorMessage(error, '删除失败'));
        }
      },
    });
  };

  const handleSubmit = async (values) => {
    try {
      if (editingApp) {
        await appApi.update(editingApp.id, values);
        message.success('更新成功');
      } else {
        const res = await appApi.create({
          ...values,
          project_id: projectId,
        });
        message.success('创建成功');
        // 显示App Secret
        if (res.data.app_secret) {
          setAppSecret(res.data.app_secret);
          setSecretModalVisible(true);
        }
      }
      setModalVisible(false);
      fetchApps();
    } catch (error) {
      message.error(getErrorMessage(error, '操作失败'));
    }
  };

  const handleToggleStatus = async (record) => {
    const nextStatus = record.status === 'active' ? 'disabled' : 'active';
    try {
      await appApi.updateStatus(record.id, nextStatus);
      message.success(nextStatus === 'active' ? '应用已启用' : '应用已禁用');
      fetchApps();
    } catch (error) {
      message.error(getErrorMessage(error, '更新状态失败'));
    }
  };

  const handleRegenerateKey = async (id) => {
    Modal.confirm({
      title: '确认重新生成',
      content: '重新生成App Key后，旧的Key将立即失效，确定继续吗？',
      onOk: async () => {
        try {
          const res = await appApi.regenerateAppKey(id);
          message.success('重新生成成功');
          setAppSecret(res.data.app_secret);
          setSecretModalVisible(true);
          fetchApps();
        } catch (error) {
          message.error(getErrorMessage(error, '重新生成失败'));
        }
      },
    });
  };

  const copyToClipboard = (text) => {
    navigator.clipboard.writeText(text).then(() => {
      message.success('已复制到剪贴板');
    });
  };

  const columns = [
    {
      title: '应用名称',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '包名',
      dataIndex: 'package_name',
      key: 'package_name',
      render: (text) => <Text code>{text}</Text>,
    },
    {
      title: 'App Key',
      dataIndex: 'app_key',
      key: 'app_key',
      render: (text) => (
        <Space>
          <Text code style={{ maxWidth: 200, overflow: 'hidden', textOverflow: 'ellipsis' }}>
            {text}
          </Text>
          <Tooltip title="复制">
            <Button
              type="text"
              icon={<CopyOutlined />}
              size="small"
              onClick={() => copyToClipboard(text)}
            />
          </Tooltip>
        </Space>
      ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (text) => (
        <Tag color={text === 'active' ? 'green' : 'red'}>
          {APP_STATUS_LABELS[text] || text}
        </Tag>
      ),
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
          <Button
            type="link"
            icon={record.status === 'active' ? <StopOutlined /> : <PlayCircleOutlined />}
            onClick={() => handleToggleStatus(record)}
          >
            {record.status === 'active' ? '禁用' : '启用'}
          </Button>
          <Button
            type="link"
            icon={<ReloadOutlined />}
            onClick={() => handleRegenerateKey(record.id)}
          >
            重新生成Key
          </Button>
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
          >
            编辑
          </Button>
          <Button
            type="link"
            danger
            icon={<DeleteOutlined />}
            onClick={() => handleDelete(record.id)}
          >
            删除
          </Button>
        </Space>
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
        <Title level={4}>应用管理</Title>
        <Space>
          <Button onClick={() => navigate(`/projects/${projectId}`)}>
            返回项目
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleCreate}>
            创建应用
          </Button>
        </Space>
      </div>

      <div style={{ marginBottom: 16, padding: 16, background: '#f5f5f5', borderRadius: 8 }}>
        <Text type="secondary">
          应用用于客户端SDK接入。每个应用拥有唯一的App Key，客户端需要使用App Key和包名来获取配置。
        </Text>
      </div>

      <Table
        columns={columns}
        dataSource={apps}
        loading={loading}
        rowKey="id"
      />

      <Modal
        title={editingApp ? '编辑应用' : '创建应用'}
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        onOk={() => form.submit()}
      >
        <Form form={form} onFinish={handleSubmit} layout="vertical">
          <Form.Item
            name="name"
            label="应用名称"
            rules={[{ required: true, message: '请输入应用名称' }]}
          >
            <Input placeholder="请输入应用名称" />
          </Form.Item>
          <Form.Item
            name="package_name"
            label="包名"
            rules={[
              { required: true, message: '请输入包名' },
              {
                pattern: /^[a-z][a-z0-9]*(\.[a-z][a-z0-9]*)+$/,
                message: '包名格式不正确（如 com.example.app）',
              },
            ]}
          >
            <Input placeholder="请输入包名（如 com.example.app）" disabled={!!editingApp} />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea placeholder="请输入应用描述" />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="App Secret"
        open={secretModalVisible}
        onCancel={() => setSecretModalVisible(false)}
        footer={[
          <Button
            key="copy"
            type="primary"
            onClick={() => {
              copyToClipboard(appSecret);
              setSecretModalVisible(false);
            }}
          >
            复制并关闭
          </Button>,
        ]}
      >
        <div style={{ marginBottom: 16 }}>
          <Text type="warning">
            请妥善保管App Secret，此密钥只会显示一次！
          </Text>
        </div>
        <div style={{ padding: 16, background: '#f5f5f5', borderRadius: 8 }}>
          <Text code copyable>{appSecret}</Text>
        </div>
      </Modal>
    </div>
  );
}

export default AppList;