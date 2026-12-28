import React, { useState, useEffect, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Table,
  Button,
  Space,
  Modal,
  Form,
  Input,
  Select,
  message,
  Typography,
  Tag,
  Drawer,
  Timeline,
} from 'antd';
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  HistoryOutlined,
  RollbackOutlined,
  CheckCircleOutlined,
  InboxOutlined,
} from '@ant-design/icons';
import { configItemApi } from '../api/api';
import {
  CHANGE_TYPE_LABELS,
  CONFIG_ITEM_STATUS_COLORS,
  CONFIG_ITEM_STATUS_LABELS,
  VALUE_TYPE_LABELS,
  getErrorMessage,
} from '../utils/labels';

const { Title } = Typography;

function ConfigItemList() {
  const { groupId } = useParams();
  const navigate = useNavigate();
  const [items, setItems] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingItem, setEditingItem] = useState(null);
  const [versionsDrawerVisible, setVersionsDrawerVisible] = useState(false);
  const [versions, setVersions] = useState([]);
  const [selectedItem, setSelectedItem] = useState(null);
  const [form] = Form.useForm();

  const fetchItems = useCallback(async () => {
    setLoading(true);
    try {
      const res = await configItemApi.listByGroup(groupId, {
        page: 1,
        page_size: 100,
      });
      setItems(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取配置项列表失败'));
    } finally {
      setLoading(false);
    }
  }, [groupId]);

  useEffect(() => {
    fetchItems();
  }, [fetchItems]);

  const handleCreate = () => {
    setEditingItem(null);
    form.resetFields();
    setModalVisible(true);
  };

  const handleEdit = (record) => {
    setEditingItem(record);
    form.setFieldsValue(record);
    setModalVisible(true);
  };

  const handleDelete = async (id) => {
    Modal.confirm({
      title: '确认删除',
      content: '确定要删除该配置项吗？',
      onOk: async () => {
        try {
          await configItemApi.delete(id);
          message.success('删除成功');
          fetchItems();
        } catch (error) {
          message.error(getErrorMessage(error, '删除失败'));
        }
      },
    });
  };

  const handleSubmit = async (values) => {
    try {
      if (editingItem) {
        await configItemApi.update(editingItem.id, {
          value: values.default_value,
          description: values.description,
          tags: values.tags,
          constraints: values.constraints,
        });
        message.success('变更已提交审批');
      } else {
        await configItemApi.create(groupId, values);
        message.success('创建成功');
      }
      setModalVisible(false);
      fetchItems();
    } catch (error) {
      message.error(getErrorMessage(error, '操作失败'));
    }
  };

  const handleShowVersions = async (record) => {
    setSelectedItem(record);
    try {
      const res = await configItemApi.getVersions(record.id, {
        page: 1,
        page_size: 50,
      });
      setVersions(res.data.items || []);
      setVersionsDrawerVisible(true);
    } catch (error) {
      message.error(getErrorMessage(error, '获取版本历史失败'));
    }
  };

  const handleRollback = async (versionId) => {
    Modal.confirm({
      title: '确认回滚',
      content: '确定要回滚到该版本吗？',
      onOk: async () => {
        try {
          await configItemApi.rollback(selectedItem.id, { version_id: versionId });
          message.success('回滚申请已提交审批');
          setVersionsDrawerVisible(false);
          fetchItems();
        } catch (error) {
          message.error(getErrorMessage(error, '回滚失败'));
        }
      },
    });
  };

  const handlePublish = async (record) => {
    try {
      await configItemApi.publish(record.id);
      message.success('配置项已发布');
      fetchItems();
    } catch (error) {
      message.error(getErrorMessage(error, '发布失败'));
    }
  };

  const handleArchive = (record) => {
    Modal.confirm({
      title: '归档配置项',
      content: `确认归档 ${record.key} 吗？归档后不再参与配置下发。`,
      onOk: async () => {
        try {
          await configItemApi.archive(record.id);
          message.success('配置项已归档');
          fetchItems();
        } catch (error) {
          message.error(getErrorMessage(error, '归档失败'));
        }
      },
    });
  };

  const columns = [
    {
      title: '配置键',
      dataIndex: 'key',
      key: 'key',
    },
    {
      title: '类型',
      dataIndex: 'value_type',
      key: 'value_type',
      render: (text) => <Tag>{VALUE_TYPE_LABELS[text] || text}</Tag>,
    },
    {
      title: '默认值',
      dataIndex: 'default_value',
      key: 'default_value',
    },
    {
      title: '描述',
      dataIndex: 'description',
      key: 'description',
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (text) => (
        <Tag color={CONFIG_ITEM_STATUS_COLORS[text]}>
          {CONFIG_ITEM_STATUS_LABELS[text] || text}
        </Tag>
      ),
    },
    {
      title: '操作',
      key: 'action',
      render: (_, record) => (
        <Space>
          <Button
            type="link"
            icon={<HistoryOutlined />}
            onClick={() => handleShowVersions(record)}
          >
            版本
          </Button>
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
          >
            编辑
          </Button>
          {record.status !== 'pending_review' && record.status !== 'published' && (
            <Button type="link" icon={<CheckCircleOutlined />} onClick={() => handlePublish(record)}>发布</Button>
          )}
          {record.status !== 'pending_review' && record.status !== 'archived' && (
            <Button type="link" icon={<InboxOutlined />} onClick={() => handleArchive(record)}>归档</Button>
          )}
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
        <Title level={4}>配置项管理</Title>
        <Space>
          <Button onClick={() => navigate(-1)}>返回</Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleCreate}>
            创建配置项
          </Button>
        </Space>
      </div>

      <Table
        columns={columns}
        dataSource={items}
        loading={loading}
        rowKey="id"
      />

      <Modal
        title={editingItem ? '编辑配置项' : '创建配置项'}
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        onOk={() => form.submit()}
        width={600}
      >
        <Form form={form} onFinish={handleSubmit} layout="vertical">
          <Form.Item
            name="key"
            label="配置键"
            rules={[{ required: true, message: '请输入配置键' }]}
          >
            <Input placeholder="请输入配置键（如：max_retry）" disabled={!!editingItem} />
          </Form.Item>
          <Form.Item
            name="value_type"
            label="类型"
            rules={[{ required: true, message: '请选择类型' }]}
          >
            <Select placeholder="请选择类型" disabled={!!editingItem}>
              <Select.Option value="number">数值型</Select.Option>
              <Select.Option value="string">字符串型</Select.Option>
              <Select.Option value="boolean">布尔型</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item
            name="default_value"
            label="默认值"
            rules={[{ required: true, message: '请输入默认值' }]}
          >
            <Input placeholder="请输入默认值" />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea placeholder="请输入描述" />
          </Form.Item>
          <Form.Item name="tags" label="标签">
            <Select mode="tags" placeholder="请输入标签" />
          </Form.Item>
        </Form>
      </Modal>

      <Drawer
        title="版本历史"
        placement="right"
        width={500}
        onClose={() => setVersionsDrawerVisible(false)}
        open={versionsDrawerVisible}
      >
        <Timeline
          items={versions.map((version) => ({
            children: (
              <div>
                <div>
                  <strong>版本 {version.version_number}</strong>
                  <Tag style={{ marginLeft: 8 }}>
                    {CHANGE_TYPE_LABELS[version.change_type] || version.change_type}
                  </Tag>
                </div>
                <div>值: {version.value}</div>
                <div style={{ color: '#999' }}>
                  {new Date(version.published_at).toLocaleString()}
                </div>
                <Button
                  type="link"
                  icon={<RollbackOutlined />}
                  onClick={() => handleRollback(version.id)}
                  style={{ padding: 0 }}
                >
                  回滚
                </Button>
              </div>
            ),
          }))}
        />
      </Drawer>
    </div>
  );
}

export default ConfigItemList;