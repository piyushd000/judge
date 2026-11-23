import React, { useRef, useState } from 'react';
import { ArrowUp, Square, Paperclip, X, Sparkles, Bot } from 'lucide-react';
import { ExecutionMode, ModelTarget } from '../../types';

interface PromptComposerProps {
  prompt: string;
  onChangePrompt: (val: string) => void;
  mode: ExecutionMode;
  onChangeMode: (mode: ExecutionMode) => void;
  selectedModels: ModelTarget[];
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
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      if (!isRunning && prompt.trim() && selectedModels.length > 0) {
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
    <div className="fixed bottom-6 left-1/2 -translate-x-1/2 w-full max-w-2xl px-4 z-30 select-none">
      <div
        onDragOver={(e) => { e.preventDefault(); setIsDragOver(true); }}
        onDragLeave={() => setIsDragOver(false)}
        onDrop={handleDrop}
        className={`relative rounded-2xl bg-[#121520]/95 backdrop-blur-md border shadow-2xl transition-all ${
          isDragOver 
            ? 'border-indigo-500 ring-2 ring-indigo-500/20' 
            : 'border-zinc-800/90 focus-within:border-zinc-700'
        }`}
      >
        {/* Attached files strip */}
        {attachments.length > 0 && (
          <div className="px-3.5 pt-2.5 pb-1 flex flex-wrap gap-1.5 border-b border-zinc-800/60">
            {attachments.map((f) => (
              <span
                key={f.name}
                className="inline-flex items-center space-x-1 px-2 py-0.5 rounded-md bg-zinc-800 text-[11px] font-mono text-zinc-300"
              >
                <Paperclip className="w-3 h-3 text-zinc-400" />
                <span className="truncate max-w-[120px]">{f.name}</span>
                <button
                  onClick={() => onRemoveAttachment(f.name)}
                  className="hover:text-red-400 p-0.5 text-zinc-400"
                >
                  <X className="w-2.5 h-2.5" />
                </button>
              </span>
            ))}
          </div>
        )}

        {/* Input box */}
        <textarea
          value={prompt}
          onChange={(e) => onChangePrompt(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder="Ask or give a prompt to all 3 models... (Press Enter to send)"
          rows={2}
          className="w-full bg-transparent text-zinc-100 placeholder-zinc-500 text-xs px-4 pt-3 pb-2 resize-none focus:outline-none max-h-32 leading-relaxed font-sans"
        />

        {/* Footer actions inside the pill */}
        <div className="flex items-center justify-between px-3 pb-2.5 pt-0.5">
          <div className="flex items-center space-x-1.5">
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
              className="p-1.5 rounded-lg text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800 transition"
              title="Attach files"
            >
              <Paperclip className="w-3.5 h-3.5" />
            </button>

            {/* Mode switch pill */}
            <button
              type="button"
              onClick={() => onChangeMode(mode === 'model' ? 'agent' : 'model')}
              className="flex items-center space-x-1 px-2 py-0.5 rounded-full text-[10px] font-medium bg-zinc-800/80 hover:bg-zinc-700/80 text-zinc-300 border border-zinc-700/50 transition"
              title="Toggle execution mode"
            >
              {mode === 'model' ? (
                <>
                  <Sparkles className="w-3 h-3 text-indigo-400" />
                  <span>Model Mode</span>
                </>
              ) : (
                <>
                  <Bot className="w-3 h-3 text-purple-400" />
                  <span>Agent Mode</span>
                </>
              )}
            </button>

            <span className="text-[10px] text-zinc-500 font-mono pl-1">
              {selectedModels.length} models
            </span>
          </div>

          <div>
            {isRunning ? (
              <button
                type="button"
                onClick={onCancelAll}
                className="w-7 h-7 rounded-full bg-red-600 hover:bg-red-500 text-white flex items-center justify-center transition shadow-md"
                title="Stop execution"
              >
                <Square className="w-3 h-3 fill-current" />
              </button>
            ) : (
              <button
                type="button"
                onClick={onRun}
                disabled={!prompt.trim() || selectedModels.length === 0}
                className={`w-7 h-7 rounded-full flex items-center justify-center transition shadow-md ${
                  prompt.trim() && selectedModels.length > 0
                    ? 'bg-zinc-100 hover:bg-white text-zinc-950 cursor-pointer'
                    : 'bg-zinc-800 text-zinc-500 cursor-not-allowed'
                }`}
                title="Send to all 3 models"
              >
                <ArrowUp className="w-3.5 h-3.5 stroke-[2.5]" />
              </button>
            )}
          </div>
        </div>
      </div>
    </div>
  );
};
