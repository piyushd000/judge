import React, { useState, useEffect, useRef } from 'react';
import { PanelLeft, BarChart3, Zap } from 'lucide-react';
import { SidebarDrawer } from './components/nav/SidebarDrawer';
import { PromptComposer } from './components/composer/PromptComposer';
import { ExecutionColumns } from './components/columns/ExecutionColumns';
import { ColumnInspector } from './components/inspector/ColumnInspector';
import { ComparisonModal } from './components/comparison/ComparisonModal';
import { BenchmarkModal } from './components/benchmark/BenchmarkModal';
import { Session, ModelTarget, ExecutionMode, ProviderStatus, SSEEvent } from './types';
import { api } from './services/api';
import { ScalesOfJustice, GavelEmblem, VerdictOverlay } from './components/branding/CourtGraphics';

const DEFAULT_MODELS: ModelTarget[] = [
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

  // Drawers & Modals
  const [isDrawerOpen, setIsDrawerOpen] = useState<boolean>(false);
  const [inspectedIndex, setInspectedIndex] = useState<number | null>(null);
  const [showComparison, setShowComparison] = useState<boolean>(false);
  const [showBenchmark, setShowBenchmark] = useState<boolean>(false);
  const [verdictWinner, setVerdictWinner] = useState<string | null>(null);

  const eventSourceRef = useRef<EventSource | null>(null);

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

  const displayPrompt = currentSession?.prompt || prompt.trim();

  return (
    <div className="flex flex-col h-screen w-screen overflow-hidden bg-[#090b10] text-zinc-100 font-sans select-none">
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

          <span className="text-xs font-bold font-mono tracking-tight text-zinc-300">
            JUDGE
          </span>
        </div>

        {/* Center: Top Prompt Display (Replaces 'One task...' when prompt is entered) */}
        <div className="flex-1 max-w-2xl mx-4 flex items-center justify-center overflow-hidden">
          {displayPrompt ? (
            <div 
              className="flex items-center space-x-2 px-3 py-1 rounded-md bg-[#12151f] border border-zinc-800/80 text-xs font-mono text-zinc-200 truncate max-w-full shadow-xs"
              title={displayPrompt}
            >
              <span className="text-indigo-400 font-semibold uppercase text-[10px] tracking-wider shrink-0">
                Prompt:
              </span>
              <span className="truncate">
                {displayPrompt}
              </span>
            </div>
          ) : (
            <div className="flex items-center gap-3 select-none" title="One task • 3 Models • Parallel evaluation">
              <ScalesOfJustice sway className="w-7 h-7" />
              <GavelEmblem className="w-6 h-6 opacity-90" />
            </div>
          )}
        </div>

        {/* Right: Benchmark & Quick Compare */}
        <div className="flex items-center space-x-2 shrink-0">
          <button
            onClick={() => setShowBenchmark(true)}
            className="flex items-center space-x-1 px-2.5 py-1 rounded bg-indigo-600/90 hover:bg-indigo-500 text-white text-xs font-mono font-semibold transition shadow-sm"
            title="Run standardized one-click AI benchmark protocol"
          >
            <Zap className="w-3 h-3 fill-current" />
            <span>Benchmark</span>
          </button>

          {hasCompleted && (
            <button
              onClick={() => setShowComparison(true)}
              className="flex items-center space-x-1 px-2.5 py-1 rounded bg-zinc-800 hover:bg-zinc-700 text-zinc-200 text-xs font-mono font-medium border border-zinc-700 transition"
            >
              <BarChart3 className="w-3.5 h-3.5" />
              <span>Compare</span>
            </button>
          )}
        </div>
      </header>

      {/* Visual Gap separating the Top Prompt from the 3 LLM Models */}
      <div className="h-3 w-full bg-[#08090d] shrink-0 border-b border-zinc-800/40" />

      {/* Main Center Area: Divided into 3 columns by two vertical lines */}
      <main className="flex-1 w-full relative overflow-hidden flex flex-col">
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
        hasCompletedSession={hasCompleted}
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
