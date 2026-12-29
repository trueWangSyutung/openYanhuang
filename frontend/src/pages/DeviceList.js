import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import {
  Alert,
  Button,
  Col,
  DatePicker,
  Descriptions,
  Drawer,
  Empty,
  Form,
  Input,
  Modal,
  Progress,
  Row,
  Segmented,
  Select,
  Space,
  Spin,
  Table,
  Timeline,
  Typography,
  message,
} from 'antd';
import {
  BarChartOutlined,
  DeleteOutlined,
  DesktopOutlined,
  DownloadOutlined,
  PlayCircleOutlined,
  ReloadOutlined,
  SafetyCertificateOutlined,
  SearchOutlined,
  StopOutlined,
} from '@ant-design/icons';
import { DataTable, FilterBar, MetricCard, PageShell, SectionCard, StatusTag } from '../components';
import { deviceApi, projectApi } from '../api/api';
import { DEVICE_STATUS_LABELS, getErrorMessage } from '../utils/labels';
import { spacing } from '../theme/tokens';

const { Text } = Typography;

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

function DeviceList({ projectId: fixedProjectId, embedded = false }) {
  const [searchParams, setSearchParams] = useSearchParams();
  const initialProjectId = fixedProjectId || searchParams.get('project_id');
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
  const [dimensionView, setDimensionView] = useState('chart');

  const watchedProjectId = Form.useWatch('project_id', form);
  const projectId = fixedProjectId || watchedProjectId || initialProjectId;
  const environment = Form.useWatch('environment', form);
  const selectedProject = useMemo(
    () => projects.find((item) => item.id === (watchedProjectId || projectId)),
    [projects, projectId, watchedProjectId],
  );

  const fetchProjects = useCallback(async () => {
    try {
      const res = await projectApi.list({ page: 1, page_size: 100 });
      const items = res.data.items || [];
      setProjects(items);
      const initialProject = fixedProjectId || searchParams.get('project_id') || items[0]?.id;
      if (initialProject && !form.getFieldValue('project_id')) {
        form.setFieldValue('project_id', initialProject);
      }
    } catch (error) {
      message.error(getErrorMessage(error, '获取项目列表失败'));
    }
  }, [fixedProjectId, form, searchParams]);

  const buildFilters = useCallback((page = 1, pageSize = 20) => {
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
  }, [form]);

  const fetchStats = useCallback(async () => {
    const filters = buildFilters();
    if (!filters.project_id) {
      setStats(null);
      return;
    }
    setStatsLoading(true);
    try {
      const res = await deviceApi.stats({ project_id: filters.project_id, environment: filters.environment });
      setStats(res.data);
    } catch (error) {
      message.error(getErrorMessage(error, '获取设备指标失败'));
    } finally {
      setStatsLoading(false);
    }
  }, [buildFilters]);

  const fetchDevices = useCallback(async (page = 1, pageSize = 20) => {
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
  }, [buildFilters]);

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
      if (!fixedProjectId) setSearchParams({ project_id: projectId });
      fetchStats();
      fetchDimensions();
      fetchDevices(1, pagination.pageSize);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [projectId, environment, dimension]);

  const handleSearch = () => {
    fetchDevices(1, pagination.pageSize);
    fetchStats();
    fetchDimensions();
  };

  const handleReset = () => {
    form.resetFields(['status', 'device_id', 'q', 'online', 'created_range', 'last_seen_range']);
    handleSearch();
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
      content: '将清除设备画像并把历史埋点迁移到匿名标识，操作后不可恢复。',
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

  const fetchEvents = useCallback(async (device, append = false) => {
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
  }, [events]);

  const openDevice = (device) => {
    setSelectedDevice(device);
    setEvents([]);
    setHasMoreEvents(false);
    fetchEvents(device);
  };

  const exportDevices = () => {
    const rows = [columns.filter((column) => column.dataIndex).map((column) => column.title)];
    devices.forEach((device) => {
      rows.push([
        device.device_id, device.app?.name || device.app_id, device.environment, device.manufacturer,
        device.model, device.os, device.os_version, device.rom_version, device.app_version,
        device.status, device.online ? '在线' : '离线', device.event_count || 0,
      ]);
    });
    const csv = rows.map((row) => row.map((value) => `"${String(value ?? '').replaceAll('"', '""')}"`).join(',')).join('\n');
    const url = URL.createObjectURL(new Blob([`\ufeff${csv}`], { type: 'text/csv;charset=utf-8' }));
    const anchor = document.createElement('a');
    anchor.href = url;
    anchor.download = `yanhuang_devices_${new Date().toISOString().slice(0, 10)}.csv`;
    anchor.click();
    URL.revokeObjectURL(url);
  };

  const columns = [
    {
      title: '设备',
      dataIndex: 'device_id',
      key: 'device_id',
      fixed: 'left',
      width: 230,
      render: (value, record) => (
        <Button type="link" style={{ padding: 0, height: 'auto' }} onClick={() => openDevice(record)}>
          <Text copyable={{ text: value }} ellipsis style={{ maxWidth: 210 }}>{value}</Text>
        </Button>
      ),
    },
    { title: '应用', dataIndex: ['app', 'name'], key: 'app', width: 150, render: (value, record) => value || record.app_id },
    { title: '环境', dataIndex: 'environment', key: 'environment', width: 110 },
    { title: '制造商', dataIndex: 'manufacturer', key: 'manufacturer', width: 130, render: (value) => value || '-' },
    { title: '型号', dataIndex: 'model', key: 'model', width: 150, render: (value) => value || '-' },
    { title: '系统', dataIndex: 'os', key: 'os', width: 110, render: (value) => value || '-' },
    { title: '系统版本', dataIndex: 'os_version', key: 'os_version', width: 130, render: (value) => value || '-' },
    { title: 'ROM', dataIndex: 'rom_version', key: 'rom_version', width: 150, render: (value) => value || '-' },
    {
      title: '注册状态',
      dataIndex: 'status',
      key: 'status',
      width: 110,
      render: (value) => <StatusTag value={value} label={DEVICE_STATUS_LABELS[value] || value} />,
    },
    {
      title: '存活',
      dataIndex: 'online',
      key: 'online',
      width: 100,
      render: (value, record) => record.status === 'disabled'
        ? <StatusTag value="disabled" label="已禁用" />
        : <StatusTag value={value ? 'online' : 'offline'} label={value ? '在线' : '离线'} />,
    },
    { title: '最后上报', dataIndex: 'last_seen_at', key: 'last_seen_at', width: 190, render: formatTime },
    { title: '事件数', dataIndex: 'event_count', key: 'event_count', width: 100, render: (value) => value || 0 },
    {
      title: '操作',
      key: 'actions',
      fixed: 'right',
      width: 260,
      render: (_, record) => (
        <Space size={0} wrap>
          <Button type="link" icon={<BarChartOutlined />} onClick={() => openDevice(record)}>详情</Button>
          {record.status === 'disabled' ? (
            <Button type="link" icon={<PlayCircleOutlined />} onClick={() => updateDeviceStatus(record, 'registered')}>恢复</Button>
          ) : (
            <Button type="link" icon={<StopOutlined />} onClick={() => updateDeviceStatus(record, 'disabled')}>禁用</Button>
          )}
          <Button type="link" icon={<ReloadOutlined />} onClick={() => resetDeviceIdentifier(record)}>重置标识</Button>
          <Button type="link" danger icon={<SafetyCertificateOutlined />} onClick={() => anonymizeDevice(record)}>匿名化</Button>
          <Button type="link" danger icon={<DeleteOutlined />} onClick={() => deleteDevice(record)}>删除</Button>
        </Space>
      ),
    },
  ];

  const dimensionLabel = DEVICE_DIMENSIONS.find((item) => item.value === dimension)?.label || '维度';
  const maxDimensionDevices = Math.max(1, ...dimensionStats.map((item) => item.devices || 0));

  const content = (
    <>
      <Space style={{ marginBottom: spacing.md }}>
        <Button icon={<ReloadOutlined />} onClick={refresh} disabled={!projectId}>刷新</Button>
        <Button icon={<DownloadOutlined />} onClick={exportDevices} disabled={!devices.length}>导出当前页</Button>
      </Space>
      <FilterBar actions={<Button onClick={handleReset}>重置</Button>}>
        <Form form={form} layout="inline" initialValues={{ project_id: fixedProjectId || searchParams.get('project_id') || undefined }}>
          {!fixedProjectId && (
            <Form.Item name="project_id" label="项目" rules={[{ required: true, message: '请选择项目' }]}>
              <Select
                showSearch
                optionFilterProp="label"
                placeholder="选择项目"
                style={{ width: 240 }}
                options={projects.map((item) => ({ value: item.id, label: item.name }))}
              />
            </Form.Item>
          )}
          <Form.Item name="environment" label="环境">
            <Select allowClear placeholder="全部环境" style={{ width: 140 }} options={ENVIRONMENTS} />
          </Form.Item>
          <Form.Item name="status" label="注册状态">
            <Select allowClear placeholder="全部" style={{ width: 130 }} options={Object.entries(DEVICE_STATUS_LABELS).map(([value, label]) => ({ value, label }))} />
          </Form.Item>
          <Form.Item name="device_id" label="设备 ID">
            <Input allowClear placeholder="精确匹配" style={{ width: 180 }} />
          </Form.Item>
          <Form.Item name="q" label="关键词">
            <Input allowClear prefix={<SearchOutlined />} placeholder="品牌/型号/系统" style={{ width: 190 }} />
          </Form.Item>
          <Form.Item name="online" label="存活">
            <Select allowClear placeholder="全部" style={{ width: 110 }} options={[{ value: 'true', label: '在线' }, { value: 'false', label: '离线' }]} />
          </Form.Item>
          <Form.Item name="created_range" label="注册时间"><DatePicker.RangePicker showTime style={{ width: 330 }} /></Form.Item>
          <Form.Item name="last_seen_range" label="最后上报"><DatePicker.RangePicker showTime style={{ width: 330 }} /></Form.Item>
          <Button type="primary" icon={<SearchOutlined />} onClick={handleSearch}>查询</Button>
        </Form>
      </FilterBar>

      {!projectId ? (
        <Alert message="请选择项目后查看设备注册状态与指标" type="info" showIcon />
      ) : (
        <>
          <Row gutter={[spacing.md, spacing.md]}>
            <Col xs={12} lg={6}><MetricCard title="已注册设备" value={stats?.total_registered || 0} icon={<DesktopOutlined />} loading={statsLoading} /></Col>
            <Col xs={12} lg={6}><MetricCard title="在线设备" value={stats?.online_devices || 0} tone="success" loading={statsLoading} /></Col>
            <Col xs={12} lg={6}><MetricCard title="7 日活跃" value={stats?.active_7d || 0} loading={statsLoading} /></Col>
            <Col xs={12} lg={6}><MetricCard title="24 小时事件" value={stats?.events_24h || 0} loading={statsLoading} /></Col>
          </Row>

          <Row gutter={[spacing.md, spacing.md]} style={{ marginTop: spacing.md }}>
            <Col xs={24} lg={8}>
              <SectionCard title="设备存活率" loading={statsLoading}>
                <Progress percent={Number(stats?.survival_rate || 0).toFixed(1)} status={(stats?.survival_rate || 0) >= 50 ? 'success' : 'normal'} />
                <Text type="secondary">在线阈值：{stats?.online_threshold_minutes || 5} 分钟</Text>
                <Row gutter={8} style={{ marginTop: spacing.md }}>
                  <Col span={8}><Text type="secondary">1 日</Text><div>{stats?.active_1d || 0}</div></Col>
                  <Col span={8}><Text type="secondary">7 日</Text><div>{stats?.active_7d || 0}</div></Col>
                  <Col span={8}><Text type="secondary">30 日</Text><div>{stats?.active_30d || 0}</div></Col>
                </Row>
              </SectionCard>
            </Col>
            <Col xs={24} lg={16}>
              <SectionCard
                title="设备维度分布"
                loading={dimensionLoading}
                extra={(
                  <Space>
                    <Segmented value={dimensionView} onChange={setDimensionView} options={[{ value: 'chart', label: '图表' }, { value: 'table', label: '表格' }]} />
                    <Select value={dimension} onChange={setDimension} style={{ width: 140 }} options={DEVICE_DIMENSIONS} />
                  </Space>
                )}
              >
                {dimensionView === 'chart' ? (
                  dimensionStats.length ? (
                    <Space direction="vertical" size={10} style={{ width: '100%' }}>
                      {dimensionStats.slice(0, 10).map((item) => (
                        <div key={item.value}>
                          <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                            <Text ellipsis style={{ maxWidth: 280 }}>{item.value || '未知'}</Text>
                            <Text type="secondary">{item.devices} 台 · {item.percentage}%</Text>
                          </div>
                          <Progress percent={Math.round((item.devices / maxDimensionDevices) * 100)} showInfo={false} />
                        </div>
                      ))}
                    </Space>
                  ) : <Empty description="暂无维度数据" />
                ) : (
                  <Table
                    rowKey="value"
                    size="small"
                    pagination={false}
                    dataSource={dimensionStats}
                    columns={[
                      { title: dimensionLabel, dataIndex: 'value' },
                      { title: '设备数', dataIndex: 'devices' },
                      { title: '在线', dataIndex: 'online' },
                      { title: '7 日活跃', dataIndex: 'active_7d' },
                      { title: '24 小时事件', dataIndex: 'events_24h' },
                      { title: '占比', dataIndex: 'percentage', render: (value) => `${value}%` },
                    ]}
                  />
                )}
              </SectionCard>
            </Col>
          </Row>

          <SectionCard title="设备列表" style={{ marginTop: spacing.md }}>
            <DataTable
              loading={loading}
              columns={columns}
              dataSource={devices}
              onRow={(record) => ({ onClick: () => openDevice(record) })}
              pagination={{
                current: pagination.page,
                pageSize: pagination.pageSize,
                total: pagination.total,
                onChange: fetchDevices,
              }}
            />
          </SectionCard>
        </>
      )}

      <Drawer
        title="设备 360"
        width={760}
        open={Boolean(selectedDevice)}
        onClose={() => setSelectedDevice(null)}
        destroyOnClose
      >
        {selectedDevice ? (
          <Space direction="vertical" size={spacing.md} style={{ width: '100%' }}>
            <Descriptions bordered size="small" column={2}>
              <Descriptions.Item label="设备 ID" span={2}>{selectedDevice.device_id}</Descriptions.Item>
              <Descriptions.Item label="项目">{selectedProject?.name || selectedDevice.project_id}</Descriptions.Item>
              <Descriptions.Item label="环境">{selectedDevice.environment}</Descriptions.Item>
              <Descriptions.Item label="制造商">{selectedDevice.manufacturer || '-'}</Descriptions.Item>
              <Descriptions.Item label="型号">{selectedDevice.model || '-'}</Descriptions.Item>
              <Descriptions.Item label="系统">{selectedDevice.os || '-'}</Descriptions.Item>
              <Descriptions.Item label="系统版本">{selectedDevice.os_version || '-'}</Descriptions.Item>
              <Descriptions.Item label="ROM">{selectedDevice.rom_version || '-'}</Descriptions.Item>
              <Descriptions.Item label="应用版本">{selectedDevice.app_version || '-'}</Descriptions.Item>
              <Descriptions.Item label="注册状态"><StatusTag value={selectedDevice.status} label={DEVICE_STATUS_LABELS[selectedDevice.status]} /></Descriptions.Item>
              <Descriptions.Item label="事件数">{selectedDevice.event_count || 0}</Descriptions.Item>
              <Descriptions.Item label="首次注册">{formatTime(selectedDevice.first_seen_at)}</Descriptions.Item>
              <Descriptions.Item label="最后上报">{formatTime(selectedDevice.last_seen_at)}</Descriptions.Item>
            </Descriptions>
            <SectionCard
              title="事件流"
              extra={<Button size="small" disabled={!hasMoreEvents || eventsLoading} onClick={() => fetchEvents(selectedDevice, true)}>加载更多</Button>}
            >
              {eventsLoading && !events.length ? <Spin /> : events.length ? (
                <Timeline
                  items={events.map((event) => ({
                    children: (
                      <Space direction="vertical" size={0}>
                        <Text strong>{event.event_name}</Text>
                        <Text type="secondary">{formatTime(event.event_time)} · {((event.payload_bytes || 0) / 1024).toFixed(1)} KB</Text>
                      </Space>
                    ),
                  }))}
                />
              ) : <Empty description="最近 24 小时暂无事件" />}
            </SectionCard>
          </Space>
        ) : null}
      </Drawer>

      <Modal
        title="删除设备"
        open={Boolean(deleteTarget)}
        onCancel={closeDeleteModal}
        footer={hardDeleteConfirming ? [
          <Button key="back" onClick={() => setHardDeleteConfirming(false)}>返回</Button>,
          <Button key="hard" danger type="primary" onClick={() => performDelete(true)}>确认硬删除</Button>,
        ] : [
          <Button key="cancel" onClick={closeDeleteModal}>取消</Button>,
          <Button key="soft" onClick={() => performDelete(false)}>软删除</Button>,
          <Button key="hard-prepare" danger onClick={() => setHardDeleteConfirming(true)}>硬删除</Button>,
        ]}
      >
        {hardDeleteConfirming ? (
          <Alert type="error" showIcon message="此操作不可恢复" description="将删除设备记录以及该设备的全部埋点事件，用于响应用户数据删除请求。" />
        ) : (
          <Descriptions column={1}>
            <Descriptions.Item label="设备 ID">{deleteTarget?.device_id}</Descriptions.Item>
            <Descriptions.Item label="环境">{deleteTarget?.environment}</Descriptions.Item>
          </Descriptions>
        )}
      </Modal>
    </>
  );

  if (embedded) return content;

  return (
    <PageShell title="设备与埋点" description="设备画像、存活趋势、维度分布和事件明细的统一治理视图。">
      {content}
    </PageShell>
  );
}

export default DeviceList;
