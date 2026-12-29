import React, { useCallback, useEffect, useState } from 'react';
import {
  Alert,
  Button,
  Form,
  Input,
  InputNumber,
  Modal,
  Select,
  Space,
  Switch,
  Table,
  Tabs,
  Tag,
  Typography,
  message,
} from 'antd';
import {
  CheckCircleOutlined,
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  ReloadOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import { PageShell, SectionCard, StatusTag } from '../components';
import { aiApi, projectApi } from '../api/api';
import { getErrorMessage } from '../utils/labels';

const { Text } = Typography;

function AIManagement() {
  const [status, setStatus] = useState(null);
  const [models, setModels] = useState([]);
  const [quotas, setQuotas] = useState([]);
  const [alerts, setAlerts] = useState([]);
  const [projects, setProjects] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modelModal, setModelModal] = useState(false);
  const [editingModel, setEditingModel] = useState(null);
  const [goldenResult, setGoldenResult] = useState(null);
  const [goldenLoading, setGoldenLoading] = useState(false);
  const [modelForm] = Form.useForm();
  const [quotaForm] = Form.useForm();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const [statusRes, modelsRes, quotasRes, projectsRes, alertsRes] = await Promise.all([
        aiApi.status(),
        aiApi.listModels(),
        aiApi.listQuotas(),
        projectApi.list({ page: 1, page_size: 100 }),
        aiApi.listAlerts({ page: 1, page_size: 20 }),
      ]);
      setStatus(statusRes.data);
      setModels(modelsRes.data || []);
      setQuotas(quotasRes.data || []);
      setProjects(projectsRes.data.items || []);
      setAlerts(alertsRes.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取 AI 配置失败'));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const openCreateModel = () => {
    setEditingModel(null);
    modelForm.resetFields();
    modelForm.setFieldsValue({
      provider: 'openai', base_url: 'https://api.openai.com/v1', temperature: 0.1,
      max_tokens: 2048, enabled: true, is_default: models.length === 0,
    });
    setModelModal(true);
  };

  const openEditModel = (record) => {
    setEditingModel(record);
    modelForm.setFieldsValue({
      name: record.name, provider: record.provider, base_url: record.base_url, model: record.model,
      api_key: '', temperature: record.temperature, max_tokens: record.max_tokens,
      enabled: record.enabled, is_default: record.is_default,
    });
    setModelModal(true);
  };

  const saveModel = async (values) => {
    try {
      if (editingModel) {
        await aiApi.updateModel(editingModel.id, values);
        message.success('AI 模型已更新');
      } else {
        await aiApi.createModel(values);
        message.success('AI 模型已创建');
      }
      setModelModal(false);
      load();
    } catch (error) {
      message.error(getErrorMessage(error, '保存 AI 模型失败'));
    }
  };

  const deleteModel = (record) => {
    Modal.confirm({
      title: '删除 AI 模型',
      content: `确认删除 ${record.name} 吗？`,
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          await aiApi.deleteModel(record.id);
          message.success('AI 模型已删除');
          load();
        } catch (error) {
          message.error(getErrorMessage(error, '删除失败'));
        }
      },
    });
  };

  const testModel = async (record) => {
    try {
      const res = await aiApi.testModel(record.id);
      if (res.data.ok) message.success(`连接成功，耗时 ${res.data.latency_ms} ms`);
      else message.error(res.data.message || '连通性测试失败');
    } catch (error) {
      message.error(getErrorMessage(error, '连通性测试失败'));
    }
  };

  const saveQuota = async (values) => {
    const payload = {
      scope_type: values.scope_type,
      scope_id: values.scope_type === 'project' ? values.scope_id : null,
      daily_token_limit: values.daily_token_limit || 0,
      monthly_token_limit: values.monthly_token_limit || 0,
      enabled: values.enabled,
    };
    try {
      await aiApi.setQuota(payload);
      message.success('配额已保存');
      load();
    } catch (error) {
      message.error(getErrorMessage(error, '保存配额失败'));
    }
  };

  const runGolden = async () => {
    setGoldenLoading(true);
    try {
      const res = await aiApi.goldenEval();
      setGoldenResult(res.data);
      message.success(`Golden 评测完成：${res.data.passed}/${res.data.total}`);
    } catch (error) {
      message.error(getErrorMessage(error, '运行 Golden 评测失败'));
    } finally {
      setGoldenLoading(false);
    }
  };

  const runInspection = async () => {
    try {
      const res = await aiApi.runInspection();
      message.success(`巡检完成：检查 ${res.data.checked} 个项目，新增${res.data.alerts}，发送${res.data.sent}，静默${res.data.silenced}`);
      load();
    } catch (error) {
      message.error(getErrorMessage(error, '运行巡检失败'));
    }
  };

  return (
    <PageShell
      title="AI 管理"
      description="管理大模型接入、Token 预算配额、Golden 评测和巡检告警。"
      actions={<Button icon={<ReloadOutlined />} onClick={load}>刷新</Button>}
    >
      {status && !status.enabled && (
        <Alert style={{ marginBottom: 16 }} type="warning" showIcon
          message="AI 功能当前未启用"
          description="设置 YANHUANG_AI_ENABLED=true 并重启服务后生效。模型、配额和统计页面仍可预先配置。"
        />
      )}
      <Tabs
        items={[
          {
            key: 'models',
            label: '模型配置',
            children: (
              <SectionCard extra={<Button type="primary" icon={<PlusOutlined />} onClick={openCreateModel}>新增模型</Button>}>
                <Table
                  rowKey="id"
                  loading={loading}
                  dataSource={models}
                  pagination={false}
                  columns={[
                    { title: '名称', dataIndex: 'name', key: 'name' },
                    { title: 'Provider', dataIndex: 'provider', key: 'provider' },
                    { title: '模型', dataIndex: 'model', key: 'model' },
                    { title: 'Base URL', dataIndex: 'base_url', key: 'base_url', ellipsis: true },
                    { title: '温度', dataIndex: 'temperature', key: 'temperature' },
                    { title: '最大 Tokens', dataIndex: 'max_tokens', key: 'max_tokens' },
                    { title: '状态', key: 'enabled', render: (_, r) => <StatusTag value={r.enabled ? 'active' : 'disabled'} label={r.enabled ? '启用' : '停用'} /> },
                    { title: '默认', key: 'default', render: (_, r) => r.is_default ? <Tag color="blue">默认</Tag> : '-' },
                    {
                      title: '操作',
                      key: 'actions',
                      render: (_, record) => (
                        <Space>
                          <Button type="link" icon={<ThunderboltOutlined />} onClick={() => testModel(record)}>测试</Button>
                          <Button type="link" icon={<EditOutlined />} onClick={() => openEditModel(record)}>编辑</Button>
                          <Button type="link" danger icon={<DeleteOutlined />} onClick={() => deleteModel(record)}>删除</Button>
                        </Space>
                      ),
                    },
                  ]}
                />
              </SectionCard>
            ),
          },
          {
            key: 'quotas',
            label: '成本与配额',
            children: (
              <SectionCard>
                <Form
                  form={quotaForm}
                  layout="vertical"
                  onFinish={saveQuota}
                  initialValues={{ scope_type: 'global', enabled: true }}
                  style={{ maxWidth: 720 }}
                >
                  <Space wrap>
                    <Form.Item name="scope_type" label="作用域" rules={[{ required: true }]}>
                      <Select style={{ width: 180 }} options={[{ value: 'global', label: '全局预算' }, { value: 'project', label: '项目预算' }]} />
                    </Form.Item>
                    <Form.Item noStyle shouldUpdate={(prev, next) => prev.scope_type !== next.scope_type}>
                      {({ getFieldValue }) => getFieldValue('scope_type') === 'project' ? (
                        <Form.Item name="scope_id" label="项目" rules={[{ required: true }]}>
                          <Select showSearch optionFilterProp="label" style={{ width: 260 }}
                            options={projects.map((p) => ({ value: p.id, label: p.name }))} />
                        </Form.Item>
                      ) : null}
                    </Form.Item>
                  </Space>
                  <Space wrap>
                    <Form.Item name="daily_token_limit" label="每日 Token 上限">
                      <InputNumber min={0} step={10000} style={{ width: 220 }} />
                    </Form.Item>
                    <Form.Item name="monthly_token_limit" label="每月 Token 上限">
                      <InputNumber min={0} step={100000} style={{ width: 220 }} />
                    </Form.Item>
                    <Form.Item name="enabled" label="启用" valuePropName="checked"><Switch /></Form.Item>
                  </Space>
                  <Button type="primary" htmlType="submit">保存配额</Button>
                </Form>
                <Alert style={{ margin: '16px 0' }} type="info" showIcon
                  message="未配置的全局/项目预算会回退到服务端配置默认值。设为 0 表示不限制对应周期。"
                />
                <Table
                  rowKey="id"
                  dataSource={quotas}
                  pagination={false}
                  columns={[
                    { title: '作用域', dataIndex: 'scope_type', key: 'scope_type', render: (v) => v === 'global' ? '全局' : '项目' },
                    { title: '项目 ID', dataIndex: 'scope_id', key: 'scope_id', render: (v) => v || '-' },
                    { title: '每日 Token', dataIndex: 'daily_token_limit', key: 'daily_token_limit', render: (v) => v ? v.toLocaleString() : '不限' },
                    { title: '每月 Token', dataIndex: 'monthly_token_limit', key: 'monthly_token_limit', render: (v) => v ? v.toLocaleString() : '不限' },
                    { title: '状态', dataIndex: 'enabled', key: 'enabled', render: (v) => <StatusTag value={v ? 'active' : 'disabled'} label={v ? '启用' : '停用'} /> },
                  ]}
                />
              </SectionCard>
            ),
          },
          {
            key: 'quality',
            label: '准确率与巡检',
            children: (
              <Space direction="vertical" size={16} style={{ width: '100%' }}>
                <SectionCard
                  title="NL2SQL Golden Set 评测"
                  extra={<Button type="primary" icon={<CheckCircleOutlined />} loading={goldenLoading} onClick={runGolden}>运行评测</Button>}
                >
                  <Text type="secondary">24 条自然语言→期望 SQL 用例，校验占位符、表白名单、时间范围、LIMIT 与期望表覆盖。</Text>
                  {goldenResult && (
                    <>
                      <Alert style={{ margin: '12px 0' }} type={goldenResult.rate >= 80 ? 'success' : 'warning'} showIcon
                        message={`通过 ${goldenResult.passed}/${goldenResult.total}（${goldenResult.rate}%）`} />
                      <Table
                        rowKey="id"
                        size="small"
                        dataSource={goldenResult.cases}
                        pagination={{ pageSize: 10 }}
                        columns={[
                          { title: 'ID', dataIndex: 'id', key: 'id', width: 70 },
                          { title: '问题', dataIndex: 'question', key: 'question' },
                          { title: '结果', key: 'passed', render: (_, r) => <StatusTag value={r.passed ? 'active' : 'rejected'} label={r.passed ? '通过' : '失败'} /> },
                          { title: '原因', dataIndex: 'reason', key: 'reason', ellipsis: true, render: (v) => v || '-' },
                        ]}
                      />
                    </>
                  )}
                </SectionCard>
                <SectionCard
                  title="巡检告警"
                  extra={<Button icon={<ThunderboltOutlined />} onClick={runInspection}>立即巡检</Button>}
                >
                  <Table
                    rowKey="id"
                    size="small"
                    dataSource={alerts}
                    pagination={{ pageSize: 10 }}
                    columns={[
                      { title: '时间', dataIndex: 'last_seen_at', key: 'last_seen_at', render: (v) => new Date(v).toLocaleString() },
                      { title: '项目', dataIndex: 'project_id', key: 'project_id' },
                      { title: '分类', dataIndex: 'category', key: 'category' },
                      { title: '严重度', dataIndex: 'severity', key: 'severity', render: (v) => <StatusTag value={v === 'critical' ? 'rejected' : 'pending'} label={v} /> },
                      { title: '摘要', dataIndex: 'summary', key: 'summary' },
                      { title: '静默至', dataIndex: 'silence_until', key: 'silence_until', render: (v) => v ? new Date(v).toLocaleString() : '-' },
                    ]}
                  />
                </SectionCard>
              </Space>
            ),
          },
        ]}
      />

      <Modal
        title={editingModel ? '编辑 AI 模型' : '新增 AI 模型'}
        open={modelModal}
        onCancel={() => setModelModal(false)}
        onOk={() => modelForm.submit()}
        width={640}
      >
        <Form form={modelForm} layout="vertical" onFinish={saveModel}>
          <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Space wrap>
            <Form.Item name="provider" label="Provider">
              <Select style={{ width: 180 }} options={[
                { value: 'openai', label: 'OpenAI 兼容' }, { value: 'deepseek', label: 'DeepSeek' },
                { value: 'ollama', label: 'Ollama' }, { value: 'custom', label: '自定义' },
              ]} />
            </Form.Item>
            <Form.Item name="model" label="模型" rules={[{ required: true }]}><Input style={{ width: 260 }} /></Form.Item>
          </Space>
          <Form.Item name="base_url" label="Base URL" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="api_key" label="API Key" extra="只写不读；编辑时留空表示保持原值">
            <Input.Password placeholder="sk-..." />
          </Form.Item>
          <Space wrap>
            <Form.Item name="temperature" label="Temperature"><InputNumber min={0} max={2} step={0.1} /></Form.Item>
            <Form.Item name="max_tokens" label="Max Tokens"><InputNumber min={1} max={16384} /></Form.Item>
            <Form.Item name="enabled" label="启用" valuePropName="checked"><Switch /></Form.Item>
            <Form.Item name="is_default" label="默认模型" valuePropName="checked"><Switch /></Form.Item>
          </Space>
        </Form>
      </Modal>
    </PageShell>
  );
}

export default AIManagement;
