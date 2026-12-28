import api from './client';

export const statsApi = {
  overview: () => api.get('/stats/overview'),
};

export const auditLogApi = {
  list: (params) => api.get('/audit-logs', { params }),
  getById: (id) => api.get(`/audit-logs/${id}`),
};

export default api;
