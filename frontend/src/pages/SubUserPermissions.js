import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  Alert,
  Button,
  Card,
  Checkbox,
  Col,
  Descriptions,
  Divider,
  Empty,
  Form,
  Input,
  Modal,
  Row,
  Select,
  Space,
  Table,
  Tabs,
  Tag,
  Typography,
  message,
} from 'antd';
import {
  DeleteOutlined,
  EditOutlined,
  KeyOutlined,
  PlusOutlined,
  ReloadOutlined,
  SafetyCertificateOutlined,
} from '@ant-design/icons';
import { permissionApi, projectApi, roleApi, userApi } from '../api/api';
import { USER_STATUS_LABELS, getErrorMessage } from '../utils/labels';

const { Title, Text } = Typography;
const PASSWORD_PATTERN = /^(?=.*[A-Za-z])(?=.*\d).{8,}$/;
const SYSTEM_ROLE_CODES = ['super_admin', 'admin', 'config_manager', 'developer', 'auditor', 'viewer'];

function permissionLabel(permission) {
  return permission.name || `${permission.resource}:${permission.action}`;
}

function groupPermissions(permissions) {
  const grouped = new Map();
  permissions.forEach((permission) => {
    const items = grouped.get(permission.resource) || [];
    items.push(permission);
    grouped.set(permission.resource, items);
  });
  return Array.from(grouped.entries()).sort((a, b) => a[0].localeCompare(b[0]));
}

function SubUserPermissions() {
  const [userForm] = Form.useForm();
  const [roleForm] = Form.useForm();
  const [passwordForm] = Form.useForm();
  const [assignmentForm] = Form.useForm();

  const [projects, setProjects] = useState([]);
  const [users, setUsers] = useState([]);
  const [roles, setRoles] = useState([]);
  const [permissions, setPermissions] = useState([]);
  const [selectedProjectId, setSelectedProjectId] = useState(null);
  const [scope, setScope] = useState('project');
  const [loading, setLoading] = useState(false);
  const [saving, setSaving] = useState(false);

  const [userModal, setUserModal] = useState(false);
  const [editingUser, setEditingUser] = useState(null);
  const [passwordModal, setPasswordModal] = useState(false);
  const [assignmentModal, setAssignmentModal] = useState(false);
  const [assigningUser, setAssigningUser] = useState(null);

  const [roleModal, setRoleModal] = useState(false);
  const [editingRole, setEditingRole] = useState(null);
  const [selectedPermissions, setSelectedPermissions] = useState([]);

  const roleById = useMemo(() => new Map(roles.map((role) => [role.id, role])), [roles]);
  const permissionGroups = useMemo(() => groupPermissions(permissions), [permissions]);

  const bootstrap = useCallback(async () => {
    setLoading(true);
    try {
      const [projectRes, userRes, roleRes, permissionRes] = await Promise.all([
        projectApi.list({ page: 1, page_size: 100 }),
        userApi.list({ page: 1, page_size: 100 }),
        roleApi.list({ page: 1, page_size: 100 }),
        permissionApi.list({ page: 1, page_size: 1000 }),
      ]);
      const projectItems = projectRes.data.items || [];
      setProjects(projectItems);
      setUsers(userRes.data.items || []);
      setRoles(roleRes.data.items || []);
      setPermissions(permissionRes.data.items || []);
      setSelectedProjectId((current) => current || projectItems[0]?.id || null);
    } catch (error) {
      message.error(getErrorMessage(error, '加载权限配置失败'));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    bootstrap();
  }, [bootstrap]);

  const refresh = () => bootstrap();

  const saveUser = async (values) => {
    setSaving(true);
    try {
      if (editingUser) {
        await userApi.update(editingUser.id, { full_name: values.full_name, email: values.email });
        message.success('用户已更新');
      } else {
        const created = await userApi.create(values);
        if (selectedProjectId) {
          const viewer = roles.find((role) => role.code === 'viewer');
          if (viewer) {
            await userApi.assignRoles(created.data.id, {
              assignments: [{ role_id: viewer.id, project_id: selectedProjectId }],
            });
          }
        }
        message.success('子用户已创建');
      }
      setUserModal(false);
      await bootstrap();
    } catch (error) {
      message.error(getErrorMessage(error, '保存用户失败'));
    } finally {
      setSaving(false);
    }
  };

  const resetPassword = async (values) => {
    setSaving(true);
    try {
      await userApi.resetPassword(assigningUser.id, values);
      message.success('密码已重置，用户下次登录需修改');
      setPasswordModal(false);
      await bootstrap();
    } catch (error) {
      message.error(getErrorMessage(error, '重置密码失败'));
    } finally {
      setSaving(false);
    }
  };

  const deleteUser = (record) => {
    Modal.confirm({
      title: `删除用户 ${record.username}`,
      content: '删除后该用户将无法登录，历史审计记录会保留。',
      okButtonProps: { danger: true },
      onOk: async () => {
        await userApi.delete(record.id);
        message.success('用户已删除');
        await bootstrap();
      },
    });
  };

  const openAssignment = (record) => {
    setAssigningUser(record);
    const assignments = (record.roles || []).map((role) => ({
      role_id: role.id,
      project_id: role.project_id || '',
      scope: role.project_id ? 'project' : 'global',
    }));
    assignmentForm.setFieldsValue({
      scope: selectedProjectId ? 'project' : 'global',
      assignments,
    });
    setAssignmentModal(true);
  };

  const saveAssignment = async (values) => {
    if (!selectedProjectId && values.scope === 'project') {
      message.error('请先选择项目');
      return;
    }
    const existing = (assigningUser.roles || []).map((role) => `${role.id}:${role.project_id || 'global'}`);
    const selected = new Set((values.assignments || []).map((item) => `${item.role_id}:${item.project_id || 'global'}`));
    const protectedGlobalSuper = (assigningUser.roles || []).some(
      (role) => role.code === 'super_admin' && !role.project_id
    );
    const keepsGlobalSuper = (values.assignments || []).some(
      (item) => roleById.get(item.role_id)?.code === 'super_admin' && !item.project_id
    );
    const unauthorizedSelfDemotion = protectedGlobalSuper && !keepsGlobalSuper &&
      (values.assignments || []).some((item) => item.role_id !== 'global' && item.scope === 'global');

    if (unauthorizedSelfDemotion) {
      message.warning('请谨慎调整全局超级管理员角色，服务器将拒绝移除最后一个超级管理员');
    }
    const missingExisting = existing.some((item) => !selected.has(item) && item.includes(':global'));
    if (missingExisting) {
      const confirmed = window.confirm('部分全局角色未包含在本次选择中，确认保存将解除这些角色。');
      if (!confirmed) return;
    }

    setSaving(true);
    try {
      const assignments = (values.assignments || []).map((item) => ({
        role_id: item.role_id,
        project_id: values.scope === 'project' ? selectedProjectId : item.project_id || undefined,
      }));
      await userApi.assignRoles(assigningUser.id, { assignments });
      message.success('权限分配已更新');
      setAssignmentModal(false);
      await bootstrap();
    } catch (error) {
      message.error(getErrorMessage(error, '权限分配失败'));
    } finally {
      setSaving(false);
    }
  };

  const openCreateRole = () => {
    setEditingRole(null);
    roleForm.resetFields();
    roleForm.setFieldsValue({ code: '', name: '', description: '' });
    setSelectedPermissions([]);
    setRoleModal(true);
  };

  const openEditRole = (record) => {
    setEditingRole(record);
    roleForm.setFieldsValue({ code: record.code, name: record.name, description: record.description });
    setSelectedPermissions((record.permissions || []).map((item) => `${item.resource}:${item.action}`));
    setRoleModal(true);
  };

  const saveRole = async (values) => {
    setSaving(true);
    try {
      if (editingRole) {
        await roleApi.update(editingRole.id, { ...values, permissions: selectedPermissions });
        message.success('自定义角色已更新');
      } else {
        await roleApi.create({ ...values, permissions: selectedPermissions });
        message.success('自定义角色已创建');
      }
      setRoleModal(false);
      await bootstrap();
    } catch (error) {
      message.error(getErrorMessage(error, '保存角色失败'));
    } finally {
      setSaving(false);
    }
  };

  const deleteRole = (record) => {
    Modal.confirm({
      title: `删除角色 ${record.name}`,
      content: '已分配该角色的用户将失去对应权限。',
      okButtonProps: { danger: true },
      onOk: async () => {
        await roleApi.delete(record.id);
        message.success('角色已删除');
        await bootstrap();
      },
    });
  };

  const userColumns = [
    { title: '用户名', dataIndex: 'username', key: 'username' },
    { title: '姓名', dataIndex: 'full_name', key: 'full_name' },
    { title: '邮箱', dataIndex: 'email', key: 'email' },
    {
      title: '项目内角色',
      key: 'project_roles',
      render: (_, record) => {
        const scoped = (record.roles || []).filter(
          (role) => !role.project_id || role.project_id === selectedProjectId
        );
        if (!scoped.length) return <Tag>未分配</Tag>;
        return scoped.map((role) => (
          <Tag key={`${role.id}-${role.project_id || 'global'}`} color={role.project_id ? 'blue' : 'gold'}>
            {role.name}{role.project_id ? '' : '（全局）'}
          </Tag>
        ));
      },
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (value) => <Tag color={value === 'active' ? 'green' : 'red'}>{USER_STATUS_LABELS[value] || value}</Tag>,
    },
    {
      title: '操作',
      key: 'actions',
      render: (_, record) => (
        <Space wrap>
          <Button type="link" icon={<SafetyCertificateOutlined />} onClick={() => openAssignment(record)}>权限</Button>
          <Button type="link" icon={<KeyOutlined />} onClick={() => {
            setAssigningUser(record);
            passwordForm.resetFields();
            setPasswordModal(true);
          }}>重置密码</Button>
          <Button type="link" icon={<EditOutlined />} onClick={() => {
            setEditingUser(record);
            userForm.setFieldsValue(record);
            setUserModal(true);
          }}>编辑</Button>
          <Button danger type="link" icon={<DeleteOutlined />} onClick={() => deleteUser(record)}>删除</Button>
        </Space>
      ),
    },
  ];

  const roleColumns = [
    { title: '名称', dataIndex: 'name', key: 'name' },
    { title: '编码', dataIndex: 'code', key: 'code', render: (value) => <Text code>{value}</Text> },
    { title: '描述', dataIndex: 'description', key: 'description' },
    {
      title: '权限',
      key: 'permissions',
      render: (_, record) => (record.permissions || []).map((permission) => (
        <Tag key={`${permission.resource}:${permission.action}`}>{permissionLabel(permission)}</Tag>
      )),
    },
    {
      title: '类型',
      key: 'system',
      render: (_, record) => SYSTEM_ROLE_CODES.includes(record.code)
        ? <Tag color="blue">系统角色</Tag>
        : <Tag color="purple">自定义角色</Tag>,
    },
    {
      title: '操作',
      key: 'actions',
      render: (_, record) => SYSTEM_ROLE_CODES.includes(record.code) ? (
        <Text type="secondary">不可编辑</Text>
      ) : (
        <Space>
          <Button type="link" icon={<EditOutlined />} onClick={() => openEditRole(record)}>编辑</Button>
          <Button danger type="link" icon={<DeleteOutlined />} onClick={() => deleteRole(record)}>删除</Button>
        </Space>
      ),
    },
  ];

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 16 }}>
        <div>
          <Title level={4} style={{ margin: 0 }}>子用户权限</Title>
          <Text type="secondary">管理项目成员、预置角色、全局角色与自定义细粒度权限</Text>
        </div>
        <Button icon={<ReloadOutlined />} onClick={refresh}>刷新</Button>
      </div>

      <Card style={{ marginBottom: 16 }}>
        <Row gutter={16} align="middle">
          <Col xs={24} md={10}>
            <Text>当前项目</Text>
            <Select
              showSearch
              optionFilterProp="label"
              value={selectedProjectId}
              onChange={setSelectedProjectId}
              placeholder="请选择项目"
              style={{ width: '100%', marginTop: 6 }}
              options={projects.map((item) => ({ value: item.id, label: item.name }))}
            />
          </Col>
          <Col xs={24} md={10}>
            <Text>授权范围</Text>
            <Select
              value={scope}
              onChange={setScope}
              style={{ width: '100%', marginTop: 6 }}
              options={[
                { value: 'project', label: '仅项目角色' },
                { value: 'global', label: '全局角色（高级）' },
              ]}
            />
          </Col>
          <Col xs={24} md={4} style={{ paddingTop: 24 }}>
            <Button type="primary" icon={<PlusOutlined />} onClick={() => {
              setEditingUser(null);
              userForm.resetFields();
              setUserModal(true);
            }}>创建子用户</Button>
          </Col>
        </Row>
        {!selectedProjectId && <Alert style={{ marginTop: 12 }} type="warning" showIcon message="请选择项目后再创建或分配项目角色" />}
      </Card>

      <Tabs items={[
        {
          key: 'users',
          label: '子用户',
          children: (
            <Table rowKey="id" loading={loading} columns={userColumns} dataSource={users} scroll={{ x: 1050 }} />
          ),
        },
        {
          key: 'roles',
          label: '角色权限',
          children: (
            <Card>
              <Button type="primary" icon={<PlusOutlined />} style={{ marginBottom: 16 }} onClick={openCreateRole}>
                创建自定义角色
              </Button>
              <Table rowKey="id" loading={loading} columns={roleColumns} dataSource={roles} scroll={{ x: 1000 }} />
            </Card>
          ),
        },
      ]} />

      <Modal
        title={editingUser ? '编辑用户' : '创建子用户'}
        open={userModal}
        onCancel={() => setUserModal(false)}
        confirmLoading={saving}
        onOk={() => userForm.submit()}
      >
        <Form form={userForm} layout="vertical" onFinish={saveUser}>
          <Form.Item name="username" label="用户名" rules={[{ required: true }]}>
            <Input disabled={Boolean(editingUser)} />
          </Form.Item>
          <Form.Item name="email" label="邮箱" rules={[{ required: true, type: 'email' }]}>
            <Input />
          </Form.Item>
          <Form.Item name="full_name" label="姓名">
            <Input />
          </Form.Item>
          {!editingUser && (
            <Form.Item
              name="password"
              label="初始密码"
              rules={[
                { required: true },
                { pattern: PASSWORD_PATTERN, message: '至少8位且包含字母和数字' },
              ]}
            >
              <Input.Password />
            </Form.Item>
          )}
        </Form>
      </Modal>

      <Modal
        title={`重置密码 - ${assigningUser?.username || ''}`}
        open={passwordModal}
        onCancel={() => setPasswordModal(false)}
        confirmLoading={saving}
        onOk={() => passwordForm.submit()}
      >
        <Form form={passwordForm} layout="vertical" onFinish={resetPassword}>
          <Form.Item
            name="new_password"
            label="新密码"
            rules={[{ required: true }, { pattern: PASSWORD_PATTERN, message: '至少8位且包含字母和数字' }]}
          >
            <Input.Password />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title={`权限分配 - ${assigningUser?.username || ''}`}
        open={assignmentModal}
        width={850}
        onCancel={() => setAssignmentModal(false)}
        confirmLoading={saving}
        onOk={() => assignmentForm.submit()}
      >
        {selectedProjectId && (
          <Descriptions size="small" column={2} style={{ marginBottom: 16 }}>
            <Descriptions.Item label="项目">
              {projects.find((item) => item.id === selectedProjectId)?.name || selectedProjectId}
            </Descriptions.Item>
            <Descriptions.Item label="范围">{scope === 'project' ? '当前项目' : '全局'}</Descriptions.Item>
          </Descriptions>
        )}
        <Form
          form={assignmentForm}
          layout="vertical"
          onFinish={saveAssignment}
          initialValues={{ assignments: [{ role_id: roles.find((role) => role.code === 'viewer')?.id, scope: 'project' }] }}
        >
          <Form.List name="assignments">
            {(fields, { add, remove }) => (
              <Space direction="vertical" style={{ width: '100%' }}>
                {fields.map((field) => (
                  <Space key={field.key} align="baseline">
                    <Form.Item {...field} name={[field.name, 'role_id']} rules={[{ required: true, message: '请选择角色' }]}>
                      <Select
                        style={{ width: 280 }}
                        placeholder="角色"
                        options={roles.map((role) => ({ value: role.id, label: `${role.name} (${role.code})` }))}
                      />
                    </Form.Item>
                    <Form.Item noStyle shouldUpdate>
                      {() => (
                        <Text type="secondary">
                          {scope === 'project' ? '将绑定当前项目' : '可留空 project_id 分配全局角色'}
                        </Text>
                      )}
                    </Form.Item>
                    <Button danger icon={<DeleteOutlined />} onClick={() => remove(field.name)} />
                  </Space>
                ))}
                <Button type="dashed" icon={<PlusOutlined />} onClick={() => add({ scope })}>添加角色</Button>
              </Space>
            )}
          </Form.List>
        </Form>
      </Modal>

      <Modal
        title={editingRole ? `编辑 ${editingRole.name}` : '创建自定义角色'}
        open={roleModal}
        width={900}
        onCancel={() => setRoleModal(false)}
        confirmLoading={saving}
        onOk={() => roleForm.submit()}
      >
        <Form form={roleForm} layout="vertical" onFinish={saveRole}>
          <Row gutter={12}>
            <Col span={12}>
              <Form.Item name="name" label="角色名称" rules={[{ required: true }]}>
                <Input placeholder="如：实验观察员" />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item
                name="code"
                label="角色编码"
                rules={[
                  { required: true },
                  { pattern: /^[a-z][a-z0-9_]{1,31}$/, message: '小写字母开头，仅支持 a-z、0-9、下划线' },
                ]}
              >
                <Input disabled={Boolean(editingRole)} placeholder="experiment_viewer" />
              </Form.Item>
            </Col>
          </Row>
          <Form.Item name="description" label="描述">
            <Input />
          </Form.Item>
          <Divider orientation="left">细粒度权限</Divider>
          {permissionGroups.length === 0 && <Empty description="权限列表尚未初始化" />}
          {permissionGroups.map(([resource, items]) => (
            <div key={resource} style={{ marginBottom: 12 }}>
              <Text strong style={{ display: 'inline-block', width: 190 }}>{resource}</Text>
              <Checkbox.Group
                value={selectedPermissions}
                onChange={(checked) => {
                  const others = selectedPermissions.filter((value) => !items.some((item) => `${item.resource}:${item.action}` === value));
                  setSelectedPermissions([...others, ...checked]);
                }}
                options={items.map((item) => ({
                  label: item.action,
                  value: `${item.resource}:${item.action}`,
                }))}
              />
            </div>
          ))}
        </Form>
      </Modal>
    </div>
  );
}

export default SubUserPermissions;
