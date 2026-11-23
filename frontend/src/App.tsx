import React, { useState, useEffect, useRef } from 'react';
import { TopNav } from './components/nav/TopNav';
import { PromptComposer } from './components/composer/PromptComposer';
import { ExecutionColumns } from './components/columns/ExecutionColumns';
import { ColumnInspector } from './components/inspector/ColumnInspector';
import { ComparisonModal } from './components/comparison/ComparisonModal';
import { ProvidersModal } from './components/settings/ProvidersModal';
import { HistoryDrawer } from './components/history/HistoryDrawer';
import { SettingsModal } from './components/settings/SettingsModal';
import { Session, ModelTarget, ExecutionMode, ProviderStatus, SSEEvent } from './types';
import { api } from './services/api';

const DEFAULT_MODELS: ModelTarget[] = [
  { provider_id: 'openai', model_id: 'gpt-4o', column_index: 0 },
  { provider_id: 'anthropic', model_id: 'claude-3-7-sonnet', column_index: 1 },
  { provider_id: 'gemini', model_id: 'gemini-2.5-pro', column_index: 2 },
];

const MOCK_FALLBACK_MODELS: ModelTarget[] = [
  { provider_id: 'mock', model_id: 'judge-mock-fast', column_index: 0 },
  { provider_id: 'mock', model_id: 'judge-mock-reasoner', column_index: 1 },
  { provider_id: 'mock', model_id: 'judge-mock-coder', column_index: 2 },
];

export const App: React.FC = () => {
  const [prompt, setPrompt] = useState<string>('');
  const [mode, setMode] = useState<ExecutionMode>('model');
  const [selectedModels, setSelectedModels] = useState<ModelTarget[]>(DEFAULT_MODELS);
  const [providers, setProviders] = useState<ProviderStatus[]>([]);
  const [currentSession, setCurrentSession] = useState<Session | null>(null);
  const [streamMap, setStreamMap] = useState<Record<number, string>>({});
  const [isRunning, setIsRunning] = useState<boolean>(false);
  const [attachments, setAttachments] = useState<{ name: string; size: number }[]>([]);

  // Modal & Drawer visibility toggles
  const [inspectedIndex, setInspectedIndex] = useState<number | null>(null);
  const [showComparison, setShowComparison] = useState<boolean>(false);
  const [showProviders, setShowProviders] = useState<boolean>(false);
  const [showHistory, setShowHistory] = useState<boolean>(false);
  const [showSettings, setShowSettings] = useState<boolean>(false);

  const eventSourceRef = useRef<EventSource | null>(null);

  // Load configured providers on mount
  useEffect(() => {
    loadProviders();
  }, []);

  const loadProviders = async () => {
    try {
      const list = await api.listProviders();
      setProviders(list);

      // If no live API keys are configured, set mock models by default for immediate usability
      const hasAnyLiveKey = list.some((p) => p.provider_id !== 'mock' && p.has_key);
      if (!hasAnyLiveKey) {
        setSelectedModels(MOCK_FALLBACK_MODELS);
      }
    } catch (e) {
      console.error('Failed to load providers:', e);
    }
  };

  const handleAddModel = () => {
    const nextCol = selectedModels.length;
    // Pick next available provider or default to mock/openai
    const provider = providers.find((p) => p.has_key) || providers[0] || { provider_id: 'mock', available_models: ['judge-mock-fast'] };
    const model = provider.available_models[0] || 'default-model';
    setSelectedModels([
      ...selectedModels,
      { provider_id: provider.provider_id, model_id: model, column_index: nextCol },
    ]);
  };

  const handleRemoveModel = (index: number) => {
    if (selectedModels.length <= 1) return;
    const updated = selectedModels
      .filter((_, i) => i !== index)
      .map((m, i) => ({ ...m, column_index: i }));
    setSelectedModels(updated);
  };

  const handleUpdateModel = (index: number, updated: Partial<ModelTarget>) => {
    setSelectedModels((prev) =>
      prev.map((m, i) => (i === index ? { ...m, ...updated } : m))
    );
  };

  const handleNewSession = () => {
    if (isRunning) {
      if (!confirm('An evaluation is running. Stop and start a new session?')) return;
      handleCancelAll();
    }
    setPrompt('');
    setCurrentSession(null);
    setStreamMap({});
    setAttachments([]);
  };

  const handleRun = async () => {
    if (!prompt.trim() || selectedModels.length === 0 || isRunning) return;

    try {
      setIsRunning(true);
      setStreamMap({});

      // Create session in backend
      const session = await api.createSession({
        prompt: prompt.trim(),
        mode,
        models: selectedModels,
      });

      setCurrentSession(session);

      // Connect to SSE event stream
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
      }

      const es = new EventSource(`/api/sessions/${session.id}/stream`);
      eventSourceRef.current = es;

      const eventTypes = [
        'execution_started',
        'text_streamed',
        'status_changed',
        'metrics_updated',
        'error_occurred',
        'execution_completed',
        'execution_cancelled',
      ];

      eventTypes.forEach((evType) => {
        es.addEventListener(evType, (event: MessageEvent) => {
          try {
            const data: SSEEvent = JSON.parse(event.data);
            handleSSEEvent(data);
          } catch (err) {
            console.error('SSE parse error', err);
          }
        });
      });

      es.onerror = () => {
        // Handle stream disconnect
      };
    } catch (err: any) {
      alert(err.message || 'Failed to start evaluation');
      setIsRunning(false);
    }
  };

  const handleSSEEvent = (event: SSEEvent) => {
    const colIdx = event.column_index;

    if (event.event_type === 'text_streamed') {
      const delta = event.payload.delta || '';
      setStreamMap((prev) => ({
        ...prev,
        [colIdx]: (prev[colIdx] || '') + delta,
      }));
    }

    // Update execution status in currentSession
    setCurrentSession((prev) => {
      if (!prev) return prev;
      const updatedExecs = prev.executions.map((e) => {
        if (e.id === event.execution_id || e.column_index === colIdx) {
          const updated = { ...e };
          if (event.event_type === 'status_changed' && event.payload.status) {
            updated.status = event.payload.status;
          }
          if (event.event_type === 'metrics_updated') {
            if (event.payload.duration_ms) updated.duration_ms = event.payload.duration_ms;
            if (event.payload.input_tokens) updated.input_tokens = event.payload.input_tokens;
            if (event.payload.output_tokens) updated.output_tokens = event.payload.output_tokens;
            if (event.payload.estimated_cost !== undefined) updated.estimated_cost = event.payload.estimated_cost;
          }
          if (event.event_type === 'error_occurred') {
            updated.status = 'failed';
            updated.error_message = event.payload.error;
          }
          if (event.event_type === 'execution_completed') {
            updated.status = 'completed';
            if (event.payload.output) updated.final_output = event.payload.output;
          }
          if (event.event_type === 'execution_cancelled') {
            updated.status = 'cancelled';
          }
          return updated;
        }
        return e;
      });

      // Check if all are done
      const allFinished = updatedExecs.every((e) =>
        ['completed', 'failed', 'cancelled'].includes(e.status)
      );
      if (allFinished) {
        setIsRunning(false);
        if (eventSourceRef.current) {
          eventSourceRef.current.close();
          eventSourceRef.current = null;
        }
      }

      return { ...prev, executions: updatedExecs };
    });
  };

  const handleCancelAll = () => {
    if (currentSession) {
      api.cancelSession(currentSession.id);
    }
    setIsRunning(false);
    if (eventSourceRef.current) {
      eventSourceRef.current.close();
      eventSourceRef.current = null;
    }
  };

  const handleStopSingle = (executionId: string) => {
    if (currentSession) {
      api.cancelSession(currentSession.id, executionId);
    }
  };

  const handleRetrySingle = (executionId: string) => {
    if (currentSession) {
      api.retryExecution(currentSession.id, executionId);
    }
  };

  const handleSelectHistorySession = async (session: Session) => {
    setCurrentSession(session);
    setPrompt(session.prompt);
    setMode(session.mode);
    setSelectedModels(
      session.executions.map((e) => ({
        provider_id: e.provider_id,
        model_id: e.model_id,
        column_index: e.column_index,
      }))
    );
    // Populate streamMap from completed outputs
    const map: Record<number, string> = {};
    session.executions.forEach((e) => {
      map[e.column_index] = e.final_output;
    });
    setStreamMap(map);
  };

  const activeCount =
    currentSession?.executions.filter((e) => e.status === 'running').length || 0;
  const hasCompleted = Boolean(
    currentSession?.executions.some((e) => e.status === 'completed')
  );

  return (
    <div className="flex flex-col h-screen w-screen overflow-hidden bg-[#0b0d13]">
      {/* Area A: Top Navigation */}
      <TopNav
        onNewSession={handleNewSession}
        onOpenHistory={() => setShowHistory(true)}
        onOpenProviders={() => setShowProviders(true)}
        onOpenComparison={() => setShowComparison(true)}
        onOpenSettings={() => setShowSettings(true)}
        activeExecutionsCount={activeCount}
        totalExecutionsCount={selectedModels.length}
        hasCompletedSession={hasCompleted}
      />

      {/* Area B: Central Shared Prompt Composer */}
      <PromptComposer
        prompt={prompt}
        onChangePrompt={setPrompt}
        mode={mode}
        onChangeMode={setMode}
        selectedModels={selectedModels}
        onAddModel={handleAddModel}
        onRemoveModel={handleRemoveModel}
        onUpdateModel={handleUpdateModel}
        providers={providers}
        isRunning={isRunning}
        onRun={handleRun}
        onCancelAll={handleCancelAll}
        attachments={attachments}
        onAddAttachment={(name, size) => setAttachments((prev) => [...prev, { name, size }])}
        onRemoveAttachment={(name) => setAttachments((prev) => prev.filter((a) => a.name !== name))}
      />

      {/* Area C: Multi-Column Independent Execution Grid */}
      <ExecutionColumns
        targets={selectedModels}
        executions={currentSession?.executions || []}
        streamMap={streamMap}
        providers={providers}
        onUpdateTarget={handleUpdateModel}
        onRemoveColumn={handleRemoveModel}
        onInspect={(idx) => setInspectedIndex(idx)}
        onStop={handleStopSingle}
        onRetry={handleRetrySingle}
      />

      {/* Column Inspector Modal */}
      {inspectedIndex !== null && (
        <ColumnInspector
          target={selectedModels[inspectedIndex]}
          execution={currentSession?.executions.find((e) => e.column_index === inspectedIndex)}
          streamText={streamMap[inspectedIndex] || ''}
          onClose={() => setInspectedIndex(null)}
        />
      )}

      {/* Comparison & Evaluation Dashboard Modal */}
      {showComparison && currentSession && (
        <ComparisonModal
          session={currentSession}
          onClose={() => setShowComparison(false)}
        />
      )}

      {/* Providers & Key Management Modal */}
      {showProviders && (
        <ProvidersModal
          providers={providers}
          onRefresh={loadProviders}
          onClose={() => setShowProviders(false)}
        />
      )}

      {/* Session History Drawer */}
      {showHistory && (
        <HistoryDrawer
          onSelectSession={handleSelectHistorySession}
          onClose={() => setShowHistory(false)}
        />
      )}

      {/* Application Settings Modal */}
      {showSettings && (
        <SettingsModal onClose={() => setShowSettings(false)} />
      )}
    </div>
  );
};
