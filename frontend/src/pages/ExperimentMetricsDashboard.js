import React, { useCallback, useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Alert,
  Button,
  Card,
  Col,
  DatePicker,
  Progress,
  Row,
  Space,
  Statistic,
  Table,
  Tag,
  Typography,
  message,
} from 'antd';
import { ArrowLeftOutlined, ReloadOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';
import { experimentMetricApi } from '../api/api';
import { getErrorMessage } from '../utils/labels';

const { Title } = Typography;

function ExperimentMetricsDashboard() {
  const { id } = useParams();
  const navigate = useNavigate();
  const [dashboard, setDashboard] = useState(null);
  const [loading, setLoading] = useState(false);
  const [range, setRange] = useState([dayjs().subtract(7, 'day'), dayjs()]);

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

  const columns = [
    { title: '变体', dataIndex: 'variant_name', key: 'variant_name', render: (value, record) => (
      <Space>{value || record.variant_id}{record.is_control && <Tag>对照组</Tag>}</Space>
    ) },
    { title: '样本量', dataIndex: 'count', key: 'count' },
    { title: '均值', dataIndex: 'mean', key: 'mean', render: (value) => value.toFixed(4) },
    { title: '标准差', dataIndex: 'std_dev', key: 'std_dev', render: (value) => value.toFixed(4) },
    { title: '相对变化', dataIndex: 'lift', key: 'lift', render: (value) => `${value.toFixed(2)}%` },
    { title: 'P 值', dataIndex: 'p_value', key: 'p_value', render: (value) => value.toFixed(6) },
    { title: '显著性', dataIndex: 'significant', key: 'significant', render: (value) => (
      <Tag color={value ? 'green' : 'default'}>{value ? '显著' : '不显著'}</Tag>
    ) },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <Title level={4} style={{ margin: 0 }}>实验指标看板</Title>
        <Space>
          <DatePicker.RangePicker showTime value={range} onChange={setRange} />
          <Button icon={<ReloadOutlined />} onClick={fetchDashboard}>刷新</Button>
          <Button icon={<ArrowLeftOutlined />} onClick={() => navigate(-1)}>返回</Button>
        </Space>
      </div>
      {loading && <Alert message="正在计算统计显著性" type="info" showIcon style={{ marginBottom: 16 }} />}
      {dashboard?.metrics?.length === 0 && !loading && <Alert message="当前时间范围内没有指标上报数据" type="warning" showIcon />}
      <Row gutter={[16, 16]}>
        {(dashboard?.metrics || []).map((metric) => (
          <Col xs={24} xl={12} key={metric.metric_name}>
            <Card
              title={metric.metric_name}
              extra={<Tag color={metric.primary ? 'blue' : 'default'}>{metric.primary ? '核心指标' : '普通指标'}</Tag>}
            >
              <Row gutter={12} style={{ marginBottom: 16 }}>
                <Col span={8}><Statistic title="对照组均值" value={metric.control_mean} precision={4} /></Col>
                <Col span={8}><Statistic title="胜出推荐" value={metric.recommended_variant_id ? '有' : '暂无'} /></Col>
                <Col span={8}>
                  <div style={{ marginTop: 8 }}>
                    <Progress type="dashboard" percent={Math.min(metric.variants.reduce((sum, item) => sum + item.count, 0) / 100, 100)} size={72} />
                  </div>
                </Col>
              </Row>
              <Alert
                message={metric.recommendation}
                description={`推荐方向：${metric.better_direction === 'lower' ? '越低越好' : '越高越好'}；置信水平 95%`}
                type={metric.recommended_variant_id ? 'success' : 'info'}
                style={{ marginBottom: 16 }}
              />
              <Table rowKey={(record) => `${record.variant_id}-${record.metric_name}`} size="small" columns={columns} dataSource={metric.variants} pagination={false} />
            </Card>
          </Col>
        ))}
      </Row>
    </div>
  );
}

export default ExperimentMetricsDashboard;
