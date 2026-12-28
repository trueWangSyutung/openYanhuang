import api from './client';

export const userApi = {
  list: (params) => api.get('/users', { params }),
  create: (data) => api.post('/users', data),
  getById: (id) => api.get(`/users/${id}`),
  update: (id, data) => api.put(`/users/${id}`, data),
  delete: (id) => api.delete(`/users/${id}`),
  changePassword: (id, data) => api.post(`/users/${id}/change-password`, data),
  resetPassword: (id, data) => api.post(`/users/${id}/reset-password`, data),
  addRole: (id, data) => api.post(`/users/${id}/roles`, data),
  assignRoles: (id, data) => api.put(`/users/${id}/roles`, data),
  removeRole: (id, roleId, projectId) =>
    api.delete(`/users/${id}/roles/${roleId}`, { params: projectId ? { project_id: projectId } : {} }),
};

export const roleApi = {
  list: (params) => api.get('/roles', { params }),
  create: (data) => api.post('/roles', data),
  update: (id, data) => api.put(`/roles/${id}`, data),
  delete: (id) => api.delete(`/roles/${id}`),
};

export const permissionApi = {
  list: (params) => api.get('/permissions', { params }),
};

export default api;
