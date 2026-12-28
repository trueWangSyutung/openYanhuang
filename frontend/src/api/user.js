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
  removeRole: (id, roleId, projectId) =>
    api.delete(`/users/${id}/roles/${roleId}`, { params: projectId ? { project_id: projectId } : {} }),
};

export default api;
