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
  Tabs,
  Tag,
  Typography,
  message,
} from 'antd';
import { DeleteOutlined, PlusOutlined, ReloadOutlined, SendOutlined } from '@ant-design/icons';
import { approvalRuleApi, approvalTemplateApi, notificationApi, projectApi } from '../api/api';
import { FilterBar, PageShell } from '../components';
import { getErrorMessage } from '../utils/labels';

const { Title } = Typography;

function PlatformSettings() {
  const ruleForm = Form.useForm()[0];
  const channelForm = Form.useForm()[0];
  const [projects, setProjects] = useState([]);
  const [rules, setRules] = useState([]);
  const [templates, setTemplates] = useState([]);
  const [channels, setChannels] = useState([]);
  const [projectId, setProjectId] = useState(null);
  const [loading, setLoading] = useState(false);
  const [ruleModal, setRuleModal] = useState(false);
  const [channelModal, setChannelModal] = useState(false);
  const [editingRule, setEditingRule] = useState(null);
  const [editingChannel, setEditingChannel] = useState(null);

  const fetchProjects = useCallback(async () => {
    const res = await projectApi.list({ page: 1, page_size: 100 });
    const items = res.data.items || [];
    setProjects(items);
    if (items.length > 0) setProjectId(items[0].id);
  }, []);

  const fetchRules = useCallback(async () => {
    if (!projectId) return;
    setLoading(true);
    try {
      const res = await approvalRuleApi.listByProject(projectId, { page: 1, page_size: 100 });
      setRules(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取审批规则失败'));
    } finally {
      setLoading(false);
    }
  }, [projectId]);

  const fetchChannels = useCallback(async () => {
    if (!projectId) return;
    try {
      const res = await notificationApi.listByProject(projectId, { page: 1, page_size: 100 });
      setChannels(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取通知渠道失败'));
    }
  }, [projectId]);

  const fetchTemplates = useCallback(async () => {
    try {
      const res = await approvalTemplateApi.list({ page: 1, page_size: 100 });
      setTemplates(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取审批模板失败'));
    }
  }, []);

  useEffect(() => {
    fetchProjects();
  }, [fetchProjects]);

  useEffect(() => {
    fetchRules();
    fetchChannels();
    fetchTemplates();
  }, [fetchChannels, fetchRules, fetchTemplates]);

  const installTemplate = (record) => {
    if (!projectId) {
      message.warning('请先选择项目');
      return;
    }
    Modal.confirm({
      title: `安装模板 ${record.name}`,
      content: '将在当前项目创建一套可编辑审批规则。',
      onOk: async () => {
        try {
          await approvalTemplateApi.install(projectId, record.id);
          message.success('审批模板已安装');
          fetchRules();
        } catch (error) {
          message.error(getErrorMessage(error, '安装审批模板失败'));
        }
      },
    });
  };

  const saveRule = async (values) => {
    const payload = {
      ...values,
      steps: (values.steps || []).map((step, index) => ({ ...step, order: step.order || index + 1 })),
      notify_channel_ids: (values.notify_channel_ids || []).map((id) => id),
    };
    try {
      if (editingRule) {
        await approvalRuleApi.update(editingRule.id, payload);
        message.success('审批规则已更新');
      } else {
        await approvalRuleApi.create(projectId, payload);
        message.success('审批规则已创建');
      }
      setRuleModal(false);
      fetchRules();
    } catch (error) {
      message.error(getErrorMessage(error, '保存审批规则失败'));
    }
  };

  const saveChannel = async (values) => {
    let config = values.config_text;
    if (config) {
      try {
        config = JSON.parse(config);
      } catch (e) {
        message.error('配置必须是合法 JSON');
        return;
      }
    } else {
      config = {};
    }
    try {
      const payload = { ...values, config };
      delete payload.config_text;
      if (editingChannel) {
        await notificationApi.update(editingChannel.id, payload);
        message.success('通知渠道已更新');
      } else {
        await notificationApi.create(projectId, payload);
        message.success('通知渠道已创建');
      }
      setChannelModal(false);
      fetchChannels();
    } catch (error) {
      message.error(getErrorMessage(error, '保存通知渠道失败'));
    }
  };

  const ruleColumns = [
    { title: '名称', dataIndex: 'name', key: 'name' },
    { title: '类型', dataIndex: 'type', key: 'type' },
    { title: '环境', dataIndex: 'environment', key: 'environment' },
    { title: '模式', dataIndex: 'mode', key: 'mode' },
    { title: '超时', dataIndex: 'timeout_seconds', key: 'timeout_seconds' },
    { title: '超时动作', dataIndex: 'timeout_action', key: 'timeout_action' },
    { title: '状态', dataIndex: 'enabled', key: 'enabled', render: (value) => <Tag color={value ? 'green' : 'default'}>{value ? '启用' : '停用'}</Tag> },
    { title: '操作', key: 'actions', render: (_, record) => <Button type="link" onClick={() => {
      setEditingRule(record);
      ruleForm.setFieldsValue({
        name: record.name, type: record.type, environment: record.environment, priority: record.priority,
        mode: record.mode, timeout_seconds: record.timeout_seconds, timeout_action: record.timeout_action,
        enabled: record.enabled, notify_channel_ids: record.notify_channel_ids || [],
        steps: record.steps || [],
      });
      setRuleModal(true);
    }}>编辑</Button> },
  ];

  const channelColumns = [
    { title: '名称', dataIndex: 'name', key: 'name' },
    { title: '类型', dataIndex: 'type', key: 'type' },
    { title: '状态', dataIndex: 'enabled', key: 'enabled', render: (value) => <Tag color={value ? 'green' : 'default'}>{value ? '启用' : '停用'}</Tag> },
    { title: '操作', key: 'actions', render: (_, record) => (
      <Space>
        <Button type="link" onClick={() => notificationApi.test(record.id).then(() => message.success('测试通知已发送')).catch((e) => message.error(getErrorMessage(e, '通知测试失败')))} icon={<SendOutlined />}>测试</Button>
        <Button type="link" onClick={() => {
          setEditingChannel(record);
          channelForm.setFieldsValue({ name: record.name, type: record.type, enabled: record.enabled, config_text: '' });
          setChannelModal(true);
        }}>编辑</Button>
      </Space>
    ) },
  ];

  return (
    <PageShell
      title="流程与通知配置"
      description="集中管理审批规则、通知渠道和可复用审批模板。"
      actions={<Button icon={<ReloadOutlined />} onClick={() => { fetchRules(); fetchChannels(); fetchTemplates(); }}>刷新</Button>}
    >
      <FilterBar>
        <span>项目</span>
        <Select value={projectId} style={{ width: 320 }} onChange={setProjectId}
          showSearch optionFilterProp="label"
          options={projects.map((item) => ({ value: item.id, label: item.name }))} />
      </FilterBar>
      <Tabs items={[
        {
          key: 'rules',
          label: '审批规则',
          children: (
            <Card>
              <Button type="primary" icon={<PlusOutlined />} style={{ marginBottom: 16 }} onClick={() => {
                setEditingRule(null);
                ruleForm.resetFields();
                ruleForm.setFieldsValue({ type: 'config_publish', environment: '*', priority: 'normal', mode: 'serial', timeout_action: 'hold', timeout_seconds: 0, enabled: true, steps: [{ required: true }] });
                setRuleModal(true);
              }}>创建规则</Button>
              <Table rowKey="id" loading={loading} columns={ruleColumns} dataSource={rules} pagination={false} />
            </Card>
          ),
        },
        {
          key: 'notifications',
          label: '通知渠道',
          children: (
            <Card>
              <Button type="primary" icon={<PlusOutlined />} style={{ marginBottom: 16 }} onClick={() => {
                setEditingChannel(null);
                channelForm.resetFields();
                channelForm.setFieldsValue({ type: 'webhook', enabled: true });
                setChannelModal(true);
              }}>创建渠道</Button>
              <Table rowKey="id" columns={channelColumns} dataSource={channels} pagination={false} />
            </Card>
          ),
        },
        {
          key: 'templates',
          label: '审批模板市场',
          children: (
            <Card>
              <Table
                rowKey="id"
                dataSource={templates}
                pagination={false}
                columns={[
                  { title: '名称', dataIndex: 'name', key: 'name' },
                  { title: '分类', dataIndex: 'category', key: 'category' },
                  { title: '审批类型', dataIndex: 'approval_type', key: 'approval_type' },
                  { title: '环境', dataIndex: 'environment', key: 'environment' },
                  { title: '模式', dataIndex: 'mode', key: 'mode' },
                  { title: '安装次数', dataIndex: 'install_count', key: 'install_count' },
                  { title: '来源', key: 'official', render: (_, record) => record.official ? <Tag color="blue">官方</Tag> : <Tag>社区</Tag> },
                  { title: '操作', key: 'actions', render: (_, record) => (
                    <Button type="primary" onClick={() => installTemplate(record)}>安装到项目</Button>
                  ) },
                ]}
              />
            </Card>
          ),
        },
      ]} />

      <Modal open={ruleModal} title={editingRule ? '编辑审批规则' : '创建审批规则'} width={850} onCancel={() => setRuleModal(false)} onOk={() => ruleForm.submit()}>
        <Form form={ruleForm} layout="vertical" onFinish={saveRule}>
          <Row gutter={12}>
            <Col span={12}><Form.Item name="name" label="规则名称" rules={[{ required: true }]}><Input /></Form.Item></Col>
            <Col span={6}><Form.Item name="type" label="审批类型" rules={[{ required: true }]}><Select options={['config_publish','config_rollback','experiment_start','experiment_stop','strategy_change'].map((value) => ({ value, label: value }))} /></Form.Item></Col>
            <Col span={6}><Form.Item name="environment" label="环境"><Input placeholder="*" /></Form.Item></Col>
          </Row>
          <Row gutter={12}>
            <Col span={6}><Form.Item name="priority" label="优先级"><Select options={['low','normal','high','critical'].map((value) => ({ value, label: value }))} /></Form.Item></Col>
            <Col span={6}><Form.Item name="mode" label="审批模式"><Select options={[{value:'serial',label:'串行'},{value:'parallel',label:'并行'},{value:'any',label:'任一'}]} /></Form.Item></Col>
            <Col span={6}><Form.Item name="timeout_seconds" label="超时秒数"><InputNumber min={0} style={{ width: '100%' }} /></Form.Item></Col>
            <Col span={6}><Form.Item name="timeout_action" label="超时动作"><Select options={[{value:'hold',label:'保持'},{value:'auto_approve',label:'自动通过'},{value:'auto_reject',label:'自动驳回'}]} /></Form.Item></Col>
          </Row>
          <Form.Item name="notify_channel_ids" label="通知渠道">
            <Select mode="multiple" options={channels.map((item) => ({ value: item.id, label: item.name }))} />
          </Form.Item>
          <Form.List name="steps">
            {(fields, { add, remove }) => (
              <Space direction="vertical" style={{ width: '100%' }}>
                <Title level={5}>审批节点</Title>
                {fields.map((field, index) => (
                  <Space key={field.key} align="baseline">
                    <Form.Item {...field} name={[field.name, 'order']} label={`第 ${index + 1} 步`}><InputNumber defaultValue={index + 1} /></Form.Item>
                    <Form.Item {...field} name={[field.name, 'role_code']} label="角色编码"><Input placeholder="super_admin" /></Form.Item>
                    <Form.Item {...field} name={[field.name, 'approver_id']} label="指定审批人 ID"><Input /></Form.Item>
                    <Form.Item {...field} name={[field.name, 'required']} label="必须审批" valuePropName="checked"><Switch /></Form.Item>
                    <Button danger icon={<DeleteOutlined />} onClick={() => remove(field.name)} />
                  </Space>
                ))}
                <Button type="dashed" icon={<PlusOutlined />} onClick={() => add({ order: fields.length + 1, required: true })}>添加节点</Button>
              </Space>
            )}
          </Form.List>
        </Form>
      </Modal>

      <Modal open={channelModal} title={editingChannel ? '编辑通知渠道' : '创建通知渠道'} onCancel={() => setChannelModal(false)} onOk={() => channelForm.submit()}>
        <Form form={channelForm} layout="vertical" onFinish={saveChannel}>
          <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="type" label="类型" rules={[{ required: true }]}>
            <Select options={[{value:'webhook',label:'Webhook'},{value:'email',label:'邮件'},{value:'dingtalk',label:'钉钉'},{value:'feishu',label:'飞书'},{value:'wecom',label:'企业微信'}]} />
          </Form.Item>
          <Form.Item name="enabled" label="启用" valuePropName="checked"><Switch /></Form.Item>
          <Form.Item name="config_text" label="配置 JSON" extra="密钥仅写入服务端数据库；编辑时留空表示清空原配置">
            <Input.TextArea rows={8} placeholder='{"url":"https://example.com/hook","token":"..."}' />
          </Form.Item>
        </Form>
      </Modal>
    </PageShell>
  );
}

export default PlatformSettings;
