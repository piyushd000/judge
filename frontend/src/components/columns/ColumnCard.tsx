import React, { useRef, useEffect } from 'react';
import { 
  Maximize2, RotateCcw, Square, AlertCircle, CheckCircle2, 
  Clock, Coins, Cpu, Copy, Check, Trash2 
} from 'lucide-react';
import { Execution, ModelTarget, ProviderStatus } from '../../types';

interface ColumnCardProps {
  index: number;
  target: ModelTarget;
  execution?: Execution;
  streamText: string;
  providers: ProviderStatus[];
  onUpdateTarget: (index: number, updated: Partial<ModelTarget>) => void;
  onRemoveColumn: (index: number) => void;
  onInspect: (index: number) => void;
  onStop: (executionId: string) => void;
  onRetry: (executionId: string) => void;
  canRemove: boolean;
}

export const ColumnCard: React.FC<ColumnCardProps> = ({
  index,
  target,
  execution,
  streamText,
  providers,
  onUpdateTarget,
  onRemoveColumn,
  onInspect,
  onStop,
  onRetry,
  canRemove,
}) => {
  const contentRef = useRef<HTMLDivElement>(null);
  const [copied, setCopied] = React.useState(false);

  const status = execution?.status || 'pending';
  const isRunning = status === 'running';
  const isCompleted = status === 'completed';
  const isFailed = status === 'failed';
  const isCancelled = status === 'cancelled';

  // Auto-scroll when streaming
  useEffect(() => {
    if (isRunning && contentRef.current) {
      contentRef.current.scrollTop = contentRef.current.scrollHeight;
    }
  }, [streamText, isRunning]);

  const handleCopy = () => {
    const textToCopy = streamText || execution?.final_output || '';
    if (textToCopy) {
      navigator.clipboard.writeText(textToCopy);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    }
  };

  const currentProvider = providers.find((p) => p.provider_id === target.provider_id);
  const availableModels = currentProvider?.available_models || [target.model_id];

  return (
    <div className="flex flex-col h-full bg-[#11141e] border border-zinc-800/90 rounded-xl overflow-hidden shadow-md transition-all flex-1 min-w-[320px] max-w-full">
      {/* Column Header */}
      <div className="px-3.5 py-2.5 bg-[#141824] border-b border-zinc-800/80 flex items-center justify-between select-none">
        <div className="flex items-center space-x-2 truncate">
          <span className="w-2 h-2 rounded-full bg-indigo-500 shrink-0"></span>
          <div className="flex flex-col truncate">
            <div className="flex items-center space-x-1.5">
              <span className="text-xs font-semibold text-zinc-100 uppercase tracking-wider">
                {target.provider_id}
              </span>
              <span className="text-zinc-600">/</span>
              {/* Model Selector Dropdown */}
              <select
                value={target.model_id}
                disabled={isRunning}
                onChange={(e) => onUpdateTarget(index, { model_id: e.target.value })}
                className="bg-transparent text-xs text-zinc-300 font-mono font-medium focus:outline-none cursor-pointer truncate max-w-[150px]"
              >
                {availableModels.map((m) => (
                  <option key={m} value={m} className="bg-zinc-900 text-zinc-200">
                    {m}
                  </option>
                ))}
              </select>
            </div>
          </div>
        </div>

        {/* Right Header Actions & Status Pill */}
        <div className="flex items-center space-x-2">
          {isRunning && (
            <span className="flex items-center space-x-1 px-2 py-0.5 rounded text-[10px] font-mono bg-indigo-950/80 border border-indigo-500/40 text-indigo-300 animate-pulse">
              <span>STREAMING</span>
            </span>
          )}
          {isCompleted && (
            <span className="flex items-center space-x-1 px-2 py-0.5 rounded text-[10px] font-mono bg-emerald-950/80 border border-emerald-500/40 text-emerald-300">
              <CheckCircle2 className="w-3 h-3 text-emerald-400" />
              <span>DONE</span>
            </span>
          )}
          {isFailed && (
            <span className="flex items-center space-x-1 px-2 py-0.5 rounded text-[10px] font-mono bg-red-950/80 border border-red-500/40 text-red-300">
              <AlertCircle className="w-3 h-3 text-red-400" />
              <span>FAILED</span>
            </span>
          )}
          {isCancelled && (
            <span className="flex items-center space-x-1 px-2 py-0.5 rounded text-[10px] font-mono bg-amber-950/80 border border-amber-500/40 text-amber-300">
              <span>CANCELLED</span>
            </span>
          )}

          {/* Expand / Inspect */}
          <button
            onClick={() => onInspect(index)}
            className="p-1 rounded text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800 transition"
            title="Inspect in full screen view"
          >
            <Maximize2 className="w-3.5 h-3.5" />
          </button>

          {/* Remove Column */}
          {canRemove && (
            <button
              onClick={() => onRemoveColumn(index)}
              disabled={isRunning}
              className="p-1 rounded text-zinc-500 hover:text-red-400 hover:bg-zinc-800 transition disabled:opacity-30"
              title="Remove this column"
            >
              <Trash2 className="w-3.5 h-3.5" />
            </button>
          )}
        </div>
      </div>

      {/* Main Conversation / Output Area */}
      <div
        ref={contentRef}
        className="flex-1 p-4 overflow-y-auto font-sans text-xs leading-relaxed text-zinc-200 space-y-3 select-text"
      >
        {/* Error Notification */}
        {execution?.error_message && (
          <div className="p-3 rounded-lg bg-red-950/40 border border-red-800/60 text-red-300 space-y-1">
            <div className="flex items-center space-x-1.5 font-semibold text-xs text-red-400">
              <AlertCircle className="w-4 h-4 text-red-400" />
              <span>Execution Error</span>
            </div>
            <p className="font-mono text-[11px] break-all">{execution.error_message}</p>
          </div>
        )}

        {/* Output Text Stream or Completed Output */}
        {streamText || execution?.final_output ? (
          <div className="relative group">
            <button
              onClick={handleCopy}
              className="absolute top-0 right-0 p-1.5 rounded bg-zinc-800/80 text-zinc-400 hover:text-zinc-200 opacity-0 group-hover:opacity-100 transition shadow"
              title="Copy output"
            >
              {copied ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Copy className="w-3.5 h-3.5" />}
            </button>
            <div className="whitespace-pre-wrap break-words font-mono text-[12px] text-zinc-200 selection:bg-indigo-900/60 leading-relaxed">
              {streamText || execution?.final_output}
            </div>
          </div>
        ) : (
          !isRunning && (
            <div className="h-full flex flex-col items-center justify-center text-zinc-600 space-y-2 py-12 select-none">
              <Cpu className="w-8 h-8 stroke-1 text-zinc-700" />
              <p className="text-xs">Awaiting task execution</p>
            </div>
          )
        )}
      </div>

      {/* Column Footer: Metrics & Individual Controls */}
      <div className="px-3 py-2 bg-[#141824] border-t border-zinc-800/80 flex items-center justify-between text-[11px] font-mono text-zinc-400 select-none">
        {/* Left: Stopwatch & Token / Cost Metrics */}
        <div className="flex items-center space-x-3">
          <span className="flex items-center space-x-1" title="Execution duration">
            <Clock className="w-3 h-3 text-zinc-500" />
            <span>
              {execution?.duration_ms
                ? `${(execution.duration_ms / 1000).toFixed(2)}s`
                : '0.00s'}
            </span>
          </span>

          <span className="flex items-center space-x-1" title="Tokens (Input / Output)">
            <Cpu className="w-3 h-3 text-zinc-500" />
            <span>
              {execution?.output_tokens
                ? `${execution.input_tokens || 0} / ${execution.output_tokens}`
                : '0 / 0'}
            </span>
          </span>

          <span className="flex items-center space-x-1" title="Estimated API cost">
            <Coins className="w-3 h-3 text-zinc-500" />
            <span>${(execution?.estimated_cost || 0).toFixed(4)}</span>
          </span>
        </div>

        {/* Right: Individual Stop / Retry buttons */}
        <div className="flex items-center space-x-1">
          {isRunning && execution && (
            <button
              onClick={() => onStop(execution.id)}
              className="p-1 rounded text-red-400 hover:bg-red-950/40 transition"
              title="Stop this model execution"
            >
              <Square className="w-3 h-3 fill-current" />
            </button>
          )}

          {(isCompleted || isFailed || isCancelled) && execution && (
            <button
              onClick={() => onRetry(execution.id)}
              className="p-1 rounded text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 transition"
              title="Retry this model execution"
            >
              <RotateCcw className="w-3 h-3" />
            </button>
          )}
        </div>
      </div>
    </div>
  );
};
