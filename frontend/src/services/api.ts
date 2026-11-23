import { Session, ModelTarget, ExecutionMode, ProviderStatus, Evaluation } from '../types';

const API_BASE = '/api';

export const api = {
  async health(): Promise<{ status: string; app: string; version: string }> {
    const res = await fetch(`${API_BASE}/health`);
    if (!res.ok) throw new Error('Backend health check failed');
    return res.json();
  },

  async listProviders(): Promise<ProviderStatus[]> {
    const res = await fetch(`${API_BASE}/providers`);
    if (!res.ok) throw new Error('Failed to load providers');
    return res.json();
  },

  async saveProviderKey(
    provider_id: string,
    api_key: string,
    options?: {
      base_url?: string;
      temperature?: number;
      max_tokens?: number;
      organization_id?: string;
    }
  ): Promise<void> {
    const res = await fetch(`${API_BASE}/providers/key`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({
        provider_id,
        api_key,
        base_url: options?.base_url,
        temperature: options?.temperature,
        max_tokens: options?.max_tokens,
        organization_id: options?.organization_id,
      }),
    });
    if (!res.ok) throw new Error('Failed to save provider key');
  },

  async removeProviderKey(provider_id: string): Promise<void> {
    const res = await fetch(`${API_BASE}/providers/${provider_id}`, { method: 'DELETE' });
    if (!res.ok) throw new Error('Failed to remove provider key');
  },

  async testProvider(provider_id: string, api_key?: string, base_url?: string): Promise<{ connected: boolean; models: string[] }> {
    const res = await fetch(`${API_BASE}/providers/test`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ provider_id, api_key, base_url }),
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({ detail: 'Test connection failed' }));
      throw new Error(err.detail || 'Test connection failed');
    }
    return res.json();
  },

  async createSession(params: {
    prompt: string;
    mode: ExecutionMode;
    models: ModelTarget[];
    title?: string;
  }): Promise<Session> {
    const res = await fetch(`${API_BASE}/sessions`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(params),
    });
    if (!res.ok) {
      const err = await res.json().catch(() => ({ detail: 'Failed to create session' }));
      throw new Error(err.detail || 'Failed to create session');
    }
    return res.json();
  },

  async getSession(sessionId: string): Promise<Session> {
    const res = await fetch(`${API_BASE}/sessions/${sessionId}`);
    if (!res.ok) throw new Error('Session not found');
    return res.json();
  },

  async cancelSession(sessionId: string, executionId?: string): Promise<void> {
    const url = executionId
      ? `${API_BASE}/sessions/${sessionId}/cancel?execution_id=${executionId}`
      : `${API_BASE}/sessions/${sessionId}/cancel`;
    await fetch(url, { method: 'POST' });
  },

  async retryExecution(sessionId: string, executionId: string): Promise<void> {
    await fetch(`${API_BASE}/sessions/${sessionId}/retry?execution_id=${executionId}`, {
      method: 'POST',
    });
  },

  async listHistory(limit: number = 50): Promise<Session[]> {
    const res = await fetch(`${API_BASE}/history?limit=${limit}`);
    if (!res.ok) throw new Error('Failed to load session history');
    return res.json();
  },

  async deleteHistory(sessionId: string): Promise<void> {
    await fetch(`${API_BASE}/history/${sessionId}`, { method: 'DELETE' });
  },

  async addEvaluation(sessionId: string, data: {
    execution_id?: string;
    evaluator_type: 'human' | 'automated' | 'ai';
    metric_name: string;
    score?: number;
    feedback?: string;
  }): Promise<Evaluation> {
    const res = await fetch(`${API_BASE}/evaluation/${sessionId}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    });
    if (!res.ok) throw new Error('Failed to save evaluation');
    return res.json();
  },

  async getEvaluations(sessionId: string): Promise<Evaluation[]> {
    const res = await fetch(`${API_BASE}/evaluation/${sessionId}`);
    if (!res.ok) return [];
    return res.json();
  },
};
