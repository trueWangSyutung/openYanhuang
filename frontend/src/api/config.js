import api from './client';

export const configGroupApi = {
  listByProject: (projectId, params) => api.get(`/projects/${projectId}/config-groups`, { params }),
  create: (projectId, data) => api.post(`/projects/${projectId}/config-groups`, data),
  getById: (id) => api.get(`/config-groups/${id}`),
  update: (id, data) => api.put(`/config-groups/${id}`, data),
  delete: (id) => api.delete(`/config-groups/${id}`),
};

export const configItemApi = {
  listByGroup: (groupId, params) => api.get(`/config-groups/${groupId}/config-items`, { params }),
  listByProject: (projectId, params) => api.get(`/projects/${projectId}/config-items`, { params }),
  create: (groupId, data) => api.post(`/config-groups/${groupId}/config-items`, data),
  getById: (id) => api.get(`/config-items/${id}`),
  update: (id, data) => api.put(`/config-items/${id}`, data),
  delete: (id) => api.delete(`/config-items/${id}`),
  getVersions: (id, params) => api.get(`/config-items/${id}/versions`, { params }),
  rollback: (id, data) => api.post(`/config-items/${id}/rollback`, data),
  publish: (id) => api.post(`/config-items/${id}/publish`),
  archive: (id) => api.post(`/config-items/${id}/archive`),
};

export const releaseStrategyApi = {
  listByProject: (projectId, params) => api.get(`/projects/${projectId}/release-strategies`, { params }),
  create: (projectId, data) => api.post(`/projects/${projectId}/release-strategies`, data),
  getById: (id) => api.get(`/release-strategies/${id}`),
  update: (id, data) => api.put(`/release-strategies/${id}`, data),
  delete: (id) => api.delete(`/release-strategies/${id}`),
};

export default api;
