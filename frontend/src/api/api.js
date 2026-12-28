import axios from 'axios';
import { useAuthStore } from '../stores/auth';

const api = axios.create({
  baseURL: process.env.REACT_APP_API_BASE || '/api/v1',
  timeout: 10000,
});

api.interceptors.request.use(
  (config) => {
    const { token } = useAuthStore.getState();
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error) => {
    return Promise.reject(error);
  }
);

api.interceptors.response.use(
  (response) => {
    return response.data;
  },
  (error) => {
    const code = error.response?.data?.code;
    if (error.response?.status === 401 || code === 'PASSWORD_CHANGE_REQUIRED') {
      useAuthStore.getState().logout();
      window.location.href = '/login';
    }
    return Promise.reject(error);
  }
);

// 认证相关
export const authApi = {
  login: (data) => api.post('/auth/login', data),
  register: (data) => api.post('/auth/register', data),
  getCurrentUser: () => api.get('/me'),
};

// 项目相关
export const projectApi = {
  list: (params) => api.get('/projects', { params }),
  create: (data) => api.post('/projects', data),
  getById: (id) => api.get(`/projects/${id}`),
  update: (id, data) => api.put(`/projects/${id}`, data),
  delete: (id) => api.delete(`/projects/${id}`),
};

// 配置组合相关
export const configGroupApi = {
  listByProject: (projectId, params) =>
    api.get(`/projects/${projectId}/config-groups`, { params }),
  create: (projectId, data) =>
    api.post(`/projects/${projectId}/config-groups`, data),
  getById: (id) => api.get(`/config-groups/${id}`),
  update: (id, data) => api.put(`/config-groups/${id}`, data),
  delete: (id) => api.delete(`/config-groups/${id}`),
};

// 配置项相关
export const configItemApi = {
  listByGroup: (groupId, params) =>
    api.get(`/config-groups/${groupId}/config-items`, { params }),
  listByProject: (projectId, params) =>
    api.get(`/projects/${projectId}/config-items`, { params }),
  create: (groupId, data) =>
    api.post(`/config-groups/${groupId}/config-items`, data),
  getById: (id) => api.get(`/config-items/${id}`),
  update: (id, data) => api.put(`/config-items/${id}`, data),
  delete: (id) => api.delete(`/config-items/${id}`),
  getVersions: (id, params) =>
    api.get(`/config-items/${id}/versions`, { params }),
  rollback: (id, data) => api.post(`/config-items/${id}/rollback`, data),
};

// 放量策略相关
export const releaseStrategyApi = {
  listByProject: (projectId, params) =>
    api.get(`/projects/${projectId}/release-strategies`, { params }),
  create: (projectId, data) =>
    api.post(`/projects/${projectId}/release-strategies`, data),
  getById: (id) => api.get(`/release-strategies/${id}`),
  update: (id, data) => api.put(`/release-strategies/${id}`, data),
  delete: (id) => api.delete(`/release-strategies/${id}`),
};

// 实验相关
export const experimentApi = {
  listByProject: (projectId, params) =>
    api.get(`/projects/${projectId}/experiments`, { params }),
  create: (projectId, data) =>
    api.post(`/projects/${projectId}/experiments`, data),
  getById: (id) => api.get(`/experiments/${id}`),
  update: (id, data) => api.put(`/experiments/${id}`, data),
  delete: (id) => api.delete(`/experiments/${id}`),
  start: (id) => api.post(`/experiments/${id}/start`),
  pause: (id) => api.post(`/experiments/${id}/pause`),
  resume: (id) => api.post(`/experiments/${id}/resume`),
  terminate: (id) => api.post(`/experiments/${id}/terminate`),
  conclude: (id, data) => api.post(`/experiments/${id}/conclude`, data),
};

// 审批相关
export const approvalApi = {
  listByProject: (projectId, params) =>
    api.get(`/projects/${projectId}/approvals`, { params }),
  create: (data) => api.post('/approvals', data),
  listMy: (params) => api.get('/approvals/my', { params }),
  listPending: (params) => api.get('/approvals/pending', { params }),
  getById: (id) => api.get(`/approvals/${id}`),
  approve: (id, data) => api.post(`/approvals/${id}/approve`, data),
  reject: (id, data) => api.post(`/approvals/${id}/reject`, data),
  comment: (id, data) => api.post(`/approvals/${id}/comment`, data),
  cancel: (id) => api.post(`/approvals/${id}/cancel`),
};

// 用户相关
export const userApi = {
  list: (params) => api.get('/users', { params }),
  create: (data) => api.post('/users', data),
  getById: (id) => api.get(`/users/${id}`),
  update: (id, data) => api.put(`/users/${id}`, data),
  delete: (id) => api.delete(`/users/${id}`),
  changePassword: (id, data) => api.post(`/users/${id}/change-password`, data),
  resetPassword: (id, data) => api.post(`/users/${id}/reset-password`, data),
  addRole: (id, data) => api.post(`/users/${id}/roles`, data),
  removeRole: (id, roleId, projectId) =>
    api.delete(`/users/${id}/roles/${roleId}`, {
      params: projectId ? { project_id: projectId } : {},
    }),
};

// 应用相关
export const appApi = {
  listByProject: (projectId, params) =>
    api.get(`/projects/${projectId}/apps`, { params }),
  create: (data) => api.post('/apps', data),
  getById: (id) => api.get(`/apps/${id}`),
  update: (id, data) => api.put(`/apps/${id}`, data),
  delete: (id) => api.delete(`/apps/${id}`),
  regenerateAppKey: (id) => api.post(`/apps/${id}/regenerate-key`),
  updateStatus: (id, status) => api.post(`/apps/${id}/status`, { status }),
};

// 工作台统计
export const statsApi = {
  overview: () => api.get('/stats/overview'),
};

// 审计日志
export const auditLogApi = {
  list: (params) => api.get('/audit-logs', { params }),
  getById: (id) => api.get(`/audit-logs/${id}`),
};

export default api;