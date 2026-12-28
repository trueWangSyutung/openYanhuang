import api from './client';

export const ipGroupApi = {
  listByProject: (projectId, params) => api.get(`/projects/${projectId}/ip-groups`, { params }),
  create: (projectId, data) => api.post(`/projects/${projectId}/ip-groups`, data),
  getById: (id) => api.get(`/ip-groups/${id}`),
  update: (id, data) => api.put(`/ip-groups/${id}`, data),
  delete: (id) => api.delete(`/ip-groups/${id}`),
};

export default api;
