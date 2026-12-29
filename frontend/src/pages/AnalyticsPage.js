import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  Alert,
  Button,
  DatePicker,
  Form,
  Input,
  InputNumber,
  Select,
  Space,
  Table,
  Tabs,
  Tag,
  message,
} from 'antd';
import dayjs from 'dayjs';
import { DownloadOutlined, ReloadOutlined, SearchOutlined, RobotOutlined, CheckCircleOutlined } from '@ant-design/icons';
import { aiApi, analyticsApi, projectApi } from '../api/api';
import { FilterBar, PageShell, SectionCard } from '../components';
import { useAuthStore } from '../stores/auth';
import { hasPermission } from '../utils/permissions';

const { TextArea } = Input;

const TABLES = [
  { value: 'devices', label: '设备' },
  { value: 'device_events', label: '埋点事件' },
  { value: 'experiment_metric_reports', label: '实验指标' },
];

const DEVICE_COLUMNS = [
  'id', 'device_id', 'project_id', 'environment', 'manufacturer', 'brand', 'model', 'os', 'os_version',
  'rom_version', 'app_version', 'status', 'first_seen_at', 'last_seen_at',
];
const EVENT_COLUMNS = [
  'id', 'event_id', 'project_id', 'device_id', 'environment', 'event_name', 'event_time',
  'payload', 'payload_bytes', 'ingested_at',
];
const METRIC_COLUMNS = [
  'id', 'report_id', 'project_id', 'experiment_id', 'variant_id', 'metric_name', 'value',
  'count', 'device_id', 'reported_at', 'metadata',
];
const COLUMN_OPTIONS = {
  devices: DEVICE_COLUMNS,
  device_events: EVENT_COLUMNS,
  experiment_metric_reports: METRIC_COLUMNS,
};

function toRows(columns, rows) {
  return rows.map((row, index) => ({ ...row, rowKey: `${index}` }));
}

function AnalyticsPage({ projectId: fixedProjectId, embedded = false }) {
  const [projects, setProjects] = useState([]);
  const [selectedProjectId, setSelectedProjectId] = useState(fixedProjectId || '');
  const [environment, setEnvironment] = useState('production');
  const [activeTab, setActiveTab] = useState('sql');
  const projectId = fixedProjectId || selectedProjectId;

  const [sql, setSql] = useState('SELECT manufacturer, COUNT(*) AS devices FROM devices GROUP BY manufacturer ORDER BY devices DESC');
  const [limit, setLimit] = useState(100);
  const [queryResult, setQueryResult] = useState(null);
  const [queryLoading, setQueryLoading] = useState(false);
  const { user } = useAuthStore();
  const [aiStatus, setAiStatus] = useState({ enabled: false });
  const [aiQuestion, setAiQuestion] = useState('');
  const [aiProposal, setAiProposal] = useState(null);
  const [aiGenerating, setAiGenerating] = useState(false);
  const [aiExecuting, setAiExecuting] = useState(false);
  const [aiFallback, setAiFallback] = useState('');

  const [exportForm] = Form.useForm();
  const [funnelForm] = Form.useForm();
  const [retentionForm] = Form.useForm();
  const [propertyForm] = Form.useForm();
  const [loading, setLoading] = useState(false);
  const [funnelResult, setFunnelResult] = useState(null);
  const [retentionResult, setRetentionResult] = useState(null);
  const [propertyResult, setPropertyResult] = useState(null);

  useEffect(() => {
    if (fixedProjectId) return;
    projectApi.list({ page: 1, page_size: 100 })
      .then((res) => {
        const items = res.data.items || [];
        setProjects(items);
        if (items.length) setSelectedProjectId(items[0].id);
      })
      .catch((error) => message.error(error?.response?.data?.error || '获取项目失败'));
  }, [fixedProjectId]);

  useEffect(() => {
    if (!hasPermission(user, 'ai', 'use')) return;
    aiApi.status()
      .then((res) => setAiStatus(res.data || { enabled: false }))
      .catch(() => setAiStatus({ enabled: false }));
  }, [user]);

  const generateAI = useCallback(async () => {
    if (!projectId) {
      message.warning('请先选择项目');
      return;
    }
    if (!aiQuestion.trim()) {
      message.warning('请输入要用自然语言描述的问题');
      return;
    }
    setAiGenerating(true);
    setAiFallback('');
    setAiProposal(null);
    try {
      const res = await aiApi.generateNL2SQL({
        project_id: projectId,
        environment,
        question: aiQuestion.trim(),
      });
      setAiProposal(res.data);
      if (res.data.sql) setSql(res.data.sql);
      if (res.data.clarify) message.info(res.data.clarify);
    } catch (error) {
      const detail = error?.response?.data?.error || error.message || 'AI 服务不可用';
      setAiFallback(detail);
      message.warning(`AI 生成失败，已回退到手动 SQL：${detail}`);
    } finally {
      setAiGenerating(false);
    }
  }, [aiQuestion, environment, projectId]);

  const executeAI = useCallback(async () => {
    if (!aiProposal?.sql) return;
    setAiExecuting(true);
    try {
      const res = await aiApi.executeNL2SQL({
        project_id: projectId,
        environment,
        question: aiQuestion.trim(),
        sql: aiProposal.sql,
        explanation: aiProposal.explanation,
      });
      if (res.data.blocked) {
        setAiProposal((prev) => ({ ...prev, blocked: true, blockReason: res.data.block_reason }));
        message.error(`SQL 被安全守卫拦截：${res.data.block_reason}`);
        return;
      }
      setSql(res.data.sql);
      setQueryResult(res.data.result);
      message.success('SQL 已执行');
    } catch (error) {
      const detail = error?.response?.data?.error || '执行失败';
      setAiFallback(detail);
      message.error(`AI 执行失败，可继续手动编辑 SQL：${detail}`);
    } finally {
      setAiExecuting(false);
    }
  }, [aiProposal, aiQuestion, environment, projectId]);

  const runSql = useCallback(async () => {
    setQueryLoading(true);
    try {
      const res = await analyticsApi.query({ sql, limit });
      setQueryResult(res.data);
    } catch (error) {
      message.error(error?.response?.data?.error || 'SQL 查询失败');
    } finally {
      setQueryLoading(false);
    }
  }, [limit, sql]);

  const downloadCsv = useCallback(async (values) => {
    if (!projectId) {
      message.warning('请选择项目');
      return;
    }
    setLoading(true);
    try {
      const res = await analyticsApi.export({
        ...values,
        project_id: projectId,
        environment: values.table_name === 'devices' ? values.environment || environment : values.environment || '',
        start_time: values.range?.[0]?.toISOString(),
        end_time: values.range?.[1]?.toISOString(),
      }, { format: 'csv' });
      const blob = res instanceof Blob ? res : new Blob([res], { type: 'text/csv;charset=utf-8' });
      const url = URL.createObjectURL(blob);
      const anchor = document.createElement('a');
      anchor.href = url;
      anchor.download = `yanhuang_${values.table_name}_${dayjs().format('YYYYMMDD_HHmmss')}.csv`;
      anchor.click();
      URL.revokeObjectURL(url);
      message.success('CSV 导出已开始');
    } catch (error) {
      message.error(error?.response?.data?.error || '导出失败');
    } finally {
      setLoading(false);
    }
  }, [environment, projectId]);

  const runFunnel = useCallback(async (values) => {
    setLoading(true);
    try {
      const res = await analyticsApi.funnel({
        project_id: projectId,
        environment,
        steps: values.steps.map((step) => ({
          event_name: step.event_name,
          property_key: step.property_key || undefined,
          property_value: step.property_value || undefined,
        })),
        start_time: values.range[0].toISOString(),
        end_time: values.range[1].toISOString(),
        window_hours: values.window_hours,
      });
      setFunnelResult(res.data);
    } catch (error) {
      message.error(error?.response?.data?.error || '漏斗计算失败');
    } finally {
      setLoading(false);
    }
  }, [environment, projectId]);

  const runRetention = useCallback(async (values) => {
    setLoading(true);
    try {
      const res = await analyticsApi.retention({
        project_id: projectId,
        environment,
        start_time: values.range[0].toISOString(),
        end_time: values.range[1].toISOString(),
        windows: (values.windows || '1,7,14,30').split(',').map((value) => Number(value.trim())).filter(Boolean),
      });
      setRetentionResult(res.data);
    } catch (error) {
      message.error(error?.response?.data?.error || '留存计算失败');
    } finally {
      setLoading(false);
    }
  }, [environment, projectId]);

  const runProperties = useCallback(async (values) => {
    setLoading(true);
    try {
      const res = await analyticsApi.eventProperties({
        project_id: projectId,
        environment,
        event_name: values.event_name,
        property_key: values.property_key,
        start_time: values.range[0].toISOString(),
        end_time: values.range[1].toISOString(),
        limit: values.limit || 20,
      });
      setPropertyResult(res.data);
    } catch (error) {
      message.error(error?.response?.data?.error || '事件属性分析失败');
    } finally {
      setLoading(false);
    }
  }, [environment, projectId]);

  const sqlColumns = useMemo(() => (
    queryResult?.columns?.map((column) => ({
      title: column,
      dataIndex: column,
      key: column,
      ellipsis: true,
      render: (value) => (value === null || value === undefined ? '-' : String(value)),
    })) || []
  ), [queryResult]);

  const exportTableName = Form.useWatch('table_name', exportForm) || 'devices';

  const content = (
    <>
      {!fixedProjectId && (
        <FilterBar>
          <span>项目</span>
          <Select
            showSearch
            optionFilterProp="label"
            style={{ width: 280 }}
            value={projectId || undefined}
            onChange={setSelectedProjectId}
            options={projects.map((item) => ({ value: item.id, label: item.name }))}
          />
          <span>环境</span>
          <Select style={{ width: 150 }} value={environment} onChange={setEnvironment} options={[
            { value: '', label: '全部' },
            { value: 'dev', label: '开发环境' },
            { value: 'staging', label: '预发布环境' },
            { value: 'production', label: '生产环境' },
          ]} />
          <Tag color="blue">SQL 仅允许 SELECT、表白名单和行数上限</Tag>
        </FilterBar>
      )}
      {fixedProjectId && (
        <FilterBar>
          <span>环境</span>
          <Select style={{ width: 150 }} value={environment} onChange={setEnvironment} options={[
            { value: '', label: '全部' },
            { value: 'dev', label: '开发环境' },
            { value: 'staging', label: '预发布环境' },
            { value: 'production', label: '生产环境' },
          ]} />
          <Tag color="blue">SQL 仅允许 SELECT、表白名单和行数上限</Tag>
        </FilterBar>
      )}

      <Tabs
        activeKey={activeTab}
        onChange={setActiveTab}
        items={[
          {
            key: 'sql',
            label: 'SQL 查询',
            children: (
              <SectionCard>
                <Space direction="vertical" style={{ width: '100%' }}>
                  {aiStatus.enabled && hasPermission(user, 'ai', 'use') && (
                    <div style={{ border: '1px solid #E4E7EC', borderRadius: 8, padding: 12, background: '#F8FAFC' }}>
                      <Space wrap style={{ width: '100%' }}>
                        <Input
                          style={{ width: 'min(620px, 80vw)' }}
                          prefix={<RobotOutlined />}
                          placeholder="用自然语言描述取数问题，例如：最近7天小米机型支付失败事件按系统版本分布"
                          value={aiQuestion}
                          onChange={(e) => setAiQuestion(e.target.value)}
                          onPressEnter={generateAI}
                        />
                        <Button type="primary" loading={aiGenerating} onClick={generateAI} disabled={!projectId}>
                          生成 SQL
                        </Button>
                      </Space>
                      {aiFallback && (
                        <Alert style={{ marginTop: 12 }} type="warning" showIcon
                          message="AI 暂不可用，已回退到手动 SQL"
                          description={`${aiFallback}。你仍可在下方编辑并执行 SQL。`}
                        />
                      )}
                      {aiProposal?.clarify && (
                        <Alert style={{ marginTop: 12 }} type="info" showIcon message="需要补充信息" description={aiProposal.clarify} />
                      )}
                      {aiProposal?.blocked && (
                        <Alert style={{ marginTop: 12 }} type="error" showIcon
                          message="AI 生成的 SQL 未通过安全校验"
                          description={`${aiProposal.blockReason}。请手动修改 SQL 或换一种问法。`}
                        />
                      )}
                      {aiProposal?.sql && !aiProposal.blocked && (
                        <div style={{ marginTop: 12 }}>
                          <Alert type="success" showIcon
                            message="已生成 SQL，请先确认再执行"
                            description={aiProposal.explanation || '确认无误后点击“确认执行”，也可在下方手动修改。'}
                          />
                          <Button style={{ marginTop: 10 }} type="primary" icon={<CheckCircleOutlined />}
                            loading={aiExecuting} onClick={executeAI} disabled={!projectId}>
                            确认执行
                          </Button>
                        </div>
                      )}
                    </div>
                  )}
                  <TextArea rows={8} value={sql} onChange={(e) => setSql(e.target.value)} />
                  <Space>
                    <InputNumber min={1} max={5000} value={limit} onChange={setLimit} addonBefore="行数" />
                    <Button type="primary" icon={<SearchOutlined />} loading={queryLoading} onClick={runSql} disabled={!projectId}>
                      执行查询
                    </Button>
                  </Space>
                  {queryResult && (
                    <>
                      <Alert type="success" showIcon
                        message={`${queryResult.row_count} 行${queryResult.cached ? '（缓存）' : ''}${queryResult.truncated ? '（已截断）' : ''}`}
                      />
                      <Table
                        rowKey="rowKey"
                        size="small"
                        scroll={{ x: 'max-content' }}
                        dataSource={toRows(queryResult.columns, queryResult.rows)}
                        columns={sqlColumns}
                        pagination={{ pageSize: 20 }}
                      />
                    </>
                  )}
                </Space>
              </SectionCard>
            ),
          },
          {
            key: 'export',
            label: '数据导出',
            children: (
              <SectionCard>
                <Form
                  form={exportForm}
                  layout="vertical"
                  initialValues={{ table_name: 'devices', columns: ['device_id', 'manufacturer', 'model', 'os_version', 'rom_version', 'last_seen_at'], limit: 1000, environment }}
                  onFinish={downloadCsv}
                >
                  <Space wrap>
                    <Form.Item name="table_name" label="数据表" rules={[{ required: true }]}>
                      <Select style={{ width: 220 }} options={TABLES} />
                    </Form.Item>
                    <Form.Item name="limit" label="最大行数">
                      <InputNumber min={1} max={10000} />
                    </Form.Item>
                    <Form.Item name="range" label="时间范围">
                      <DatePicker.RangePicker showTime />
                    </Form.Item>
                  </Space>
                  <Form.Item name="columns" label="导出字段" rules={[{ required: true }]}>
                    <Select
                      mode="multiple"
                      maxTagCount={8}
                      options={(COLUMN_OPTIONS[exportTableName] || []).map((value) => ({ value, label: value }))}
                    />
                  </Form.Item>
                  <Button type="primary" htmlType="submit" icon={<DownloadOutlined />} loading={loading} disabled={!projectId}>
                    导出 CSV
                  </Button>
                </Form>
              </SectionCard>
            ),
          },
          {
            key: 'funnel',
            label: '留存漏斗',
            children: (
              <SectionCard>
                <Form form={funnelForm} layout="vertical" onFinish={runFunnel} initialValues={{
                  range: [dayjs().subtract(7, 'day'), dayjs()], window_hours: 24,
                  steps: [{ event_name: 'demo_view_product' }, { event_name: 'demo_add_cart' }, { event_name: 'demo_checkout_completed' }],
                }}>
                  <Form.Item name="range" label="时间范围" rules={[{ required: true }]}>
                    <DatePicker.RangePicker showTime />
                  </Form.Item>
                  <Form.Item name="window_hours" label="步骤窗口（小时）">
                    <InputNumber min={1} max={720} />
                  </Form.Item>
                  <Form.List name="steps">
                    {(fields, { add, remove }) => (
                      <>
                        {fields.map((field) => (
                          <Space key={field.key} align="baseline">
                            <Form.Item name={[field.name, 'event_name']} rules={[{ required: true }]}>
                              <Input placeholder="事件名" style={{ width: 220 }} />
                            </Form.Item>
                            <Form.Item name={[field.name, 'property_key']}>
                              <Input placeholder="属性键（可选）" style={{ width: 180 }} />
                            </Form.Item>
                            <Form.Item name={[field.name, 'property_value']}>
                              <Input placeholder="属性值（可选）" style={{ width: 180 }} />
                            </Form.Item>
                            <Button danger onClick={() => remove(field.name)}>删除</Button>
                          </Space>
                        ))}
                        <Button icon={<ReloadOutlined />} onClick={() => add({ event_name: '' })}>添加步骤</Button>
                      </>
                    )}
                  </Form.List>
                  <Button type="primary" htmlType="submit" loading={loading} disabled={!projectId}>计算漏斗</Button>
                </Form>
                {funnelResult && (
                  <Table
                    style={{ marginTop: 16 }}
                    rowKey="name"
                    pagination={false}
                    dataSource={funnelResult.steps}
                    columns={[
                      { title: '步骤', dataIndex: 'name', key: 'name' },
                      { title: '设备数', dataIndex: 'devices', key: 'devices' },
                      { title: '转化', dataIndex: 'conversion', key: 'conversion', render: (v) => `${v}%` },
                      { title: '流失', dataIndex: 'dropoff', key: 'dropoff' },
                    ]}
                  />
                )}
              </SectionCard>
            ),
          },
          {
            key: 'retention',
            label: '用户留存',
            children: (
              <SectionCard>
                <Form form={retentionForm} layout="vertical" onFinish={runRetention} initialValues={{
                  range: [dayjs().subtract(28, 'day'), dayjs()], windows: '1,3,7,14,30',
                }}>
                  <Form.Item name="range" label="时间范围" rules={[{ required: true }]}>
                    <DatePicker.RangePicker />
                  </Form.Item>
                  <Form.Item name="windows" label="留存窗口">
                    <Input placeholder="1,3,7,14,30" />
                  </Form.Item>
                  <Button type="primary" htmlType="submit" loading={loading} disabled={!projectId}>计算留存</Button>
                </Form>
                {retentionResult && (
                  <Table
                    style={{ marginTop: 16 }}
                    rowKey="cohort_date"
                    pagination={{ pageSize: 14 }}
                    dataSource={retentionResult.cohorts}
                    columns={[
                      { title: '首日', dataIndex: 'cohort_date', key: 'cohort_date' },
                      { title: '用户数', dataIndex: 'users', key: 'users' },
                      {
                        title: '后续留存',
                        key: 'points',
                        render: (_, record) => record.points.map((point) => `${point.day}d: ${point.rate}%`).join(' | '),
                      },
                    ]}
                  />
                )}
              </SectionCard>
            ),
          },
          {
            key: 'properties',
            label: '事件属性',
            children: (
              <SectionCard>
                <Form form={propertyForm} layout="vertical" onFinish={runProperties} initialValues={{
                  range: [dayjs().subtract(7, 'day'), dayjs()], limit: 20,
                }}>
                  <Space wrap>
                    <Form.Item name="event_name" label="事件名" rules={[{ required: true }]}>
                      <Input placeholder="demo_view_product" />
                    </Form.Item>
                    <Form.Item name="property_key" label="属性键" rules={[{ required: true }]}>
                      <Input placeholder="category" />
                    </Form.Item>
                    <Form.Item name="limit" label="Top N">
                      <InputNumber min={1} max={200} />
                    </Form.Item>
                    <Form.Item name="range" label="时间范围" rules={[{ required: true }]}>
                      <DatePicker.RangePicker showTime />
                    </Form.Item>
                  </Space>
                  <Button type="primary" htmlType="submit" loading={loading} disabled={!projectId}>分析属性</Button>
                </Form>
                {propertyResult && (
                  <Table
                    style={{ marginTop: 16 }}
                    rowKey="value"
                    pagination={{ pageSize: 20 }}
                    dataSource={propertyResult.values}
                    columns={[
                      { title: '属性值', dataIndex: 'value', key: 'value' },
                      { title: '事件数', dataIndex: 'events', key: 'events' },
                      { title: '设备数', dataIndex: 'devices', key: 'devices' },
                      { title: '占比', dataIndex: 'percentage', key: 'percentage', render: (v) => `${v}%` },
                    ]}
                  />
                )}
              </SectionCard>
            ),
          },
        ]}
      />
    </>
  );

  if (embedded) return content;

  return (
    <PageShell title="数据分析" description="SQL、漏斗、留存、事件属性和合规导出统一入口。">
      {content}
    </PageShell>
  );
}

export default AnalyticsPage;