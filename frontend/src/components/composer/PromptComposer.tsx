import React, { useRef, useState } from 'react';
import { Play, Square, Paperclip, Bot, Sparkles, Plus, X, Layers } from 'lucide-react';
import { ExecutionMode, ModelTarget, ProviderStatus } from '../../types';

interface PromptComposerProps {
  prompt: string;
  onChangePrompt: (val: string) => void;
  mode: ExecutionMode;
  onChangeMode: (mode: ExecutionMode) => void;
  selectedModels: ModelTarget[];
  onAddModel: () => void;
  onRemoveModel: (index: number) => void;
  onUpdateModel: (index: number, updated: Partial<ModelTarget>) => void;
  providers: ProviderStatus[];
  isRunning: boolean;
  onRun: () => void;
  onCancelAll: () => void;
  attachments: { name: string; size: number }[];
  onAddAttachment: (name: string, size: number) => void;
  onRemoveAttachment: (name: string) => void;
}

export const PromptComposer: React.FC<PromptComposerProps> = ({
  prompt,
  onChangePrompt,
  mode,
  onChangeMode,
  selectedModels,
  onAddModel,
  onRemoveModel,
  onUpdateModel: _onUpdateModel,
  providers: _providers,
  isRunning,
  onRun,
  onCancelAll,
  attachments,
  onAddAttachment,
  onRemoveAttachment,
}) => {
  const fileInputRef = useRef<HTMLInputElement>(null);
  const [isDragOver, setIsDragOver] = useState(false);

  const handleKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    // Ctrl+Enter or Cmd+Enter submits
    if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
      e.preventDefault();
      if (!isRunning && prompt.trim()) {
        onRun();
      }
    }
  };

  const handleFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files;
    if (files) {
      for (let i = 0; i < files.length; i++) {
        onAddAttachment(files[i].name, files[i].size);
      }
    }
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    setIsDragOver(false);
    if (e.dataTransfer.files) {
      for (let i = 0; i < e.dataTransfer.files.length; i++) {
        onAddAttachment(e.dataTransfer.files[i].name, e.dataTransfer.files[i].size);
      }
    }
  };

  return (
    <section className="bg-[#131620] border-b border-zinc-800/80 px-4 py-3 select-none">
      <div className="max-w-7xl mx-auto space-y-2.5">
        {/* Composer Frame */}
        <div
          onDragOver={(e) => { e.preventDefault(); setIsDragOver(true); }}
          onDragLeave={() => setIsDragOver(false)}
          onDrop={handleDrop}
          className={`relative rounded-xl border bg-[#0d0f17] transition-all shadow-lg ${
            isDragOver
              ? 'border-indigo-500 bg-indigo-950/20 ring-2 ring-indigo-500/20'
              : 'border-zinc-800/90 focus-within:border-zinc-700/80'
          }`}
        >
          {/* Main Shared Prompt Input */}
          <textarea
            value={prompt}
            onChange={(e) => onChangePrompt(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="Enter your task, prompt or instructions to evaluate simultaneously across all selected models... (Cmd/Ctrl + Enter to run)"
            rows={3}
            className="w-full bg-transparent text-zinc-100 placeholder-zinc-500 text-sm px-3.5 pt-3 pb-2 resize-y min-h-[72px] max-h-[220px] focus:outline-none leading-relaxed font-sans"
          />

          {/* Attached Files Strip */}
          {attachments.length > 0 && (
            <div className="px-3 pb-2 flex flex-wrap gap-1.5 border-t border-zinc-800/50 pt-1.5">
              {attachments.map((file) => (
                <span
                  key={file.name}
                  className="inline-flex items-center space-x-1 px-2 py-0.5 rounded bg-zinc-800/80 border border-zinc-700/60 text-xs text-zinc-300 font-mono"
                >
                  <Paperclip className="w-3 h-3 text-zinc-400" />
                  <span className="truncate max-w-[140px]">{file.name}</span>
                  <button
                    onClick={() => onRemoveAttachment(file.name)}
                    className="hover:text-red-400 p-0.5 text-zinc-400"
                  >
                    <X className="w-2.5 h-2.5" />
                  </button>
                </span>
              ))}
            </div>
          )}

          {/* Composer Controls Bar */}
          <div className="flex flex-wrap items-center justify-between gap-2 px-3 py-2 bg-[#10131d] rounded-b-xl border-t border-zinc-800/60">
            {/* Left Controls: Attachments & Mode Selector */}
            <div className="flex items-center space-x-2">
              <input
                ref={fileInputRef}
                type="file"
                multiple
                className="hidden"
                onChange={handleFileChange}
              />
              <button
                type="button"
                onClick={() => fileInputRef.current?.click()}
                className="flex items-center space-x-1.5 px-2.5 py-1 rounded-md text-xs font-medium text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800 transition border border-transparent hover:border-zinc-700"
                title="Attach text, code, or context files"
              >
                <Paperclip className="w-3.5 h-3.5" />
                <span>Attach</span>
              </button>

              {/* Mode Switcher */}
              <div className="flex items-center bg-zinc-900 rounded-md p-0.5 border border-zinc-800">
                <button
                  type="button"
                  onClick={() => onChangeMode('model')}
                  className={`flex items-center space-x-1 px-2.5 py-0.5 rounded text-xs font-medium transition ${
                    mode === 'model'
                      ? 'bg-indigo-600 text-white shadow-sm'
                      : 'text-zinc-400 hover:text-zinc-200'
                  }`}
                >
                  <Sparkles className="w-3 h-3" />
                  <span>Model Mode</span>
                </button>
                <button
                  type="button"
                  onClick={() => onChangeMode('agent')}
                  className={`flex items-center space-x-1 px-2.5 py-0.5 rounded text-xs font-medium transition ${
                    mode === 'agent'
                      ? 'bg-purple-600 text-white shadow-sm'
                      : 'text-zinc-400 hover:text-zinc-200'
                  }`}
                >
                  <Bot className="w-3 h-3" />
                  <span>Agent Mode</span>
                </button>
              </div>
            </div>

            {/* Right Controls: Model count & Prominent Run button */}
            <div className="flex items-center space-x-2">
              <span className="text-xs text-zinc-400 font-mono flex items-center space-x-1">
                <Layers className="w-3.5 h-3.5 text-zinc-500" />
                <span>{selectedModels.length} Models Selected</span>
              </span>

              {isRunning ? (
                <button
                  type="button"
                  onClick={onCancelAll}
                  className="flex items-center space-x-1.5 px-4 py-1.5 rounded-lg bg-red-600/90 hover:bg-red-500 text-white text-xs font-semibold shadow-md transition"
                >
                  <Square className="w-3.5 h-3.5 fill-current" />
                  <span>STOP ALL</span>
                </button>
              ) : (
                <button
                  type="button"
                  onClick={onRun}
                  disabled={!prompt.trim() || selectedModels.length === 0}
                  className={`flex items-center space-x-1.5 px-5 py-1.5 rounded-lg text-xs font-semibold shadow-md transition ${
                    prompt.trim() && selectedModels.length > 0
                      ? 'bg-indigo-600 hover:bg-indigo-500 text-white cursor-pointer hover:shadow-indigo-500/20'
                      : 'bg-zinc-800 text-zinc-500 cursor-not-allowed border border-zinc-700/40'
                  }`}
                >
                  <Play className="w-3.5 h-3.5 fill-current" />
                  <span>RUN</span>
                </button>
              )}
            </div>
          </div>
        </div>

        {/* Selected Models Pill Bar & Add Column Button */}
        <div className="flex items-center justify-between overflow-x-auto py-0.5">
          <div className="flex items-center space-x-2">
            <span className="text-[11px] uppercase tracking-wider text-zinc-500 font-semibold mr-1">
              Active Targets:
            </span>
            {selectedModels.map((target, idx) => (
              <div
                key={idx}
                className="flex items-center space-x-1.5 px-2.5 py-1 rounded-md bg-zinc-900 border border-zinc-800 text-xs text-zinc-300 font-mono shadow-sm group hover:border-zinc-700"
              >
                <span className="w-1.5 h-1.5 rounded-full bg-indigo-400"></span>
                <span className="font-medium text-zinc-200">{target.provider_id}:</span>
                <span className="text-zinc-400">{target.model_id}</span>
                {selectedModels.length > 1 && (
                  <button
                    onClick={() => onRemoveModel(idx)}
                    className="text-zinc-500 hover:text-red-400 ml-1"
                    title="Remove model column"
                  >
                    <X className="w-3 h-3" />
                  </button>
                )}
              </div>
            ))}
          </div>

          <button
            onClick={onAddModel}
            className="flex items-center space-x-1 text-xs text-indigo-400 hover:text-indigo-300 px-2 py-1 rounded hover:bg-indigo-950/30 font-medium transition"
          >
            <Plus className="w-3.5 h-3.5" />
            <span>Add Column</span>
          </button>
        </div>
      </div>
    </section>
  );
};
