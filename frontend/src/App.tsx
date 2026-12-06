import React, { useState, useEffect, useRef } from 'react';
import { PanelLeft, Zap } from 'lucide-react';
import { SidebarDrawer } from './components/nav/SidebarDrawer';
import { PromptComposer } from './components/composer/PromptComposer';
import { ExecutionColumns } from './components/columns/ExecutionColumns';
import { ColumnInspector } from './components/inspector/ColumnInspector';
import { ComparisonModal } from './components/comparison/ComparisonModal';
import { BenchmarkModal } from './components/benchmark/BenchmarkModal';
import { SettingsModal } from './components/settings/SettingsModal';
import { Session, ModelTarget, ExecutionMode, ProviderStatus, SSEEvent } from './types';
import { api } from './services/api';
import { ScalesOfJustice, VerdictOverlay } from './components/branding/CourtGraphics';

const DEFAULT_MODELS: ModelTarget[] = [];

export const App: React.FC = () => {
  const [prompt, setPrompt] = useState<string>('');
  const [mode, setMode] = useState<ExecutionMode>('model');
  const [selectedModels, setSelectedModels] = useState<ModelTarget[]>(DEFAULT_MODELS);
  const [providers, setProviders] = useState<ProviderStatus[]>([]);
  const [currentSession, setCurrentSession] = useState<Session | null>(null);
  const [streamMap, setStreamMap] = useState<Record<number, string>>({});
  const [isRunning, setIsRunning] = useState<boolean>(false);
  const [attachments, setAttachments] = useState<{ name: string; size: number }[]>([]);

  // Drawers & Modals
  const [isDrawerOpen, setIsDrawerOpen] = useState<boolean>(false);
  const [inspectedIndex, setInspectedIndex] = useState<number | null>(null);
  const [showComparison, setShowComparison] = useState<boolean>(false);
  const [showBenchmark, setShowBenchmark] = useState<boolean>(false);
  const [showSettings, setShowSettings] = useState<boolean>(false);
  const [verdictWinner, setVerdictWinner] = useState<string | null>(null);

  const eventSourceRef = useRef<EventSource | null>(null);

  // Close any open event stream when the app unmounts.
  useEffect(() => {
    return () => {
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
        eventSourceRef.current = null;
      }
    };
  }, []);

  useEffect(() => {
    loadProviders();
  }, []);

  const loadProviders = async () => {
    try {
      const list = await api.listProviders();
      setProviders(list);

      // Check if user has active live keys
      const activeLive = list.filter((p) => p.provider_id !== 'mock' && p.has_key);
      if (activeLive.length >= 2) {
        setSelectedModels([
          { provider_id: activeLive[0].provider_id, model_id: activeLive[0].available_models[0], column_index: 0 },
          { provider_id: activeLive[1].provider_id, model_id: activeLive[1].available_models[0], column_index: 1 },
          { provider_id: activeLive[2]?.provider_id || activeLive[0].provider_id, model_id: activeLive[2]?.available_models[0] || activeLive[0].available_models[1] || 'default', column_index: 2 },
        ]);
      }
    } catch (e) {
      console.error('Failed to load providers:', e);
    }
  };

  const handleUpdateModel = (index: number, updated: Partial<ModelTarget>) => {
    setSelectedModels((prev) =>
      prev.map((m, i) => (i === index ? { ...m, ...updated } : m))
    );
  };

  const handleNewSession = () => {
    if (isRunning) {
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

      const session = await api.createSession({
        prompt: prompt.trim(),
        mode,
        models: selectedModels,
      });

      setCurrentSession(session);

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

  const handleSelectHistorySession = (session: Session) => {
    // Close the live stream so events from a running session never get mixed
    // into the history session being viewed.
    if (eventSourceRef.current) {
      eventSourceRef.current.close();
      eventSourceRef.current = null;
    }
    setIsRunning(false);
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
    const map: Record<number, string> = {};
    session.executions.forEach((e) => {
      map[e.column_index] = e.final_output;
    });
    setStreamMap(map);
  };

  const hasCompleted = Boolean(
    currentSession?.executions.some((e) => e.status === 'completed')
  );

  return (
    <div className={`flex flex-col h-screen w-screen overflow-hidden bg-[#090b10] text-zinc-100 font-sans select-none ${verdictWinner ? 'screen-shake' : ''}`}>
      {/* Top Minimal Bar */}
      <header className="h-11 px-4 flex items-center justify-between border-b border-zinc-800/60 z-20 bg-[#090b10]">
        {/* Left: Hamburger Drawer Trigger */}
        <div className="flex items-center space-x-2 shrink-0">
          <button
            onClick={() => setIsDrawerOpen(true)}
            className="p-1.5 rounded-md text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 transition"
            title="Open Sessions & Settings"
          >
            <PanelLeft className="w-4 h-4" />
          </button>

          <ScalesOfJustice className="w-5 h-5" />
          <span className="text-xs font-bold font-mono tracking-tight text-zinc-300">
            JUDGE
          </span>
        </div>

        {/* Center intentionally empty — the scales & gavel live in the gap below */}

        {/* Right: Benchmark (Compare moved to the sidebar drawer) */}
        <div className="flex items-center space-x-2 shrink-0">
          <button
            onClick={() => setShowBenchmark(true)}
            className="flex items-center space-x-1 px-2.5 py-1 rounded bg-zinc-100 hover:bg-zinc-200 text-zinc-900 text-xs font-mono font-semibold transition shadow-sm"
            title="Run standardized one-click AI benchmark protocol"
          >
            <Zap className="w-3 h-3 fill-current" />
            <span>Benchmark</span>
          </button>
        </div>
      </header>

      {/* Main Center Area: Divided into 3 columns by two vertical lines */}
      <main className="flex-1 w-full relative overflow-hidden flex flex-col">
        {/* Background Scales Watermark */}
        <div className="pointer-events-none fixed inset-0 flex items-center justify-center z-0">
          <ScalesOfJustice
            sway
            className="w-[min(85vw,85vh)] h-[min(85vw,85vh)] opacity-[0.09] drop-shadow-[0_0_64px_rgba(251,191,36,0.22)]"
          />
        </div>
        {currentSession?.prompt && (
          <div className="relative z-10 mx-auto max-w-3xl px-4 pt-3 pb-1 text-center">
            <div className="inline-block rounded-lg border border-zinc-700/70 bg-zinc-900/80 px-4 py-1.5 text-xs text-zinc-200">
              {currentSession.prompt}
            </div>
          </div>
        )}
        <ExecutionColumns
          targets={selectedModels}
          executions={currentSession?.executions || []}
          streamMap={streamMap}
          providers={providers}
          onUpdateTarget={handleUpdateModel}
          onInspect={(idx) => setInspectedIndex(idx)}
          onStop={handleStopSingle}
          onRetry={handleRetrySingle}
        />

        {/* Sleek Centered Bottom Prompt Box (OpenCode style) */}
        <PromptComposer
          prompt={prompt}
          onChangePrompt={setPrompt}
          mode={mode}
          onChangeMode={setMode}
          selectedModels={selectedModels}
          isRunning={isRunning}
          onRun={handleRun}
          onCancelAll={handleCancelAll}
          attachments={attachments}
          onAddAttachment={(name, size) => setAttachments((prev) => [...prev, { name, size }])}
          onRemoveAttachment={(name) => setAttachments((prev) => prev.filter((a) => a.name !== name))}
        />
      </main>

      {/* Top-Left Slide-out Drawer */}
      <SidebarDrawer
        isOpen={isDrawerOpen}
        onClose={() => setIsDrawerOpen(false)}
        onNewSession={handleNewSession}
        onSelectSession={handleSelectHistorySession}
        onOpenComparison={() => setShowComparison(true)}
        onOpenBenchmark={() => {
          setIsDrawerOpen(false);
          setShowBenchmark(true);
        }}
        onOpenSettings={() => {
          setIsDrawerOpen(false);
          setShowSettings(true);
        }}
        hasCompletedSession={hasCompleted}
        providers={providers}
        onRefreshProviders={loadProviders}
      />

      <SettingsModal
        isOpen={showSettings}
        onClose={() => setShowSettings(false)}
        providers={providers}
        onRefreshProviders={loadProviders}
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

      {/* Comparison Modal */}
      {showComparison && currentSession && (
        <ComparisonModal
          session={currentSession}
          onClose={() => setShowComparison(false)}
          onVerdictDecided={(modelName) => setVerdictWinner(modelName)}
        />
      )}

      {/* One-Click Benchmark Modal */}
      <BenchmarkModal
        isOpen={showBenchmark}
        onClose={() => setShowBenchmark(false)}
        models={selectedModels}
        onVerdictDecided={(modelName) => setVerdictWinner(modelName)}
      />

      {/* Courtroom Verdict Banner — pinned to the top-center of the screen only */}
      <VerdictOverlay winner={verdictWinner} onDone={() => setVerdictWinner(null)} />
    </div>
  );
};
