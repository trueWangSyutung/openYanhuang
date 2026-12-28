import api from './client';

export const authApi = {
  login: (data) => api.post('/auth/login', data),
  verifyTwoFactor: (data) => api.post('/auth/login/totp', data),
  register: (data) => api.post('/auth/register', data),
  getCurrentUser: () => api.get('/me'),
};

export const twoFactorApi = {
  setup: () => api.post('/me/2fa/setup'),
  enable: (data) => api.post('/me/2fa/enable', data),
  disable: (data) => api.delete('/me/2fa', { data }),
};

export default api;
