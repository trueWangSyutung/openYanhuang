import React, { useCallback, useEffect, useState } from 'react';
import {
  Button,
  Col,
  Progress,
  Row,
  Select,
  Space,
  Table,
  Typography,
  message,
} from 'antd';
import { ReloadOutlined, ThunderboltOutlined, WarningOutlined } from '@ant-design/icons';
import { DataTable, MetricCard, PageShell, SectionCard } from '../components';
import { aiApi, projectApi } from '../api/api';
import { getErrorMessage } from '../utils/labels';
import { spacing } from '../theme/tokens';

const { Text } = Typography;

function AIUsage() {
  const [usage, setUsage] = useState(null);
  const [projects, setProjects] = useState([]);
  const [projectId, setProjectId] = useState('');
  const [days, setDays] = useState(30);
  const [loading, setLoading] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await aiApi.usage({ days, project_id: projectId || undefined });
      setUsage(res.data);
    } catch (error) {
      message.error(getErrorMessage(error, '获取 AI 消耗统计失败'));
    } finally {
      setLoading(false);
    }
  }, [days, projectId]);

  useEffect(() => {
    projectApi.list({ page: 1, page_size: 100 })
      .then((res) => setProjects(res.data.items || []))
      .catch(() => {});
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const dailyMax = Math.max(1, ...(usage?.daily || []).map((item) => item.total_tokens || 0));

  return (
    <PageShell
      title="AI 消耗统计"
      description="按时间、场景、模型和项目查看 Token 消耗、调用量与错误率。"
      actions={(
        <Space wrap>
          <Select style={{ width: 140 }} value={days} onChange={setDays} options={[
            { value: 7, label: '近 7 天' }, { value: 30, label: '近 30 天' }, { value: 90, label: '近 90 天' },
          ]} />
          <Select allowClear showSearch optionFilterProp="label" style={{ width: 220 }} value={projectId || undefined}
            placeholder="全部项目" onChange={(v) => setProjectId(v || '')}
            options={projects.map((p) => ({ value: p.id, label: p.name }))} />
          <Button icon={<ReloadOutlined />} onClick={load}>刷新</Button>
        </Space>
      )}
    >
      <Row gutter={[spacing.md, spacing.md]}>
        <Col xs={12} lg={6}><MetricCard title="调用次数" value={usage?.total_calls || 0} icon={<ThunderboltOutlined />} loading={loading} /></Col>
        <Col xs={12} lg={6}><MetricCard title="总 Token" value={(usage?.total_tokens || 0).toLocaleString()} loading={loading} /></Col>
        <Col xs={12} lg={6}><MetricCard title="错误调用" value={usage?.error_calls || 0} tone="danger" icon={<WarningOutlined />} loading={loading} /></Col>
        <Col xs={12} lg={6}>
          <MetricCard
            title="今日全局 Token"
            value={(usage?.global_daily_used || 0).toLocaleString()}
            suffix={`/ ${(usage?.global_daily_budget || 0).toLocaleString()}`}
            tone="brand"
            loading={loading}
          />
        </Col>
      </Row>

      <Row gutter={[spacing.md, spacing.md]} style={{ marginTop: spacing.md }}>
        <Col xs={24} lg={16}>
          <SectionCard title="每日 Token 趋势">
            {(usage?.daily || []).length ? (
              <Space direction="vertical" size={10} style={{ width: '100%' }}>
                {usage.daily.map((item) => (
                  <div key={item.date}>
                    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                      <Text>{item.date}</Text>
                      <Text type="secondary">{item.calls} 次 · {item.total_tokens.toLocaleString()} tokens</Text>
                    </div>
                    <Progress percent={Math.round((item.total_tokens / dailyMax) * 100)} showInfo={false} />
                  </div>
                ))}
              </Space>
            ) : <Text type="secondary">暂无消耗数据</Text>}
          </SectionCard>
        </Col>
        <Col xs={24} lg={8}>
          <SectionCard title="今日预算使用">
            <Progress
              type="dashboard"
              percent={usage?.global_daily_budget ? Math.min(100, Math.round((usage.global_daily_used / usage.global_daily_budget) * 100)) : 0}
            />
            <Text type="secondary">全局每日预算用于防止异常消耗；项目级预算可在 AI 管理中配置。</Text>
          </SectionCard>
        </Col>
      </Row>

      <Row gutter={[spacing.md, spacing.md]} style={{ marginTop: spacing.md }}>
        <Col xs={24} lg={10}>
          <SectionCard title="按场景">
            <DataTable
              size="small"
              pagination={false}
              columns={[
                { title: '场景', dataIndex: 'scene', key: 'scene' },
                { title: '调用', dataIndex: 'calls', key: 'calls' },
                { title: '错误', dataIndex: 'errors', key: 'errors' },
                { title: 'Token', dataIndex: 'total_tokens', key: 'total_tokens', render: (v) => v.toLocaleString() },
                { title: '平均耗时', dataIndex: 'avg_latency_ms', key: 'avg_latency_ms', render: (v) => `${Math.round(v)} ms` },
              ]}
              data={usage?.by_scene || []}
              rowKey="scene"
            />
          </SectionCard>
        </Col>
        <Col xs={24} lg={14}>
          <SectionCard title="按模型">
            <DataTable
              size="small"
              pagination={false}
              columns={[
                { title: '模型', dataIndex: 'model', key: 'model' },
                { title: '调用', dataIndex: 'calls', key: 'calls' },
                { title: '错误', dataIndex: 'errors', key: 'errors' },
                { title: 'Prompt', dataIndex: 'prompt_tokens', key: 'prompt_tokens', render: (v) => v.toLocaleString() },
                { title: 'Completion', dataIndex: 'completion_tokens', key: 'completion_tokens', render: (v) => v.toLocaleString() },
                { title: '总 Token', dataIndex: 'total_tokens', key: 'total_tokens', render: (v) => v.toLocaleString() },
              ]}
              data={usage?.by_model || []}
              rowKey="model"
            />
          </SectionCard>
        </Col>
      </Row>

      <SectionCard title="按项目" style={{ marginTop: spacing.md }}>
        <Table
          rowKey="project_id"
          loading={loading}
          dataSource={usage?.projects || []}
          pagination={false}
          columns={[
            { title: '项目', dataIndex: 'project_id', key: 'project_id' },
            { title: '调用次数', dataIndex: 'calls', key: 'calls' },
            { title: '总 Token', dataIndex: 'total_tokens', key: 'total_tokens', render: (v) => v.toLocaleString() },
          ]}
        />
      </SectionCard>
    </PageShell>
  );
}

export default AIUsage;
