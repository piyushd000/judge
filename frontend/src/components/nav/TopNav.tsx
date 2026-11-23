import React from 'react';
import { Scale, Plus, History, Key, Settings, BarChart3, Loader2 } from 'lucide-react';

interface TopNavProps {
  onNewSession: () => void;
  onOpenHistory: () => void;
  onOpenProviders: () => void;
  onOpenComparison: () => void;
  onOpenSettings: () => void;
  activeExecutionsCount: number;
  totalExecutionsCount: number;
  hasCompletedSession: boolean;
}

export const TopNav: React.FC<TopNavProps> = ({
  onNewSession,
  onOpenHistory,
  onOpenProviders,
  onOpenComparison,
  onOpenSettings,
  activeExecutionsCount,
  totalExecutionsCount,
  hasCompletedSession,
}) => {
  const isRunning = activeExecutionsCount > 0;

  return (
    <header className="h-14 border-b border-zinc-800/80 bg-[#10131b] px-4 flex items-center justify-between select-none">
      {/* Brand & Identity */}
      <div className="flex items-center space-x-3">
        <div className="w-8 h-8 rounded-lg bg-indigo-600/20 border border-indigo-500/40 flex items-center justify-center text-indigo-400">
          <Scale className="w-4 h-4" />
        </div>
        <div>
          <span className="font-bold tracking-tight text-zinc-100 text-sm">JUDGE</span>
          <span className="ml-2 text-xs px-1.5 py-0.5 rounded bg-zinc-800 text-zinc-400 border border-zinc-700/50 font-mono">
            v1.0
          </span>
        </div>
      </div>

      {/* Center Execution Status Indicator */}
      <div className="flex items-center space-x-2">
        {isRunning ? (
          <div className="flex items-center space-x-2 px-3 py-1 rounded-full bg-indigo-950/60 border border-indigo-500/30 text-indigo-300 text-xs font-mono">
            <Loader2 className="w-3.5 h-3.5 animate-spin text-indigo-400" />
            <span>
              Evaluating ({activeExecutionsCount}/{totalExecutionsCount} Running)
            </span>
          </div>
        ) : hasCompletedSession ? (
          <div className="flex items-center space-x-2 px-3 py-1 rounded-full bg-emerald-950/60 border border-emerald-500/30 text-emerald-300 text-xs font-mono">
            <span className="w-2 h-2 rounded-full bg-emerald-400"></span>
            <span>Evaluation Complete</span>
          </div>
        ) : (
          <div className="flex items-center space-x-1.5 text-zinc-400 text-xs font-mono">
            <span className="w-1.5 h-1.5 rounded-full bg-zinc-600"></span>
            <span>Ready for task</span>
          </div>
        )}
      </div>

      {/* Action Buttons */}
      <div className="flex items-center space-x-2">
        <button
          onClick={onNewSession}
          className="flex items-center space-x-1.5 px-3 py-1.5 rounded-md bg-zinc-800/90 hover:bg-zinc-700/90 text-zinc-200 text-xs font-medium border border-zinc-700/60 transition"
          title="Start a fresh evaluation session"
        >
          <Plus className="w-3.5 h-3.5" />
          <span>New Session</span>
        </button>

        <button
          onClick={onOpenComparison}
          disabled={!hasCompletedSession}
          className={`flex items-center space-x-1.5 px-3 py-1.5 rounded-md text-xs font-medium border transition ${
            hasCompletedSession
              ? 'bg-indigo-600/20 hover:bg-indigo-600/30 text-indigo-200 border-indigo-500/40 cursor-pointer'
              : 'bg-zinc-900/50 text-zinc-600 border-zinc-800/50 cursor-not-allowed'
          }`}
          title="Compare completed model outputs"
        >
          <BarChart3 className="w-3.5 h-3.5" />
          <span>Compare</span>
        </button>

        <button
          onClick={onOpenHistory}
          className="p-1.5 rounded-md text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800 transition border border-transparent hover:border-zinc-700"
          title="Session History"
        >
          <History className="w-4 h-4" />
        </button>

        <button
          onClick={onOpenProviders}
          className="p-1.5 rounded-md text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800 transition border border-transparent hover:border-zinc-700"
          title="Configure API Providers & Keys"
        >
          <Key className="w-4 h-4" />
        </button>

        <button
          onClick={onOpenSettings}
          className="p-1.5 rounded-md text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800 transition border border-transparent hover:border-zinc-700"
          title="Application Settings"
        >
          <Settings className="w-4 h-4" />
        </button>
      </div>
    </header>
  );
};
