import api from './client';

export const environmentApi = {
  listByProject: (projectId, params) => api.get(`/projects/${projectId}/environments`, { params }),
  create: (projectId, data) => api.post(`/projects/${projectId}/environments`, data),
  getById: (id) => api.get(`/environments/${id}`),
  update: (id, data) => api.put(`/environments/${id}`, data),
  delete: (id) => api.delete(`/environments/${id}`),
  sync: (projectId, data) => api.post(`/projects/${projectId}/environments/sync`, data),
  syncPreview: (projectId, data) => api.post(`/projects/${projectId}/environments/sync/preview`, data),
  syncRecords: (projectId, params) => api.get(`/projects/${projectId}/environments/sync-records`, { params }),
  rollbackSync: (syncId) => api.post(`/environments/sync-records/${syncId}/rollback`),
};

export default api;
