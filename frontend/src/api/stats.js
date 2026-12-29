import api from './client';

export const statsApi = {
  overview: () => api.get('/stats/overview'),
  dashboardSummary: () => api.get('/dashboard/summary'),
  dashboardActivity: (params) => api.get('/dashboard/activity', { params }),
};

export const auditLogApi = {
  list: (params) => api.get('/audit-logs', { params }),
  getById: (id) => api.get(`/audit-logs/${id}`),
};

export default api;
