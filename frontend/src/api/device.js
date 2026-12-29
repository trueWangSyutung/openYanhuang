import api from './client';

export const deviceApi = {
  list: (params) => api.get('/devices', { params }),
  stats: (params) => api.get('/devices/stats', { params }),
  dimensionStats: (params) => api.get('/devices/dimensions', { params }),
  getById: (id) => api.get(`/devices/${id}`),
  updateStatus: (id, status) => api.post(`/devices/${id}/status`, { status }),
  resetIdentifier: (id, deviceId) => api.post(`/devices/${id}/identifier/reset`, { device_id: deviceId }),
  anonymize: (id) => api.post(`/devices/${id}/anonymize`),
  delete: (id, hard) => api.delete(`/devices/${id}`, { params: hard ? { hard: 'true' } : {} }),
  listEvents: (params) => api.get('/device-events', { params }),
  getEvent: (id, eventTime) => api.get(`/device-events/${id}`, { params: { event_time: eventTime } }),
};

export default api;
