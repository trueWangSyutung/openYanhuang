import api from './client';

export const approvalApi = {
  listByProject: (projectId, params) => api.get(`/projects/${projectId}/approvals`, { params }),
  create: (data) => api.post('/approvals', data),
  listMy: (params) => api.get('/approvals/my', { params }),
  listPending: (params) => api.get('/approvals/pending', { params }),
  getById: (id) => api.get(`/approvals/${id}`),
  fieldDiff: (id) => api.get(`/approvals/${id}/field-diff`),
  approve: (id, data) => api.post(`/approvals/${id}/approve`, data),
  reject: (id, data) => api.post(`/approvals/${id}/reject`, data),
  comment: (id, data) => api.post(`/approvals/${id}/comment`, data),
  cancel: (id) => api.post(`/approvals/${id}/cancel`),
};

export const approvalRuleApi = {
  listByProject: (projectId, params) => api.get(`/projects/${projectId}/approval-rules`, { params }),
  create: (projectId, data) => api.post(`/projects/${projectId}/approval-rules`, data),
  getById: (id) => api.get(`/approval-rules/${id}`),
  update: (id, data) => api.put(`/approval-rules/${id}`, data),
  delete: (id) => api.delete(`/approval-rules/${id}`),
};

export const approvalTemplateApi = {
  list: (params) => api.get('/approval-templates', { params }),
  getById: (id) => api.get(`/approval-templates/${id}`),
  create: (data) => api.post('/approval-templates', data),
  update: (id, data) => api.put(`/approval-templates/${id}`, data),
  delete: (id) => api.delete(`/approval-templates/${id}`),
  install: (projectId, templateId) => api.post(`/projects/${projectId}/approval-templates/${templateId}/install`),
};

export const notificationApi = {
  listByProject: (projectId, params) => api.get(`/projects/${projectId}/notification-channels`, { params }),
  create: (projectId, data) => api.post(`/projects/${projectId}/notification-channels`, data),
  getById: (id) => api.get(`/notification-channels/${id}`),
  update: (id, data) => api.put(`/notification-channels/${id}`, data),
  delete: (id) => api.delete(`/notification-channels/${id}`),
  test: (id) => api.post(`/notification-channels/${id}/test`),
};

export default api;
