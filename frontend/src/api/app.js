import api from './client';

export const appApi = {
  listByProject: (projectId, params) => api.get(`/projects/${projectId}/apps`, { params }),
  create: (data) => api.post('/apps', data),
  getById: (id) => api.get(`/apps/${id}`),
  update: (id, data) => api.put(`/apps/${id}`, data),
  delete: (id) => api.delete(`/apps/${id}`),
  regenerateAppKey: (id) => api.post(`/apps/${id}/regenerate-key`),
  updateStatus: (id, status) => api.post(`/apps/${id}/status`, { status }),
};

export default api;
