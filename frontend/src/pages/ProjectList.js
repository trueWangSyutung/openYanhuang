import React, { useCallback, useEffect, useMemo, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import {
  Button,
  Form,
  Input,
  Modal,
  Space,
  message,
} from 'antd';
import {
  DeleteOutlined,
  EditOutlined,
  EyeOutlined,
  PlusOutlined,
  ReloadOutlined,
  SearchOutlined,
} from '@ant-design/icons';
import { DataTable, FilterBar, PageShell, SectionCard, StatusTag } from '../components';
import { projectApi } from '../api/api';
import { getErrorMessage } from '../utils/labels';

function ProjectList() {
  const [projects, setProjects] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingProject, setEditingProject] = useState(null);
  const [search, setSearch] = useState('');
  const [form] = Form.useForm();
  const navigate = useNavigate();

  const fetchProjects = useCallback(async () => {
    setLoading(true);
    try {
      const res = await projectApi.list({ page: 1, page_size: 100 });
      setProjects(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取项目列表失败'));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchProjects();
  }, [fetchProjects]);

  const filteredProjects = useMemo(() => {
    const keyword = search.trim().toLowerCase();
    if (!keyword) return projects;
    return projects.filter((item) => [item.name, item.code, item.description]
      .some((value) => String(value || '').toLowerCase().includes(keyword)));
  }, [projects, search]);

  const handleCreate = () => {
    setEditingProject(null);
    form.resetFields();
    setModalVisible(true);
  };

  const handleEdit = (record) => {
    setEditingProject(record);
    form.setFieldsValue(record);
    setModalVisible(true);
  };

  const handleDelete = (id) => {
    Modal.confirm({
      title: '确认删除',
      content: '删除项目会级联停用其配置、实验和应用资源。',
      okButtonProps: { danger: true },
      onOk: async () => {
        try {
          await projectApi.delete(id);
          message.success('项目已删除');
          fetchProjects();
        } catch (error) {
          message.error(getErrorMessage(error, '删除失败'));
        }
      },
    });
  };

  const handleSubmit = async (values) => {
    try {
      if (editingProject) {
        await projectApi.update(editingProject.id, values);
        message.success('项目已更新');
      } else {
        await projectApi.create(values);
        message.success('项目已创建');
      }
      setModalVisible(false);
      fetchProjects();
    } catch (error) {
      message.error(getErrorMessage(error, '操作失败'));
    }
  };

  const columns = [
    {
      title: '项目',
      dataIndex: 'name',
      key: 'name',
      fixed: 'left',
      width: 260,
      render: (value, record) => (
        <Space direction="vertical" size={0}>
          <Button type="link" style={{ padding: 0, height: 'auto', fontWeight: 600 }} onClick={() => navigate(`/projects/${record.id}`)}>
            {value}
          </Button>
          <span style={{ color: '#667085' }}>{record.code}</span>
        </Space>
      ),
    },
    { title: '描述', dataIndex: 'description', key: 'description', ellipsis: true },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      width: 110,
      render: (value) => <StatusTag value={value || 'active'} label={value === 'active' ? '启用' : value || '启用'} />,
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      key: 'created_at',
      width: 190,
      render: (value) => new Date(value).toLocaleString(),
    },
    {
      title: '操作',
      key: 'action',
      fixed: 'right',
      width: 220,
      render: (_, record) => (
        <Space>
          <Button type="link" icon={<EyeOutlined />} onClick={() => navigate(`/projects/${record.id}`)}>360 视图</Button>
          <Button type="link" icon={<EditOutlined />} onClick={() => handleEdit(record)}>编辑</Button>
          <Button type="link" danger icon={<DeleteOutlined />} onClick={() => handleDelete(record.id)}>删除</Button>
        </Space>
      ),
    },
  ];

  return (
    <PageShell
      title="项目管理"
      description="查看租户项目、进入对象 360 视图并管理配置、实验与设备资源。"
      actions={<Button type="primary" icon={<PlusOutlined />} onClick={handleCreate}>创建项目</Button>}
    >
      <FilterBar
        actions={<Button icon={<ReloadOutlined />} onClick={fetchProjects}>刷新</Button>}
      >
        <Input
          allowClear
          prefix={<SearchOutlined />}
          placeholder="搜索项目名称、编码或描述"
          value={search}
          onChange={(event) => setSearch(event.target.value)}
          style={{ width: 360 }}
        />
      </FilterBar>
      <SectionCard>
        <DataTable
          loading={loading}
          columns={columns}
          dataSource={filteredProjects}
        />
      </SectionCard>

      <Modal
        title={editingProject ? '编辑项目' : '创建项目'}
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        onOk={() => form.submit()}
      >
        <Form form={form} onFinish={handleSubmit} layout="vertical">
          <Form.Item name="name" label="项目名称" rules={[{ required: true, message: '请输入项目名称' }]}>
            <Input placeholder="例如：星穹商城" />
          </Form.Item>
          <Form.Item name="code" label="项目编码" rules={[{ required: true, message: '请输入项目编码' }]}>
            <Input placeholder="例如：xingqiong" disabled={!!editingProject} />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea rows={4} placeholder="请输入项目描述" />
          </Form.Item>
        </Form>
      </Modal>
    </PageShell>
  );
}

export default ProjectList;
