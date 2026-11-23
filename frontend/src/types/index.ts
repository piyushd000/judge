export type ExecutionMode = 'model' | 'agent';

export type ExecutionStatus = 'pending' | 'running' | 'completed' | 'failed' | 'cancelled';

export interface ModelTarget {
  provider_id: string;
  model_id: string;
  display_name?: string;
  column_index: number;
  temperature?: number;
  max_tokens?: number;
  custom_endpoint?: string;
}

export interface Execution {
  id: string;
  session_id: string;
  provider_id: string;
  model_id: string;
  column_index: number;
  status: ExecutionStatus;
  start_time?: string;
  end_time?: string;
  duration_ms: number;
  input_tokens: number;
  output_tokens: number;
  estimated_cost: number;
  error_message?: string;
  final_output: string;
  workspace_path?: string;
}

export interface Session {
  id: string;
  title: string;
  prompt: string;
  mode: ExecutionMode;
  created_at: string;
  executions: Execution[];
}

export interface ProviderStatus {
  provider_id: string;
  display_name: string;
  has_key: boolean;
  base_url?: string;
  temperature?: number;
  max_tokens?: number;
  organization_id?: string;
  available_models: string[];
}

export interface Evaluation {
  id: string;
  session_id: string;
  execution_id?: string;
  evaluator_type: 'human' | 'automated' | 'ai';
  metric_name: string;
  score?: number;
  feedback?: string;
  created_at: string;
}

export interface SSEEventPayload {
  delta?: string;
  output?: string;
  error?: string;
  reason?: string;
  duration_ms?: number;
  input_tokens?: number;
  output_tokens?: number;
  estimated_cost?: number;
  model_id?: string;
  provider_id?: string;
  column_index?: number;
  [key: string]: any;
}

export interface SSEEvent {
  session_id: string;
  execution_id: string;
  column_index: number;
  event_type: string;
  timestamp: number;
  payload: SSEEventPayload;
}
