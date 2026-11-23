import React, { useState } from 'react';
import { X, Copy, Check, Clock, Cpu, Coins } from 'lucide-react';
import { Execution, ModelTarget } from '../../types';

interface ColumnInspectorProps {
  target: ModelTarget;
  execution?: Execution;
  streamText: string;
  onClose: () => void;
}

export const ColumnInspector: React.FC<ColumnInspectorProps> = ({
  target,
  execution,
  streamText,
  onClose,
}) => {
  const [activeTab, setActiveTab] = useState<'output' | 'metrics' | 'raw'>('output');
  const [copied, setCopied] = useState(false);

  const output = streamText || execution?.final_output || 'No output recorded.';

  const handleCopy = () => {
    navigator.clipboard.writeText(output);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/75 backdrop-blur-sm flex items-center justify-center p-6">
      <div className="bg-[#121520] border border-zinc-800 rounded-2xl w-full max-w-4xl h-[85vh] flex flex-col shadow-2xl overflow-hidden">
        {/* Modal Header */}
        <div className="px-6 py-4 bg-[#161a28] border-b border-zinc-800 flex items-center justify-between">
          <div className="flex items-center space-x-3">
            <span className="w-2.5 h-2.5 rounded-full bg-indigo-500"></span>
            <div>
              <div className="flex items-center space-x-2">
                <h2 className="text-sm font-bold text-zinc-100 uppercase tracking-wide">
                  {target.provider_id}
                </h2>
                <span className="text-zinc-600">/</span>
                <span className="text-xs font-mono text-zinc-300 font-medium">
                  {target.model_id}
                </span>
              </div>
              <p className="text-[11px] text-zinc-400 font-mono">
                Column #{target.column_index + 1} • Execution ID: {execution?.id || 'Pending'}
              </p>
            </div>
          </div>

          <div className="flex items-center space-x-2">
            <button
              onClick={handleCopy}
              className="flex items-center space-x-1.5 px-3 py-1.5 rounded-lg bg-zinc-800 text-xs font-medium text-zinc-300 hover:text-zinc-100 hover:bg-zinc-700 transition"
            >
              {copied ? <Check className="w-3.5 h-3.5 text-emerald-400" /> : <Copy className="w-3.5 h-3.5" />}
              <span>{copied ? 'Copied' : 'Copy Output'}</span>
            </button>

            <button
              onClick={onClose}
              className="p-1.5 rounded-lg text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 transition"
            >
              <X className="w-5 h-5" />
            </button>
          </div>
        </div>

        {/* Tab Navigation */}
        <div className="px-6 border-b border-zinc-800 bg-[#131622] flex space-x-6 text-xs font-medium">
          <button
            onClick={() => setActiveTab('output')}
            className={`py-2.5 border-b-2 transition ${
              activeTab === 'output'
                ? 'border-indigo-500 text-indigo-400'
                : 'border-transparent text-zinc-400 hover:text-zinc-200'
            }`}
          >
            Formatted Output
          </button>
          <button
            onClick={() => setActiveTab('metrics')}
            className={`py-2.5 border-b-2 transition ${
              activeTab === 'metrics'
                ? 'border-indigo-500 text-indigo-400'
                : 'border-transparent text-zinc-400 hover:text-zinc-200'
            }`}
          >
            Performance & Token Metrics
          </button>
          <button
            onClick={() => setActiveTab('raw')}
            className={`py-2.5 border-b-2 transition ${
              activeTab === 'raw'
                ? 'border-indigo-500 text-indigo-400'
                : 'border-transparent text-zinc-400 hover:text-zinc-200'
            }`}
          >
            Raw JSON Payload
          </button>
        </div>

        {/* Modal Body */}
        <div className="flex-1 p-6 overflow-y-auto">
          {activeTab === 'output' && (
            <div className="whitespace-pre-wrap font-mono text-xs text-zinc-200 leading-relaxed bg-[#0b0d13] p-4 rounded-xl border border-zinc-800/80">
              {output}
            </div>
          )}

          {activeTab === 'metrics' && (
            <div className="grid grid-cols-3 gap-4">
              <div className="p-4 rounded-xl bg-[#0b0d13] border border-zinc-800 space-y-1">
                <span className="flex items-center space-x-1.5 text-xs text-zinc-500 font-mono">
                  <Clock className="w-3.5 h-3.5 text-indigo-400" />
                  <span>Execution Duration</span>
                </span>
                <p className="text-xl font-bold font-mono text-zinc-100">
                  {execution?.duration_ms ? `${(execution.duration_ms / 1000).toFixed(2)}s` : '0.00s'}
                </p>
                <p className="text-[11px] text-zinc-500 font-mono">
                  {execution?.duration_ms ? `${Math.round(execution.duration_ms)} milliseconds` : '-'}
                </p>
              </div>

              <div className="p-4 rounded-xl bg-[#0b0d13] border border-zinc-800 space-y-1">
                <span className="flex items-center space-x-1.5 text-xs text-zinc-500 font-mono">
                  <Cpu className="w-3.5 h-3.5 text-purple-400" />
                  <span>Tokens Consumption</span>
                </span>
                <p className="text-xl font-bold font-mono text-zinc-100">
                  {execution?.output_tokens || 0} tokens
                </p>
                <p className="text-[11px] text-zinc-500 font-mono">
                  Input: {execution?.input_tokens || 0} | Output: {execution?.output_tokens || 0}
                </p>
              </div>

              <div className="p-4 rounded-xl bg-[#0b0d13] border border-zinc-800 space-y-1">
                <span className="flex items-center space-x-1.5 text-xs text-zinc-500 font-mono">
                  <Coins className="w-3.5 h-3.5 text-emerald-400" />
                  <span>Estimated Cost</span>
                </span>
                <p className="text-xl font-bold font-mono text-zinc-100">
                  ${(execution?.estimated_cost || 0).toFixed(5)}
                </p>
                <p className="text-[11px] text-zinc-500 font-mono">Based on standard provider rates</p>
              </div>
            </div>
          )}

          {activeTab === 'raw' && (
            <pre className="p-4 rounded-xl bg-[#0b0d13] border border-zinc-800 text-xs font-mono text-emerald-400 overflow-x-auto">
              {JSON.stringify({ target, execution }, null, 2)}
            </pre>
          )}
        </div>
      </div>
    </div>
  );
};
