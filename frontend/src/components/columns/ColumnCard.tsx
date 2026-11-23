import React, { useRef, useEffect, useState } from 'react';
import { Maximize2, RotateCcw, Copy, Check, AlertCircle } from 'lucide-react';
import { Execution, ModelTarget, ProviderStatus } from '../../types';

interface ColumnCardProps {
  index: number;
  target: ModelTarget;
  execution?: Execution;
  streamText: string;
  providers: ProviderStatus[];
  onUpdateTarget: (index: number, updated: Partial<ModelTarget>) => void;
  onInspect: (index: number) => void;
  onStop: (executionId: string) => void;
  onRetry: (executionId: string) => void;
}

export const ColumnCard: React.FC<ColumnCardProps> = ({
  index,
  target,
  execution,
  streamText,
  providers,
  onUpdateTarget,
  onInspect,
  onStop: _onStop,
  onRetry,
}) => {
  const contentRef = useRef<HTMLDivElement>(null);
  const [copied, setCopied] = useState(false);

  const status = execution?.status || 'pending';
  const isRunning = status === 'running';
  const isCompleted = status === 'completed';
  const isFailed = status === 'failed';

  useEffect(() => {
    if (isRunning && contentRef.current) {
      contentRef.current.scrollTop = contentRef.current.scrollHeight;
    }
  }, [streamText, isRunning]);

  const handleCopy = () => {
    const text = streamText || execution?.final_output || '';
    if (text) {
      navigator.clipboard.writeText(text);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  const currentProvider = providers.find((p) => p.provider_id === target.provider_id);
  const availableModels = currentProvider?.available_models || [target.model_id];

  return (
    <div className="flex-1 flex flex-col h-full overflow-hidden select-text relative group bg-transparent">
      {/* Minimal Header */}
      <div className="px-5 py-2.5 flex items-center justify-between border-b border-zinc-800/60 select-none">
        <div className="flex items-center space-x-2">
          {/* Status Dot */}
          <span
            className={`w-2 h-2 rounded-full shrink-0 ${
              isRunning
                ? 'bg-indigo-400 animate-pulse'
                : isCompleted
                ? 'bg-emerald-400'
                : isFailed
                ? 'bg-red-400'
                : 'bg-zinc-600'
            }`}
          />

          <select
            value={target.model_id}
            disabled={isRunning}
            onChange={(e) => onUpdateTarget(index, { model_id: e.target.value })}
            className="bg-transparent text-xs font-mono font-semibold text-zinc-200 focus:outline-none cursor-pointer truncate max-w-[180px]"
          >
            {availableModels.map((m) => (
              <option key={m} value={m} className="bg-zinc-900 text-zinc-200">
                {m}
              </option>
            ))}
          </select>
        </div>

        {/* Header Tools */}
        <div className="flex items-center space-x-1 opacity-0 group-hover:opacity-100 transition">
          <button
            onClick={handleCopy}
            className="p-1 rounded text-zinc-500 hover:text-zinc-200 hover:bg-zinc-800 transition"
            title="Copy response"
          >
            {copied ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Copy className="w-3.5 h-3.5" />}
          </button>

          <button
            onClick={() => onInspect(index)}
            className="p-1 rounded text-zinc-500 hover:text-zinc-200 hover:bg-zinc-800 transition"
            title="Inspect"
          >
            <Maximize2 className="w-3.5 h-3.5" />
          </button>

          {execution && (isCompleted || isFailed) && (
            <button
              onClick={() => onRetry(execution.id)}
              className="p-1 rounded text-zinc-500 hover:text-zinc-200 hover:bg-zinc-800 transition"
              title="Retry"
            >
              <RotateCcw className="w-3.5 h-3.5" />
            </button>
          )}
        </div>
      </div>

      {/* Streamed Output Content */}
      <div
        ref={contentRef}
        className="flex-1 p-5 overflow-y-auto font-sans text-xs leading-relaxed text-zinc-300 space-y-3 pb-28"
      >
        {execution?.error_message && (
          <div className="p-3 rounded-lg bg-red-950/30 border border-red-800/50 text-red-300 font-mono text-[11px] flex items-start space-x-2">
            <AlertCircle className="w-4 h-4 text-red-400 shrink-0 mt-0.5" />
            <span>{execution.error_message}</span>
          </div>
        )}

        {streamText || execution?.final_output ? (
          <div className="whitespace-pre-wrap font-mono text-[12px] text-zinc-200 leading-relaxed selection:bg-indigo-900/60">
            {streamText || execution?.final_output}
          </div>
        ) : (
          !isRunning && (
            <div className="h-full flex items-center justify-center text-zinc-700 text-xs font-mono select-none">
              Awaiting prompt
            </div>
          )
        )}
      </div>

      {/* Minimal Footer Telemetry */}
      {(execution?.duration_ms || isRunning) && (
        <div className="absolute bottom-24 left-5 right-5 flex items-center justify-between text-[10px] font-mono text-zinc-500 select-none pointer-events-none">
          <span>
            {execution?.duration_ms ? `${(execution.duration_ms / 1000).toFixed(2)}s` : '...'}
          </span>
          <span>
            {execution?.output_tokens ? `${execution.output_tokens} tok` : ''}
          </span>
          <span>
            {execution?.estimated_cost ? `$${execution.estimated_cost.toFixed(4)}` : ''}
          </span>
        </div>
      )}
    </div>
  );
};
