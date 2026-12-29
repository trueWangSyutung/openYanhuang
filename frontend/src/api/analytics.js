import api from './client';

export const analyticsApi = {
  query: (data) => api.post('/analytics/sql/query', data),
  export: (data, params) => api.post('/analytics/exports', data, { params, responseType: 'blob' }),
  funnel: (data) => api.post('/analytics/funnels', data),
  retention: (data) => api.post('/analytics/retention', data),
  eventProperties: (data) => api.post('/analytics/event-properties', data),
};

export default api;
