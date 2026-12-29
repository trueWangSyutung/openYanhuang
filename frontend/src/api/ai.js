import api from './client';
import { useAuthStore } from '../stores/auth';

const API_BASE = process.env.REACT_APP_API_BASE || '/api/v1';

export async function agentChatStream({ projectId, messages, onToken, onDone, signal }) {
  const token = useAuthStore.getState().token;
  const response = await fetch(`${API_BASE}/ai/agent/chat/stream`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      Accept: 'text/event-stream',
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
    },
    body: JSON.stringify({
      project_id: projectId || undefined,
      messages,
    }),
    signal,
  });
  if (!response.ok) {
    let detail = `HTTP ${response.status}`;
    try {
      const body = await response.json();
      detail = body.error || detail;
    } catch (e) {
      // keep HTTP status
    }
    throw new Error(detail);
  }
  if (!response.body) throw new Error('浏览器不支持流式响应');

  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffer = '';
  const handleBlock = (block) => {
    const lines = block.split('\n').filter(Boolean);
    let event = 'message';
    let data = '';
    for (const line of lines) {
      if (line.startsWith('event:')) event = line.slice(6).trim();
      if (line.startsWith('data:')) data += line.slice(5).trim();
    }
    if (!data) return;
    let payload;
    try {
      payload = JSON.parse(data);
    } catch (e) {
      return;
    }
    if (event === 'token' && payload.delta) onToken?.(payload.delta);
    if (event === 'done') onDone?.(payload);
    if (event === 'error') throw new Error(payload.error || 'AI 对话失败');
  };

  while (true) {
    // eslint-disable-next-line no-await-in-loop
    const { done, value } = await reader.read();
    if (done) break;
    buffer += decoder.decode(value, { stream: true });
    let index = buffer.indexOf('\n\n');
    while (index >= 0) {
      const block = buffer.slice(0, index);
      buffer = buffer.slice(index + 2);
      handleBlock(block);
      index = buffer.indexOf('\n\n');
    }
  }
  if (buffer.trim()) handleBlock(buffer);
}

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
