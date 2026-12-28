import api from './client';

export const experimentApi = {
  listByProject: (projectId, params) => api.get(`/projects/${projectId}/experiments`, { params }),
  create: (projectId, data) => api.post(`/projects/${projectId}/experiments`, data),
  getById: (id) => api.get(`/experiments/${id}`),
  update: (id, data) => api.put(`/experiments/${id}`, data),
  delete: (id) => api.delete(`/experiments/${id}`),
  start: (id) => api.post(`/experiments/${id}/start`),
  pause: (id) => api.post(`/experiments/${id}/pause`),
  resume: (id) => api.post(`/experiments/${id}/resume`),
  terminate: (id) => api.post(`/experiments/${id}/terminate`),
  conclude: (id, data) => api.post(`/experiments/${id}/conclude`, data),
};

export const experimentMetricApi = {
  dashboard: (experimentId, params) => api.get(`/experiments/${experimentId}/metrics/dashboard`, { params }),
};

export default api;
