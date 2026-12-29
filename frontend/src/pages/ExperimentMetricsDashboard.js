import React, { useCallback, useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import {
  Alert,
  Button,
  Col,
  DatePicker,
  Progress,
  Row,
  Space,
  Tag,
  Typography,
  message,
} from 'antd';
import {
  ExperimentOutlined,
  ReloadOutlined,
  RiseOutlined,
  SafetyCertificateOutlined,
} from '@ant-design/icons';
import dayjs from 'dayjs';
import { AIMarkdown, DataTable, MetricCard, PageShell, SectionCard, StatusTag } from '../components';
import { aiApi, experimentMetricApi } from '../api/api';
import { getErrorMessage } from '../utils/labels';
import { spacing } from '../theme/tokens';

const { Text } = Typography;

function ExperimentMetricsDashboard({ experimentId: fixedExperimentId, embedded = false }) {
  const routeParams = useParams();
  const id = fixedExperimentId || routeParams.id;
  const [dashboard, setDashboard] = useState(null);
  const [loading, setLoading] = useState(false);
  const [range, setRange] = useState([dayjs().subtract(7, 'day'), dayjs()]);
  const [insight, setInsight] = useState(null);
  const [insightLoading, setInsightLoading] = useState(false);
  const [insightError, setInsightError] = useState('');

  const fetchDashboard = useCallback(async () => {
    setLoading(true);
    try {
      const res = await experimentMetricApi.dashboard(id, {
        start_time: range[0]?.toISOString(),
        end_time: range[1]?.toISOString(),
        confidence: 0.95,
      });
      setDashboard(res.data);
    } catch (error) {
      message.error(getErrorMessage(error, '获取实验指标失败'));
    } finally {
      setLoading(false);
    }
  }, [id, range]);

  useEffect(() => {
    fetchDashboard();
  }, [fetchDashboard]);

  const generateInsight = async () => {
    setInsightLoading(true);
    setInsightError('');
    try {
      const res = await aiApi.experimentInsight(id);
      setInsight(res.data);
    } catch (error) {
      setInsightError(error?.response?.data?.error || error.message || 'AI 解读不可用');
    } finally {
      setInsightLoading(false);
    }
  };

  const primary = dashboard?.metrics?.find((item) => item.primary) || dashboard?.metrics?.[0];
  const totalSamples = (primary?.variants || []).reduce((sum, item) => sum + (item.count || 0), 0);
  const significantCount = (primary?.variants || []).filter((item) => item.significant).length;

  const columns = [
    {
      title: '变体',
      dataIndex: 'variant_name',
      key: 'variant_name',
      fixed: 'left',
      render: (value, record) => (
        <Space>
          <Text strong>{value || record.variant_id}</Text>
          {record.is_control && <Tag>对照组</Tag>}
        </Space>
      ),
    },
    { title: '样本量', dataIndex: 'count', key: 'count', width: 110 },
    { title: '均值', dataIndex: 'mean', key: 'mean', width: 120, render: (value) => Number(value || 0).toFixed(4) },
    {
      title: '相对提升',
      dataIndex: 'lift',
      key: 'lift',
      width: 120,
      render: (value) => `${Number(value || 0).toFixed(2)}%`,
    },
    {
      title: '95% 置信区间',
      key: 'confidence_interval',
      width: 220,
      render: (_, record) => record.is_control
        ? '-'
        : `${Number(record.ci_lower || 0).toFixed(4)} 至 ${Number(record.ci_upper || 0).toFixed(4)}`,
    },
    { title: '原始 p 值', dataIndex: 'p_value', key: 'p_value', width: 130, render: (value) => Number(value || 0).toFixed(6) },
    { title: 'BH 校正 p', dataIndex: 'adjusted_p_value', key: 'adjusted_p_value', width: 130, render: (value) => Number(value || 0).toFixed(6) },
    {
      title: '贝叶斯胜出概率',
      dataIndex: 'bayesian_win_probability',
      key: 'bayesian_win_probability',
      width: 170,
      render: (value, record) => record.is_control ? '-' : `${Number(value || 0).toFixed(2)}%`,
    },
    {
      title: '结论',
      dataIndex: 'significant',
      key: 'significant',
      width: 110,
      render: (value) => <StatusTag value={value ? 'active' : 'draft'} label={value ? '显著' : '不显著'} />,
    },
  ];

  const content = (
    <>
      <Space wrap style={{ marginBottom: spacing.md }}>
        <DatePicker.RangePicker showTime value={range} onChange={setRange} />
        <Button icon={<ReloadOutlined />} onClick={fetchDashboard}>刷新</Button>
      </Space>
      <Row gutter={[spacing.md, spacing.md]}>
        <Col xs={12} lg={6}><MetricCard title="核心指标" value={primary?.metric_name || '暂无'} icon={<ExperimentOutlined />} /></Col>
        <Col xs={12} lg={6}><MetricCard title="总样本量" value={totalSamples} loading={loading} /></Col>
        <Col xs={12} lg={6}><MetricCard title="显著变体" value={significantCount} tone={significantCount ? 'success' : 'default'} loading={loading} /></Col>
        <Col xs={12} lg={6}><MetricCard title="推荐结论" value={primary?.recommended_variant_id ? '已形成' : '观察中'} icon={<SafetyCertificateOutlined />} tone={primary?.recommended_variant_id ? 'success' : 'warning'} /></Col>
      </Row>

      {loading && <Alert style={{ marginTop: spacing.md }} message="正在重新计算统计结果" type="info" showIcon />}
      {!loading && !dashboard?.metrics?.length && (
        <Alert style={{ marginTop: spacing.md }} message="当前时间范围内没有指标上报数据" type="warning" showIcon />
      )}

      <Row gutter={[spacing.md, spacing.md]} style={{ marginTop: spacing.md }}>
        {(dashboard?.metrics || []).map((metric) => (
          <Col xs={24} key={metric.metric_name}>
            <SectionCard
              title={metric.metric_name}
              extra={(
                <Space>
                  <Tag color={metric.primary ? 'blue' : undefined}>{metric.primary ? '核心指标' : '普通指标'}</Tag>
                  <Text type="secondary">方向：{metric.better_direction === 'lower' ? '越低越好' : '越高越好'}</Text>
                </Space>
              )}
            >
              <Row gutter={[spacing.md, spacing.md]} style={{ marginBottom: spacing.md }}>
                <Col xs={24} md={16}>
                  <Alert
                    message={metric.recommendation}
                    description="建议结合样本量、运行时长和业务波动解读；校正后 p 值用于控制多重比较假阳性。"
                    type={metric.recommended_variant_id ? 'success' : 'info'}
                    showIcon
                  />
                </Col>
                <Col xs={24} md={8}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                    <Progress type="circle" percent={Math.min(Math.round(totalSamples / 100), 100)} size={72} />
                    <div><Text type="secondary">样本进度</Text><Space><RiseOutlined /><Text strong>{totalSamples}</Text></Space></div>
                  </div>
                </Col>
              </Row>
              <DataTable
                size="small"
                pagination={false}
                columns={columns}
                dataSource={metric.variants}
                rowKey={(record) => `${record.variant_id}-${record.metric_name}`}
              />
            </SectionCard>
          </Col>
        ))}
      </Row>

      <SectionCard
        title="AI 解读"
        style={{ marginTop: spacing.md }}
        extra={<Button icon={<ExperimentOutlined />} loading={insightLoading} onClick={generateInsight}>生成 AI 解读</Button>}
      >
        {insightError && (
          <Alert type="warning" showIcon message="AI 解读暂不可用" description={`${insightError}。统计数据和推荐结论仍可正常使用。`} />
        )}
        {insight && (
          <>
            {insight.fallback && (
              <Alert style={{ marginBottom: 12 }} type="info" showIcon message="AI Provider 不可用，已降级为本地规则解读" />
            )}
            <AIMarkdown content={insight.markdown} />
          </>
        )}
        {!insight && !insightError && (
          <Text type="secondary">点击“生成 AI 解读”对显著性、置信区间、校正 p 值和贝叶斯胜出概率生成通俗解释。输出会在 DOMPurify 清洗后渲染。</Text>
        )}
      </SectionCard>
    </>
  );

  if (embedded) return content;

  return (
    <PageShell title="实验决策看板" description="结合频率检验、多重比较校正和贝叶斯胜出概率评估实验结果。">
      {content}
    </PageShell>
  );
}

export default ExperimentMetricsDashboard;
