import api from './client';

export const aiApi = {
  status: () => api.get('/ai/status'),
  listModels: () => api.get('/ai-models'),
  createModel: (data) => api.post('/ai-models', data),
  updateModel: (id, data) => api.put(`/ai-models/${id}`, data),
  deleteModel: (id) => api.delete(`/ai-models/${id}`),
  testModel: (id) => api.post(`/ai-models/${id}/test`),
  usage: (params) => api.get('/ai/usage', { params }),
  listQuotas: () => api.get('/ai/quotas'),
  setQuota: (data) => api.put('/ai/quotas', data),
  generateNL2SQL: (data) => api.post('/ai/nl2sql/generate', data),
  executeNL2SQL: (data) => api.post('/ai/nl2sql/execute', data),
  experimentInsight: (id) => api.post(`/ai/experiments/${id}/insight`),
  approvalSummary: (id) => api.post(`/ai/approvals/${id}/summary`),
  configProposal: (data) => api.post('/ai/config/proposal', data),
  goldenEval: () => api.post('/ai/golden-eval'),
  listAlerts: (params) => api.get('/ai/inspection/alerts', { params }),
  runInspection: () => api.post('/ai/inspection/run'),
};

export default api;
