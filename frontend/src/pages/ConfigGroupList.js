import React, { useState, useEffect, useCallback } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  Button,
  Space,
  Modal,
  Form,
  Input,
  Select,
  message,
} from 'antd';
import { PlusOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons';
import { configGroupApi } from '../api/api';
import { DataTable, PageShell, SectionCard, StatusTag } from '../components';
import { getErrorMessage } from '../utils/labels';


function ConfigGroupList() {
  const { projectId } = useParams();
  const navigate = useNavigate();
  const [groups, setGroups] = useState([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [editingGroup, setEditingGroup] = useState(null);
  const [form] = Form.useForm();

  const fetchGroups = useCallback(async () => {
    setLoading(true);
    try {
      const res = await configGroupApi.listByProject(projectId, {
        page: 1,
        page_size: 100,
      });
      setGroups(res.data.items || []);
    } catch (error) {
      message.error(getErrorMessage(error, '获取配置组合列表失败'));
    } finally {
      setLoading(false);
    }
  }, [projectId]);

  useEffect(() => {
    fetchGroups();
  }, [fetchGroups]);

  const handleCreate = () => {
    setEditingGroup(null);
    form.resetFields();
    setModalVisible(true);
  };

  const handleEdit = (record) => {
    setEditingGroup(record);
    form.setFieldsValue(record);
    setModalVisible(true);
  };

  const handleDelete = async (id) => {
    Modal.confirm({
      title: '确认删除',
      content: '确定要删除该配置组合吗？',
      onOk: async () => {
        try {
          await configGroupApi.delete(id);
          message.success('删除成功');
          fetchGroups();
        } catch (error) {
          message.error(getErrorMessage(error, '删除失败'));
        }
      },
    });
  };

  const handleSubmit = async (values) => {
    try {
      if (editingGroup) {
        await configGroupApi.update(editingGroup.id, values);
        message.success('更新成功');
      } else {
        await configGroupApi.create(projectId, values);
        message.success('创建成功');
      }
      setModalVisible(false);
      fetchGroups();
    } catch (error) {
      message.error(getErrorMessage(error, '操作失败'));
    }
  };

  const columns = [
    {
      title: '组合名称',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '编码',
      dataIndex: 'code',
      key: 'code',
    },
    {
      title: '描述',
      dataIndex: 'description',
      key: 'description',
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (text) => <StatusTag value={text} label={text === 'active' ? '启用' : text === 'disabled' ? '禁用' : text} />,
    },
    {
      title: '操作',
      key: 'action',
      render: (_, record) => (
        <Space>
          <Button
            type="link"
            onClick={() =>
              navigate(`/config-groups/${record.id}/config-items`)
            }
          >
            配置项
          </Button>
          <Button
            type="link"
            icon={<EditOutlined />}
            onClick={() => handleEdit(record)}
          >
            编辑
          </Button>
          <Button
            type="link"
            danger
            icon={<DeleteOutlined />}
            onClick={() => handleDelete(record.id)}
          >
            删除
          </Button>
        </Space>
      ),
    },
  ];

  return (
    <PageShell
      title="配置组合管理"
      description="按业务域组织配置项，并进入具体配置发布流程。"
      actions={(
        <Space>
          <Button onClick={() => navigate(`/projects/${projectId}`)}>返回项目</Button>
          <Button type="primary" icon={<PlusOutlined />} onClick={handleCreate}>创建配置组合</Button>
        </Space>
      )}
    >
      <SectionCard>
        <DataTable columns={columns} dataSource={groups} loading={loading} />
      </SectionCard>

      <Modal
        title={editingGroup ? '编辑配置组合' : '创建配置组合'}
        open={modalVisible}
        onCancel={() => setModalVisible(false)}
        onOk={() => form.submit()}
      >
        <Form form={form} onFinish={handleSubmit} layout="vertical">
          <Form.Item
            name="name"
            label="组合名称"
            rules={[{ required: true, message: '请输入组合名称' }]}
          >
            <Input placeholder="请输入组合名称" />
          </Form.Item>
          <Form.Item
            name="code"
            label="编码"
            rules={[{ required: true, message: '请输入编码' }]}
          >
            <Input placeholder="请输入编码" disabled={!!editingGroup} />
          </Form.Item>
          <Form.Item name="description" label="描述">
            <Input.TextArea placeholder="请输入描述" />
          </Form.Item>
          <Form.Item name="tags" label="标签">
            <Select mode="tags" placeholder="请输入标签" />
          </Form.Item>
        </Form>
      </Modal>
    </PageShell>
  );
}

export default ConfigGroupList;