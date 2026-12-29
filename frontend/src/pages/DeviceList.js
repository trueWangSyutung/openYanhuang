import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import {
  Alert,
  Button,
  Card,
  Col,
  DatePicker,
  Descriptions,
  Empty,
  Form,
  Input,
  Modal,
  Progress,
  Row,
  Select,
  Space,
  Statistic,
  Table,
  Tag,
  Typography,
  message,
} from 'antd';
import {
  BarChartOutlined,
  DeleteOutlined,
  DesktopOutlined,
  PlayCircleOutlined,
  ReloadOutlined,
  SafetyCertificateOutlined,
  SearchOutlined,
  StopOutlined,
} from '@ant-design/icons';
import { deviceApi, projectApi } from '../api/api';
import { DEVICE_STATUS_COLORS, DEVICE_STATUS_LABELS, getErrorMessage } from '../utils/labels';

const { Title, Text } = Typography;

const ENVIRONMENTS = [
  { value: 'dev', label: '开发环境' },
  { value: 'staging', label: '预发布环境' },
  { value: 'production', label: '生产环境' },
];

const DEVICE_DIMENSIONS = [
  { value: 'manufacturer', label: '制造商' },
  { value: 'brand', label: '品牌' },
  { value: 'model', label: '设备型号' },
  { value: 'os', label: '操作系统' },
  { value: 'os_version', label: '系统版本' },
  { value: 'rom_version', label: 'ROM 版本' },
  { value: 'app_version', label: '应用版本' },
];

function formatTime(value) {
  return value ? new Date(value).toLocaleString() : '-';
}

function DeviceList() {
  const [searchParams, setSearchParams] = useSearchParams();
  const [form] = Form.useForm();
  const [projects, setProjects] = useState([]);
  const [devices, setDevices] = useState([]);
  const [stats, setStats] = useState(null);
  const [loading, setLoading] = useState(false);
  const [statsLoading, setStatsLoading] = useState(false);
  const [pagination, setPagination] = useState({ page: 1, pageSize: 20, total: 0 });
  const [events, setEvents] = useState([]);
  const [selectedDevice, setSelectedDevice] = useState(null);
  const [eventsLoading, setEventsLoading] = useState(false);
  const [hasMoreEvents, setHasMoreEvents] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState(null);
  const [hardDeleteConfirming, setHardDeleteConfirming] = useState(false);
  const [dimension, setDimension] = useState('manufacturer');
  const [dimensionStats, setDimensionStats] = useState([]);
  const [dimensionLoading, setDimensionLoading] = useState(false);

  const projectId = Form.useWatch('project_id', form);
  const environment = Form.useWatch('environment', form);
  const selectedProject = useMemo(
    () => projects.find((item) => item.id === projectId),
    [projects, projectId]
  );

  const fetchProjects = useCallback(async () => {
    try {
      const res = await projectApi.list({ page: 1, page_size: 100 });
      const items = res.data.items || [];
      setProjects(items);
      const initialProject = searchParams.get('project_id') || items[0]?.id;
      if (initialProject && !form.getFieldValue('project_id')) {
        form.setFieldValue('project_id', initialProject);
      }
    } catch (error) {
      message.error(getErrorMessage(error, '获取项目列表失败'));
    }
  }, [form, searchParams]);

  const buildFilters = useCallback(
    (page = 1, pageSize = 20) => {
      const values = form.getFieldsValue();
      return {
        project_id: values.project_id,
        environment: values.environment || undefined,
        app_id: values.app_id || undefined,
        status: values.status || undefined,
        device_id: values.device_id || undefined,
        q: values.q || undefined,
        online: values.online === 'true' ? 'true' : undefined,
        created_from: values.created_range?.[0]?.toISOString(),
        created_to: values.created_range?.[1]?.toISOString(),
        last_seen_from: values.last_seen_range?.[0]?.toISOString(),
        last_seen_to: values.last_seen_range?.[1]?.toISOString(),
        page,
        page_size: pageSize,
      };
    },
    [form]
  );

  const fetchStats = useCallback(async () => {
    const filters = buildFilters();
    if (!filters.project_id) {
      setStats(null);
      return;
    }
    setStatsLoading(true);
    try {
      const res = await deviceApi.stats({
        project_id: filters.project_id,
        environment: filters.environment,
      });
      setStats(res.data);
    } catch (error) {
      message.error(getErrorMessage(error, '获取设备指标失败'));
    } finally {
      setStatsLoading(false);
    }
  }, [buildFilters]);

  const fetchDevices = useCallback(
    async (page = 1, pageSize = 20) => {
      const filters = buildFilters(page, pageSize);
      if (!filters.project_id) {
        setDevices([]);
        setPagination({ page: 1, pageSize, total: 0 });
        return;
      }
      setLoading(true);
      try {
        const res = await deviceApi.list(filters);
        setDevices(res.data.items || []);
        setPagination({
          page: res.data.page || page,
          pageSize: res.data.page_size || pageSize,
          total: res.data.total || 0,
        });
      } catch (error) {
        message.error(getErrorMessage(error, '获取设备列表失败'));
      } finally {
        setLoading(false);
      }
    },
    [buildFilters]
  );

  const fetchDimensions = useCallback(async () => {
    const filters = buildFilters();
    if (!filters.project_id) {
      setDimensionStats([]);
      return;
    }
    setDimensionLoading(true);
    try {
      const res = await deviceApi.dimensionStats({
        project_id: filters.project_id,
        environment: filters.environment,
        dimension,
        top_n: 20,
      });
      setDimensionStats(res.data || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取设备维度统计失败'));
    } finally {
      setDimensionLoading(false);
    }
  }, [buildFilters, dimension]);

  const refresh = useCallback(() => {
    fetchStats();
    fetchDimensions();
    fetchDevices(pagination.page, pagination.pageSize);
  }, [fetchDevices, fetchDimensions, fetchStats, pagination.page, pagination.pageSize]);

  useEffect(() => {
    fetchProjects();
  }, [fetchProjects]);

  useEffect(() => {
    if (projectId) {
      setSearchParams({ project_id: projectId });
      fetchStats();
      fetchDimensions();
      fetchDevices(1, pagination.pageSize);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [projectId, environment, dimension]);

  const handleSearch = () => {
    fetchDevices(1, pagination.pageSize);
    fetchStats();
  };

  const handleReset = () => {
    form.resetFields(['status', 'device_id', 'q', 'online', 'created_range', 'last_seen_range']);
    fetchDevices(1, pagination.pageSize);
    fetchStats();
  };

  const updateDeviceStatus = async (record, status) => {
    try {
      await deviceApi.updateStatus(record.id, status);
      message.success(status === 'disabled' ? '设备已禁用' : '设备已恢复');
      refresh();
    } catch (error) {
      message.error(getErrorMessage(error, '更新设备状态失败'));
    }
  };

  const closeDeleteModal = () => {
    setDeleteTarget(null);
    setHardDeleteConfirming(false);
  };

  const performDelete = async (hard) => {
    try {
      await deviceApi.delete(deleteTarget.id, hard);
      message.success(hard ? '设备及埋点事件已硬删除' : '设备已软删除');
      closeDeleteModal();
      refresh();
    } catch (error) {
      message.error(getErrorMessage(error, hard ? '硬删除失败' : '删除设备失败'));
    }
  };

  const deleteDevice = (record) => {
    setDeleteTarget(record);
    setHardDeleteConfirming(false);
  };

  const resetDeviceIdentifier = (record) => {
    Modal.confirm({
      title: '重置设备标识',
      content: `为设备 ${record.device_id} 生成新的服务端标识？历史埋点仍保留原标识。`,
      onOk: async () => {
        try {
          const res = await deviceApi.resetIdentifier(record.id, '');
          message.success(`设备标识已重置为 ${res.data.device_id}`);
          refresh();
        } catch (error) {
          message.error(getErrorMessage(error, '重置设备标识失败'));
        }
      },
    });
  };

  const anonymizeDevice = (record) => {
    Modal.confirm({
      title: '匿名化设备数据',
      content: `将清除设备画像并把历史埋点迁移到匿名标识，操作后不可恢复。确认继续吗？`,
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          const res = await deviceApi.anonymize(record.id);
          message.success(`设备已匿名化为 ${res.data.device_id}`);
          refresh();
        } catch (error) {
          message.error(getErrorMessage(error, '设备匿名化失败'));
        }
      },
    });
  };

  const fetchEvents = useCallback(
    async (device, append = false) => {
      setEventsLoading(true);
      try {
        const params = {
          project_id: device.project_id,
          environment: device.environment,
          device_id: device.device_id,
          limit: 50,
        };
        if (append && events.length > 0) {
          const last = events[events.length - 1];
          params.before_time = last.event_time;
          params.before_id = last.id;
        }
        const res = await deviceApi.listEvents(params);
        const items = res.data.items || [];
        setEvents((current) => (append ? [...current, ...items] : items));
        setHasMoreEvents(Boolean(res.data.has_more));
      } catch (error) {
        message.error(getErrorMessage(error, '获取埋点事件失败'));
      } finally {
        setEventsLoading(false);
      }
    },
    [events]
  );

  const openEvents = (device) => {
    setSelectedDevice(device);
    setEvents([]);
    setHasMoreEvents(false);
    fetchEvents(device);
  };

  const columns = [
    {
      title: '设备 ID',
      dataIndex: 'device_id',
      key: 'device_id',
      render: (value) => (
        <Text copyable={{ text: value }} style={{ maxWidth: 220 }} ellipsis>
          {value}
        </Text>
      ),
    },
    {
      title: '应用',
      dataIndex: ['app', 'name'],
      key: 'app',
      render: (value, record) => value || record.app_id,
    },
    {
      title: '环境',
      dataIndex: 'environment',
      key: 'environment',
    },
    { title: '制造商', dataIndex: 'manufacturer', key: 'manufacturer', render: (value) => value || '-' },
    { title: '型号', dataIndex: 'model', key: 'model', render: (value) => value || '-' },
    { title: '系统', dataIndex: 'os', key: 'os', render: (value) => value || '-' },
    { title: '系统版本', dataIndex: 'os_version', key: 'os_version', render: (value) => value || '-' },
    { title: 'ROM', dataIndex: 'rom_version', key: 'rom_version', render: (value) => value || '-' },
    {
      title: '注册状态',
      dataIndex: 'status',
      key: 'status',
      render: (value) => (
        <Tag color={DEVICE_STATUS_COLORS[value] || 'default'}>
          {DEVICE_STATUS_LABELS[value] || value}
        </Tag>
      ),
    },
    {
      title: '存活状态',
      dataIndex: 'online',
      key: 'online',
      render: (value, record) =>
        record.status === 'disabled' ? (
          <Tag>已禁用</Tag>
        ) : (
          <Tag color={value ? 'green' : 'default'}>{value ? '在线' : '离线'}</Tag>
        ),
    },
    {
      title: '最后上报',
      dataIndex: 'last_seen_at',
      key: 'last_seen_at',
      render: formatTime,
    },
    {
      title: '事件数',
      dataIndex: 'event_count',
      key: 'event_count',
      render: (value) => value || 0,
    },
    {
      title: '操作',
      key: 'actions',
      render: (_, record) => (
        <Space>
          <Button type="link" icon={<BarChartOutlined />} onClick={() => openEvents(record)}>
            埋点事件
          </Button>
          {record.status === 'disabled' ? (
            <Button type="link" icon={<PlayCircleOutlined />} onClick={() => updateDeviceStatus(record, 'registered')}>
              恢复
            </Button>
          ) : (
            <Button type="link" icon={<StopOutlined />} onClick={() => updateDeviceStatus(record, 'disabled')}>
              禁用
            </Button>
          )}
          <Button type="link" icon={<ReloadOutlined />} onClick={() => resetDeviceIdentifier(record)}>
            重置标识
          </Button>
          <Button type="link" danger icon={<SafetyCertificateOutlined />} onClick={() => anonymizeDevice(record)}>
            匿名化
          </Button>
          <Button type="link" danger icon={<DeleteOutlined />} onClick={() => deleteDevice(record)}>
            删除
          </Button>
        </Space>
      ),
    },
  ];

  const eventColumns = [
    { title: '事件名', dataIndex: 'event_name', key: 'event_name' },
    { title: '发生时间', dataIndex: 'event_time', key: 'event_time', render: formatTime },
    {
      title: '数据大小',
      dataIndex: 'payload_bytes',
      key: 'payload_bytes',
      render: (value) => `${((value || 0) / 1024).toFixed(1)} KB`,
    },
    { title: '事件 ID', dataIndex: 'event_id', key: 'event_id' },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <Title level={4} style={{ margin: 0 }}>
          设备与埋点
        </Title>
        <Button icon={<ReloadOutlined />} onClick={refresh} disabled={!projectId}>
          刷新
        </Button>
      </div>

      <Card style={{ marginBottom: 16 }}>
        <Form
          form={form}
          layout="vertical"
          initialValues={{ project_id: searchParams.get('project_id') || undefined, online: undefined }}
        >
          <Row gutter={12}>
            <Col xs={24} md={8} lg={6}>
              <Form.Item name="project_id" label="项目" rules={[{ required: true, message: '请选择项目' }]}>
                <Select
                  showSearch
                  optionFilterProp="label"
                  placeholder="选择项目"
                  options={projects.map((item) => ({ value: item.id, label: item.name }))}
                />
              </Form.Item>
            </Col>
            <Col xs={24} md={8} lg={4}>
              <Form.Item name="environment" label="环境">
                <Select allowClear placeholder="全部环境" options={ENVIRONMENTS} />
              </Form.Item>
            </Col>
            <Col xs={24} md={8} lg={4}>
              <Form.Item name="status" label="注册状态">
                <Select
                  allowClear
                  placeholder="全部"
                  options={Object.entries(DEVICE_STATUS_LABELS).map(([value, label]) => ({ value, label }))}
                />
              </Form.Item>
            </Col>
            <Col xs={24} md={8} lg={4}>
              <Form.Item name="device_id" label="设备 ID">
                <Input allowClear placeholder="精确匹配" />
              </Form.Item>
            </Col>
            <Col xs={24} md={8} lg={4}>
              <Form.Item name="q" label="关键词">
                <Input allowClear placeholder="品牌/型号/系统" />
              </Form.Item>
            </Col>
            <Col xs={24} md={8} lg={4}>
              <Form.Item name="online" label="存活状态">
                <Select
                  allowClear
                  placeholder="全部"
                  options={[
                    { value: 'true', label: '在线' },
                    { value: 'false', label: '离线' },
                  ]}
                />
              </Form.Item>
            </Col>
            <Col xs={24} md={12} lg={8}>
              <Form.Item name="created_range" label="注册时间">
                <DatePicker.RangePicker showTime style={{ width: '100%' }} />
              </Form.Item>
            </Col>
            <Col xs={24} md={12} lg={8}>
              <Form.Item name="last_seen_range" label="最后上报">
                <DatePicker.RangePicker showTime style={{ width: '100%' }} />
              </Form.Item>
            </Col>
          </Row>
          <Space>
            <Button type="primary" icon={<SearchOutlined />} onClick={handleSearch}>
              查询
            </Button>
            <Button onClick={handleReset}>重置</Button>
          </Space>
        </Form>
      </Card>

      {!projectId ? (
        <Alert message="请选择项目后查看设备注册状态与指标" type="info" showIcon />
      ) : (
        <>
          <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
            <Col xs={24} sm={12} lg={6}>
              <Card loading={statsLoading}>
                <Statistic title="已注册设备" value={stats?.total_registered || 0} prefix={<DesktopOutlined />} />
              </Card>
            </Col>
            <Col xs={24} sm={12} lg={6}>
              <Card loading={statsLoading}>
                <Statistic title="在线设备" value={stats?.online_devices || 0} />
              </Card>
            </Col>
            <Col xs={24} sm={12} lg={6}>
              <Card loading={statsLoading}>
                <Title level={5} style={{ marginTop: 0 }}>
                  存活率
                </Title>
                <Progress
                  percent={stats?.survival_rate || 0}
                  status={(stats?.survival_rate || 0) >= 50 ? 'success' : 'normal'}
                />
                <Text type="secondary">阈值：{stats?.online_threshold_minutes || 5} 分钟</Text>
              </Card>
            </Col>
            <Col xs={24} sm={12} lg={6}>
              <Card loading={statsLoading}>
                <Title level={5} style={{ marginTop: 0 }}>
                  活跃用户量
                </Title>
                <Space direction="vertical" size={2}>
                  <Text>24 小时：{stats?.active_1d || 0}</Text>
                  <Text>7 天：{stats?.active_7d || 0}</Text>
                  <Text>30 天：{stats?.active_30d || 0}</Text>
                </Space>
              </Card>
            </Col>
          </Row>

          <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
            <Col xs={24} sm={12} lg={6}>
              <Card loading={statsLoading}>
                <Statistic title="7 日新增设备" value={stats?.new_devices_7d || 0} />
              </Card>
            </Col>
            <Col xs={24} sm={12} lg={6}>
              <Card loading={statsLoading}>
                <Statistic title="24 小时事件量" value={stats?.events_24h || 0} />
              </Card>
            </Col>
          </Row>

          <Card
            title="设备维度统计"
            style={{ marginBottom: 16 }}
            extra={
              <Select
                value={dimension}
                onChange={setDimension}
                style={{ width: 150 }}
                options={DEVICE_DIMENSIONS}
              />
            }
            loading={dimensionLoading}
          >
            <Table
              size="small"
              rowKey="value"
              dataSource={dimensionStats}
              pagination={false}
              columns={[
                { title: DEVICE_DIMENSIONS.find((x) => x.value === dimension)?.label || '维度', dataIndex: 'value' },
                { title: '设备数', dataIndex: 'devices' },
                { title: '在线', dataIndex: 'online' },
                { title: '7 日活跃', dataIndex: 'active_7d' },
                { title: '24 小时事件', dataIndex: 'events_24h' },
                { title: '占比', dataIndex: 'percentage', render: (value) => `${value}%` },
              ]}
            />
          </Card>

          <Table
            rowKey="id"
            columns={columns}
            dataSource={devices}
            loading={loading}
            pagination={{
              current: pagination.page,
              pageSize: pagination.pageSize,
              total: pagination.total,
              showSizeChanger: true,
              onChange: fetchDevices,
            }}
          />
        </>
      )}

      <Modal
        title="删除设备"
        open={Boolean(deleteTarget)}
        onCancel={closeDeleteModal}
        footer={
          hardDeleteConfirming
            ? [
                <Button key="back" onClick={() => setHardDeleteConfirming(false)}>
                  返回
                </Button>,
                <Button key="hard" danger type="primary" onClick={() => performDelete(true)}>
                  确认硬删除
                </Button>,
              ]
            : [
                <Button key="cancel" onClick={closeDeleteModal}>
                  取消
                </Button>,
                <Button key="soft" onClick={() => performDelete(false)}>
                  软删除
                </Button>,
                <Button key="hard-prepare" danger onClick={() => setHardDeleteConfirming(true)}>
                  硬删除
                </Button>,
              ]
        }
      >
        {hardDeleteConfirming ? (
          <Alert
            type="error"
            showIcon
            message="此操作不可恢复"
            description="将删除设备记录以及该设备的全部埋点事件，用于响应用户数据删除请求。"
          />
        ) : (
          <Descriptions column={1}>
            <Descriptions.Item label="设备 ID">{deleteTarget?.device_id}</Descriptions.Item>
            <Descriptions.Item label="环境">{deleteTarget?.environment}</Descriptions.Item>
          </Descriptions>
        )}
      </Modal>

      <Modal
        title={selectedDevice ? `埋点事件 - ${selectedDevice.device_id}` : '埋点事件'}
        open={Boolean(selectedDevice)}
        onCancel={() => setSelectedDevice(null)}
        footer={[
          <Button key="load" onClick={() => fetchEvents(selectedDevice, true)} disabled={!hasMoreEvents || eventsLoading}>
            加载更多
          </Button>,
          <Button key="close" type="primary" onClick={() => setSelectedDevice(null)}>
            关闭
          </Button>,
        ]}
        width={900}
      >
        {selectedDevice && (
          <Descriptions size="small" column={2} style={{ marginBottom: 16 }}>
            <Descriptions.Item label="项目">{selectedProject?.name || selectedDevice.project_id}</Descriptions.Item>
            <Descriptions.Item label="环境">{selectedDevice.environment}</Descriptions.Item>
            <Descriptions.Item label="首次注册">{formatTime(selectedDevice.first_seen_at)}</Descriptions.Item>
            <Descriptions.Item label="最后上报">{formatTime(selectedDevice.last_seen_at)}</Descriptions.Item>
          </Descriptions>
        )}
        <Table
          rowKey="id"
          size="small"
          columns={eventColumns}
          dataSource={events}
          loading={eventsLoading}
          pagination={false}
          locale={{ emptyText: <Empty description="最近 24 小时暂无事件" /> }}
        />
      </Modal>
    </div>
  );
}

export default DeviceList;
