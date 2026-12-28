import api from './client';

export const deviceApi = {
  list: (params) => api.get('/devices', { params }),
  stats: (params) => api.get('/devices/stats', { params }),
  getById: (id) => api.get(`/devices/${id}`),
  updateStatus: (id, status) => api.post(`/devices/${id}/status`, { status }),
  delete: (id, hard) => api.delete(`/devices/${id}`, { params: hard ? { hard: 'true' } : {} }),
  listEvents: (params) => api.get('/device-events', { params }),
  getEvent: (id, eventTime) => api.get(`/device-events/${id}`, { params: { event_time: eventTime } }),
};

export default api;
