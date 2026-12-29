import React, { useCallback, useEffect, useState } from 'react';
import {
  Button,
  Form,
  Input,
  Modal,
  Select,
  Space,
  Tag,
  Typography,
  message,
} from 'antd';
import { DeleteOutlined, PlusOutlined, ReloadOutlined } from '@ant-design/icons';
import { ipGroupApi, projectApi } from '../api/api';
import { DataTable, FilterBar, PageShell, SectionCard } from '../components';
import { spacing } from '../theme/tokens';
import { getErrorMessage } from '../utils/labels';

const { Text } = Typography;

function IPGroupList({ projectId: fixedProjectId, embedded = false }) {
  const [form] = Form.useForm();
  const [projects, setProjects] = useState([]);
  const [groups, setGroups] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const watchedProjectId = Form.useWatch('project_id', form);
  const projectId = fixedProjectId || watchedProjectId;

  const fetchProjects = useCallback(async () => {
    if (fixedProjectId) {
      form.setFieldValue('project_id', fixedProjectId);
      return;
    }
    try {
      const res = await projectApi.list({ page: 1, page_size: 100 });
      const items = res.data.items || [];
      setProjects(items);
      if (!form.getFieldValue('project_id') && items.length > 0) {
        form.setFieldValue('project_id', items[0].id);
      }
    } catch (error) {
      message.error(getErrorMessage(error, '获取项目失败'));
    }
  }, [fixedProjectId, form]);

  const fetchGroups = useCallback(async () => {
    const selected = form.getFieldValue('project_id');
    if (!selected) return;
    setLoading(true);
    try {
      const res = await ipGroupApi.listByProject(selected, { page: 1, page_size: 100 });
      setGroups(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取IP地址组失败'));
    } finally {
      setLoading(false);
    }
  }, [form]);

  useEffect(() => {
    fetchProjects();
  }, [fetchProjects]);

  useEffect(() => {
    if (projectId) fetchGroups();
  }, [fetchGroups, projectId]);

  const handleSubmit = async (values) => {
    const payload = { ...values, addresses: values.addresses || [] };
    try {
      if (editing) {
        await ipGroupApi.update(editing.id, payload);
        message.success('IP 地址组已更新');
      } else {
        await ipGroupApi.create(values.project_id, payload);
        message.success('IP 地址组已创建');
      }
      setModalOpen(false);
      fetchGroups();
    } catch (error) {
      message.error(getErrorMessage(error, '保存失败'));
    }
  };

  const columns = [
    { title: '编码', dataIndex: 'code', key: 'code', render: (value) => <Text code>{value}</Text> },
    { title: '名称', dataIndex: 'name', key: 'name' },
    {
      title: 'IP / CIDR',
      dataIndex: 'addresses',
      key: 'addresses',
      render: (items = []) => (
        <Space size={[4, 4]} wrap>
          {items.map((item) => <Tag key={item.id || item.cidr}>{item.cidr}</Tag>)}
        </Space>
      ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (value) => <Tag color={value === 'active' ? 'green' : 'default'}>{value}</Tag>,
    },
    {
      title: '操作',
      key: 'actions',
      render: (_, record) => (
        <Space>
          <Button type="link" onClick={() => {
            setEditing(record);
            form.setFieldsValue({
              project_id: record.project_id,
              name: record.name,
              code: record.code,
              status: record.status,
              addresses: record.addresses || [],
            });
            setModalOpen(true);
          }}>编辑</Button>
          <Button danger type="link" onClick={() => Modal.confirm({
            title: '删除 IP 地址组',
            onOk: async () => {
              await ipGroupApi.delete(record.id);
              fetchGroups();
            },
          })}>删除</Button>
        </Space>
      ),
    },
  ];

  const content = (
    <>
      <Space style={{ marginBottom: spacing.md }}>
        <Button icon={<ReloadOutlined />} onClick={fetchGroups}>刷新</Button>
        <Button type="primary" icon={<PlusOutlined />} onClick={() => {
          setEditing(null);
          form.setFieldsValue({ project_id: projectId, status: 'active', addresses: [{ cidr: '' }] });
          setModalOpen(true);
        }}>创建地址组</Button>
      </Space>
      {!fixedProjectId && (
        <FilterBar>
          <Form form={form} layout="inline">
            <Form.Item name="project_id" label="项目" rules={[{ required: true }]}>
              <Select showSearch optionFilterProp="label" style={{ width: 280 }}
                options={projects.map((item) => ({ value: item.id, label: item.name }))} />
            </Form.Item>
          </Form>
        </FilterBar>
      )}
      <Form form={form} hidden><Form.Item name="project_id"><Input /></Form.Item></Form>
      <SectionCard>
        <DataTable loading={loading} dataSource={groups} columns={columns} pagination={false} />
      </SectionCard>

      <Modal title={editing ? '编辑 IP 地址组' : '创建 IP 地址组'} open={modalOpen} onCancel={() => setModalOpen(false)} onOk={() => form.submit()} width={720}>
        <Form form={form} layout="vertical" onFinish={handleSubmit}>
          <Form.Item name="project_id" hidden><Input /></Form.Item>
          <Form.Item name="code" label="编码" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item name="name" label="名称" rules={[{ required: true }]}><Input /></Form.Item>
          <Form.Item label="IP / CIDR 地址">
            <Form.List name="addresses">
              {(fields, { add, remove }) => (
                <Space direction="vertical" style={{ width: '100%' }}>
                  {fields.map((field) => (
                    <Space key={field.key} align="baseline">
                      <Form.Item {...field} name={[field.name, 'cidr']} rules={[{ required: true, message: '请输入 IP 或 CIDR' }]}>
                        <Input placeholder="203.0.113.0/24" style={{ width: 300 }} />
                      </Form.Item>
                      <Form.Item {...field} name={[field.name, 'comment']}>
                        <Input placeholder="备注" style={{ width: 180 }} />
                      </Form.Item>
                      <Button danger icon={<DeleteOutlined />} onClick={() => remove(field.name)} />
                    </Space>
                  ))}
                  <Button type="dashed" icon={<PlusOutlined />} onClick={() => add({ cidr: '' })}>添加地址</Button>
                </Space>
              )}
            </Form.List>
          </Form.Item>
        </Form>
      </Modal>
    </>
  );

  if (embedded) return content;

  return (
    <PageShell title="IP 地址组" description="维护精确 IP、CIDR 和地址组，用于配置策略定向。">
      {content}
    </PageShell>
  );
}

export default IPGroupList;
