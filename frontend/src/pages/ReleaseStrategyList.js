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
  InputNumber,
  Switch,
  message,
  Typography,
  Tag,
} from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons';
import { releaseStrategyApi, configGroupApi, ipGroupApi } from '../api/api';
import { ENV_COLORS, ENV_LABELS, getErrorMessage } from '../utils/labels';

const { Title } = Typography;

function ReleaseStrategyList() {
  const { projectId } = useParams();
  const navigate = useNavigate();
  const [strategies, setStrategies] = useState([]);
  const [configGroups, setConfigGroups] = useState([]);
  const [ipGroups, setIpGroups] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingStrategy, setEditingStrategy] = useState(null);
  const [form] = Form.useForm();

  const fetchConfigGroups = useCallback(async () => {
    try {
      const res = await configGroupApi.listByProject(projectId, {
        page: 1,
        page_size: 100,
      });
      setConfigGroups(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取配置组合列表失败'));
    }
  }, [projectId]);

  const fetchStrategies = useCallback(async () => {
    setLoading(true);
    try {
      const res = await releaseStrategyApi.listByProject(projectId, {
        page: 1,
        page_size: 100,
      });
      setStrategies(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取放量策略列表失败'));
    } finally {
      setLoading(false);
    }
  }, [projectId]);

  const fetchIpGroups = useCallback(async () => {
    try {
      const res = await ipGroupApi.listByProject(projectId, { page: 1, page_size: 100 });
      setIpGroups(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取IP地址组失败'));
    }
  }, [projectId]);

  useEffect(() => {
    fetchStrategies();
    fetchConfigGroups();
    fetchIpGroups();
  }, [fetchConfigGroups, fetchIpGroups, fetchStrategies]);

  const handleCreate = () => {
    setEditingStrategy(null);
    form.resetFields();
    setModalVisible(true);
  };

  const handleEdit = (record) => {
    setEditingStrategy(record);
    form.setFieldsValue({
      ...record,
      conditions: record.conditions || [],
      overrides: record.overrides || [],
      whitelists: record.whitelists || [],
    });
    setModalVisible(true);
  };

  const handleDelete = async (id) => {
    Modal.confirm({
      title: '确认删除',
      content: '确定要删除该放量策略吗？',
      onOk: async () => {
        try {
          await releaseStrategyApi.delete(id);
          message.success('删除成功');
          fetchStrategies();
        } catch (error) {
          message.error(getErrorMessage(error, '删除失败'));
        }
      },
    });
  };

  const handleSubmit = async (values) => {
    try {
      if (editingStrategy) {
        await releaseStrategyApi.update(editingStrategy.id, values);
        message.success('更新成功');
      } else {
        await releaseStrategyApi.create(projectId, values);
        message.success('创建成功');
      }
      setModalVisible(false);
      fetchStrategies();
    } catch (error) {
      message.error(getErrorMessage(error, '操作失败'));
    }
  };

  const columns = [
    {
      title: '策略名称',
      dataIndex: 'name',
      key: 'name',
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
      title: '优先级',
      dataIndex: 'priority',
      key: 'priority',
    },
    {
      title: '放量比例',
      dataIndex: 'rollout_percentage',
      key: 'rollout_percentage',
      render: (text) => `${text}%`,
    },
    {
      title: '状态',
      dataIndex: 'enabled',
      key: 'enabled',
      render: (text) => (
        <Tag color={text ? 'green' : 'default'}>
          {text ? '启用' : '禁用'}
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
        <Title level={4}>放量策略管理</Title>
        <Space>
          <Button onClick={() => navigate(`/projects/${projectId}`)}>
            返回项目
          </Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleCreate}>
            创建策略
          </Button>
        </Space>
      </div>

      <Table
        columns={columns}
        dataSource={strategies}
        loading={loading}
        rowKey="id"
      />

      <Modal
        title={editingStrategy ? '编辑策略' : '创建策略'}
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        onOk={() => form.submit()}
        width={600}
      >
        <Form form={form} onFinish={handleSubmit} layout="vertical">
          <Form.Item
            name="name"
            label="策略名称"
            rules={[{ required: true, message: '请输入策略名称' }]}
          >
            <Input placeholder="请输入策略名称" />
          </Form.Item>
          <Form.Item
            name="environment"
            label="环境"
            rules={[{ required: true, message: '请选择环境' }]}
          >
            <Select placeholder="请选择环境">
              <Select.Option value="dev">开发环境</Select.Option>
              <Select.Option value="staging">预发布环境</Select.Option>
              <Select.Option value="production">生产环境</Select.Option>
            </Select>
          </Form.Item>
          <Form.Item
            name="config_group_id"
            label="配置组合"
            rules={[{ required: true, message: '请选择配置组合' }]}
          >
            <Select
              placeholder="请选择配置组合"
              options={configGroups.map((group) => ({
                label: `${group.name} (${group.code})`,
                value: group.id,
              }))}
            />
          </Form.Item>
          <Form.Item name="priority" label="优先级" initialValue={0}>
            <InputNumber min={0} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item name="rollout_percentage" label="放量比例 (%)" initialValue={100}>
            <InputNumber min={0} max={100} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item label="定向条件">
            <Form.List name="conditions">
              {(fields, { add, remove }) => (
                <Space direction="vertical" style={{ width: '100%' }}>
                  {fields.map((field) => (
                    <Space key={field.key} align="baseline" wrap>
                      <Form.Item {...field} name={[field.name, 'dimension']} rules={[{ required: true }]}>
                        <Select style={{ width: 170 }} placeholder="维度" options={[
                          { value: 'brand', label: '设备品牌' }, { value: 'model', label: '设备型号' },
                          { value: 'os', label: '操作系统' }, { value: 'os_version', label: '系统版本' },
                          { value: 'app_version', label: '应用版本' }, { value: 'ip_country', label: 'IP国家' },
                          { value: 'ip_province', label: 'IP省份' }, { value: 'ip_city', label: 'IP城市' },
                          { value: 'ip_group', label: 'IP地址组' },
                        ]} />
                      </Form.Item>
                      <Form.Item {...field} name={[field.name, 'operator']} rules={[{ required: true }]}>
                        <Select style={{ width: 110 }} options={['in','not_in','eq','gte','lte','gt','lt'].map((v)=>({value:v,label:v}))} />
                      </Form.Item>
                      <Form.Item shouldUpdate noStyle>
                        {({ getFieldValue }) => {
                          const dimension = getFieldValue(['conditions', field.name, 'dimension']);
                          return (
                            <Form.Item {...field} name={[field.name, 'values']} rules={[{ required: true }]}>
                              <Select style={{ width: 300 }} mode="tags"
                                options={dimension === 'ip_group' ? ipGroups.map((item) => ({ value: item.code, label: item.name })) : []}
                              />
                            </Form.Item>
                          );
                        }}
                      </Form.Item>
                      <Button danger onClick={() => remove(field.name)}>删除</Button>
                    </Space>
                  ))}
                  <Button type="dashed" onClick={() => add({ operator: 'in', values: [] })}>添加条件</Button>
                </Space>
              )}
            </Form.List>
          </Form.Item>
          <Form.Item label="配置覆盖">
            <Form.List name="overrides">
              {(fields, { add, remove }) => (
                <Space direction="vertical" style={{ width: '100%' }}>
                  {fields.map((field) => (
                    <Space key={field.key} align="baseline">
                      <Form.Item {...field} name={[field.name, 'config_key']} rules={[{ required: true }]}><Input placeholder="配置 Key" /></Form.Item>
                      <Form.Item {...field} name={[field.name, 'value']} rules={[{ required: true }]}><Input placeholder="配置值" /></Form.Item>
                      <Button danger onClick={() => remove(field.name)}>删除</Button>
                    </Space>
                  ))}
                  <Button type="dashed" onClick={() => add()}>添加覆盖</Button>
                </Space>
              )}
            </Form.List>
          </Form.Item>
          <Form.Item label="白名单">
            <Form.List name="whitelists">
              {(fields, { add, remove }) => (
                <Space direction="vertical" style={{ width: '100%' }}>
                  {fields.map((field) => (
                    <Space key={field.key} align="baseline">
                      <Form.Item {...field} name={[field.name, 'type']} rules={[{ required: true }]}>
                        <Select style={{ width: 150 }} options={[
                          { value: 'device_id', label: '设备ID' }, { value: 'ip', label: '精确IP' },
                          { value: 'ip_cidr', label: 'IP CIDR' }, { value: 'ip_group', label: 'IP地址组' },
                        ]} />
                      </Form.Item>
                      <Form.Item shouldUpdate noStyle>
                        {({ getFieldValue }) => {
                          const type = getFieldValue(['whitelists', field.name, 'type']);
                          return (
                            <Form.Item {...field} name={[field.name, 'values']} rules={[{ required: true }]}>
                              <Select style={{ width: 380 }} mode="tags"
                                options={type === 'ip_group' ? ipGroups.map((item) => ({ value: item.code, label: item.name })) : []}
                              />
                            </Form.Item>
                          );
                        }}
                      </Form.Item>
                      <Button danger onClick={() => remove(field.name)}>删除</Button>
                    </Space>
                  ))}
                  <Button type="dashed" onClick={() => add({ type: 'device_id', values: [] })}>添加白名单</Button>
                </Space>
              )}
            </Form.List>
          </Form.Item>
          <Form.Item name="enabled" label="启用" valuePropName="checked" initialValue={true}>
            <Switch />
          </Form.Item>
        </Form>
      </Modal>
    </div>
  );
}

export default ReleaseStrategyList;