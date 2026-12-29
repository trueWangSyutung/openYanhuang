import React, { useState, useEffect, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import {
  Button,
  Drawer,
  Space,
  Modal,
  Form,
  Input,
  Select,
  InputNumber,
  Switch,
  Card,
  message,
  Tag,
} from 'antd';
import {
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  PlayCircleOutlined,
  PauseCircleOutlined,
  StopOutlined,
  BarChartOutlined,
} from '@ant-design/icons';
import { experimentApi, configGroupApi } from '../api/api';
import { DataTable, PageShell, SectionCard, StatusTag } from '../components';
import ExperimentMetricsDashboard from './ExperimentMetricsDashboard';
import {
  ENV_COLORS,
  ENV_LABELS,
  EXPERIMENT_STATUS_LABELS,
  getErrorMessage,
} from '../utils/labels';


function ExperimentList({ projectId: fixedProjectId, embedded = false }) {
  const routeParams = useParams();
  const projectId = fixedProjectId || routeParams.projectId;
  const [experiments, setExperiments] = useState([]);
  const [configGroups, setConfigGroups] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [metricsExperiment, setMetricsExperiment] = useState(null);
  const [editingExperiment, setEditingExperiment] = useState(null);
  const [form] = Form.useForm();

  const fetchExperiments = useCallback(async () => {
    setLoading(true);
    try {
      const res = await experimentApi.listByProject(projectId, {
        page: 1,
        page_size: 100,
      });
      setExperiments(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取实验列表失败'));
    } finally {
      setLoading(false);
    }
  }, [projectId]);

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

  useEffect(() => {
    fetchExperiments();
    fetchConfigGroups();
  }, [fetchExperiments, fetchConfigGroups]);

  const handleCreate = () => {
    setEditingExperiment(null);
    form.resetFields();
    form.setFieldsValue({
      variants: [
        { name: '对照组', is_control: true, traffic_weight: 50, config_values_json: '{}' },
        { name: '实验组', is_control: false, traffic_weight: 50, config_values_json: '{}' },
      ],
    });
    setModalVisible(true);
  };

  const handleEdit = (record) => {
    setEditingExperiment(record);
    form.resetFields();
    form.setFieldsValue({
      name: record.name,
      environment: record.environment,
      config_group_id: record.config_group_id,
      description: record.description,
      hypothesis: record.hypothesis,
      variants: (record.variants || []).map((v) => ({
        name: v.name,
        is_control: !!v.is_control,
        traffic_weight: v.traffic_weight,
        config_values_json: JSON.stringify(v.config_values || {}, null, 2),
      })),
    });
    setModalVisible(true);
  };

  const handleDelete = async (id) => {
    Modal.confirm({
      title: '确认删除',
      content: '确定要删除该实验吗？',
      onOk: async () => {
        try {
          await experimentApi.delete(id);
          message.success('删除成功');
          fetchExperiments();
        } catch (error) {
          message.error(getErrorMessage(error, '删除失败'));
        }
      },
    });
  };

  const parseVariants = (rawVariants) => {
    const variants = (rawVariants || []).map((v, index) => {
      let configValues = {};
      const rawJson = (v?.config_values_json || '').trim();
      if (rawJson) {
        try {
          configValues = JSON.parse(rawJson);
        } catch (error) {
          throw new Error(`变体 ${v?.name || index + 1} 的配置值不是合法的 JSON`);
        }
        if (
          configValues === null ||
          typeof configValues !== 'object' ||
          Array.isArray(configValues)
        ) {
          throw new Error(`变体 ${v?.name || index + 1} 的配置值必须是 JSON 对象`);
        }
      }
      return {
        name: v.name,
        is_control: !!v.is_control,
        traffic_weight: Number(v.traffic_weight),
        config_values: configValues,
      };
    });

    if (variants.length < 2) {
      throw new Error('至少需要两个变体');
    }
    const totalWeight = variants.reduce(
      (sum, variant) => sum + (Number.isFinite(variant.traffic_weight) ? variant.traffic_weight : 0),
      0
    );
    if (totalWeight !== 100) {
      throw new Error(`流量权重总和必须为 100，当前为 ${totalWeight}`);
    }
    return variants;
  };

  const handleSubmit = async (values) => {
    let variants;
    try {
      variants = parseVariants(values.variants);
    } catch (error) {
      message.error(error.message);
      return;
    }

    const payload = {
      name: values.name,
      environment: values.environment,
      config_group_id: values.config_group_id,
      description: values.description,
      hypothesis: values.hypothesis,
      variants,
    };

    try {
      if (editingExperiment) {
        await experimentApi.update(editingExperiment.id, payload);
        message.success('更新成功');
      } else {
        await experimentApi.create(projectId, payload);
        message.success('创建成功');
      }
      setModalVisible(false);
      fetchExperiments();
    } catch (error) {
      message.error(getErrorMessage(error, '操作失败'));
    }
  };

  const handleStart = async (id) => {
    try {
      await experimentApi.start(id);
      message.success('实验已启动');
      fetchExperiments();
    } catch (error) {
      message.error(getErrorMessage(error, '启动失败'));
    }
  };

  const handlePause = async (id) => {
    try {
      await experimentApi.pause(id);
      message.success('实验已暂停');
      fetchExperiments();
    } catch (error) {
      message.error(getErrorMessage(error, '暂停失败'));
    }
  };

  const handleTerminate = async (id) => {
    Modal.confirm({
      title: '确认终止',
      content: '确定要终止该实验吗？',
      onOk: async () => {
        try {
          await experimentApi.terminate(id);
          message.success('实验已终止');
          fetchExperiments();
        } catch (error) {
          message.error(getErrorMessage(error, '终止失败'));
        }
      },
    });
  };

  const columns = [
    {
      title: '实验名称',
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
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (text) => <StatusTag value={text} label={EXPERIMENT_STATUS_LABELS[text] || text} />,
    },
    {
      title: '变体数量',
      key: 'variants_count',
      render: (_, record) => record.variants?.length || 0,
    },
    {
      title: '操作',
      key: 'action',
      render: (_, record) => (
        <Space>
          {record.status === 'draft' && (
            <Button
              type="link"
              icon={<PlayCircleOutlined />}
              onClick={() => handleStart(record.id)}
            >
              启动
            </Button>
          )}
          {record.status === 'running' && (
            <Button
              type="link"
              icon={<PauseCircleOutlined />}
              onClick={() => handlePause(record.id)}
            >
              暂停
            </Button>
          )}
          {record.status === 'paused' && (
            <Button
              type="link"
              icon={<PlayCircleOutlined />}
              onClick={() => handleStart(record.id)}
            >
              恢复
            </Button>
          )}
          {(record.status === 'running' || record.status === 'paused') && (
            <Button
              type="link"
              danger
              icon={<StopOutlined />}
              onClick={() => handleTerminate(record.id)}
            >
              终止
            </Button>
          )}
          <Button
            type="link"
            icon={<BarChartOutlined />}
            onClick={() => setMetricsExperiment(record)}
          >
            指标看板
          </Button>
          {record.status === 'draft' && (
            <>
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
            </>
          )}
        </Space>
      ),
    },
  ];

  const content = (
    <>
      <Space style={{ marginBottom: 12 }}>
        <Button type="primary" icon={<PlusOutlined />} onClick={handleCreate}>创建实验</Button>
      </Space>
      <SectionCard>
        <DataTable
          columns={columns}
          dataSource={experiments}
          loading={loading}
        />
      </SectionCard>

      <Modal
        title={editingExperiment ? '编辑实验' : '创建实验'}
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        onOk={() => form.submit()}
        width={720}
      >
        <Form form={form} onFinish={handleSubmit} layout="vertical">
          <Form.Item
            name="name"
            label="实验名称"
            rules={[{ required: true, message: '请输入实验名称' }]}
          >
            <Input placeholder="请输入实验名称" />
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
          <Form.Item name="description" label="描述">
            <Input.TextArea placeholder="请输入实验描述" />
          </Form.Item>
          <Form.Item name="hypothesis" label="假设">
            <Input.TextArea placeholder="请输入实验假设" />
          </Form.Item>

          <Form.List name="variants">
            {(fields, { add, remove }) => (
              <>
                {fields.map((field) => (
                  <Card
                    key={field.key}
                    size="small"
                    title={`变体 ${field.name + 1}`}
                    style={{ marginBottom: 12 }}
                    extra={
                      fields.length > 2 && (
                        <Button type="link" danger onClick={() => remove(field.name)}>
                          删除
                        </Button>
                      )
                    }
                  >
                    <Form.Item
                      name={[field.name, 'name']}
                      label="变体名称"
                      rules={[{ required: true, message: '请输入变体名称' }]}
                    >
                      <Input placeholder="请输入变体名称" />
                    </Form.Item>
                    <Space align="start">
                      <Form.Item
                        name={[field.name, 'traffic_weight']}
                        label="流量权重"
                        rules={[{ required: true, message: '请输入权重' }]}
                      >
                        <InputNumber min={0} max={100} />
                      </Form.Item>
                      <Form.Item
                        name={[field.name, 'is_control']}
                        label="对照组"
                        valuePropName="checked"
                      >
                        <Switch />
                      </Form.Item>
                    </Space>
                    <Form.Item
                      name={[field.name, 'config_values_json']}
                      label="配置值 (JSON 对象)"
                      tooltip='留空或 {} 表示不覆盖配置，例如 {"max_retry": 3}'
                    >
                      <Input.TextArea rows={2} placeholder='{"key": "value"}' />
                    </Form.Item>
                  </Card>
                ))}
                <Button
                  type="dashed"
                  block
                  icon={<PlusOutlined />}
                  onClick={() =>
                    add({
                      name: '',
                      is_control: false,
                      traffic_weight: 0,
                      config_values_json: '{}',
                    })
                  }
                >
                  添加变体
                </Button>
              </>
            )}
          </Form.List>
        </Form>
      </Modal>

      <Drawer
        title={metricsExperiment ? `${metricsExperiment.name} · 指标看板` : '实验指标看板'}
        placement="right"
        width="min(1100px, 95vw)"
        open={Boolean(metricsExperiment)}
        onClose={() => setMetricsExperiment(null)}
        destroyOnClose
      >
        {metricsExperiment && (
          <ExperimentMetricsDashboard experimentId={metricsExperiment.id} embedded />
        )}
      </Drawer>
    </>
  );

  if (embedded) return content;

  return (
    <PageShell title="AB 实验管理" description="管理流量变体、启动生命周期和统计决策看板。">
      {content}
    </PageShell>
  );
}

export default ExperimentList;
