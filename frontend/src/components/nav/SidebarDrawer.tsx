import React, { useState, useEffect } from 'react';
import { X, Plus, History, Settings, Search, Trash2, BarChart3 } from 'lucide-react';
import { Session, ProviderStatus } from '../../types';
import { api } from '../../services/api';

interface SidebarDrawerProps {
  isOpen: boolean;
  onClose: () => void;
  onNewSession: () => void;
  onSelectSession: (session: Session) => void;
  onOpenComparison: () => void;
  onOpenBenchmark?: () => void;
  onOpenSettings?: () => void;
  hasCompletedSession: boolean;
  providers?: ProviderStatus[];
  onRefreshProviders?: () => void;
}

export const SidebarDrawer: React.FC<SidebarDrawerProps> = ({
  isOpen,
  onClose,
  onNewSession,
  onSelectSession,
  onOpenComparison,
  onOpenBenchmark,
  onOpenSettings,
  hasCompletedSession,
}) => {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [searchQuery, setSearchQuery] = useState('');
  const [loadingHistory, setLoadingHistory] = useState(false);

  useEffect(() => {
    if (isOpen) {
      loadHistory();
    }
  }, [isOpen]);

  const loadHistory = async () => {
    try {
      setLoadingHistory(true);
      const list = await api.listHistory();
      setSessions(list);
    } catch (e) {
      console.error(e);
    } finally {
      setLoadingHistory(false);
    }
  };

  const handleDeleteSession = async (id: string, e: React.MouseEvent) => {
    e.stopPropagation();
    if (confirm('Delete this session?')) {
      await api.deleteHistory(id);
      setSessions((prev) => prev.filter((s) => s.id !== id));
    }
  };

  const filteredSessions = sessions.filter((s) =>
    s.prompt?.toLowerCase().includes(searchQuery.toLowerCase())
  );

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-50 flex">
      <div className="fixed inset-0 bg-black/60 backdrop-blur-sm" onClick={onClose} />

      <aside className="relative z-10 flex h-full w-80 flex-col border-r border-zinc-800 bg-zinc-950 text-zinc-100 shadow-2xl">
        {/* Header */}
        <div className="flex items-center justify-between border-b border-zinc-800/80 px-5 py-4">
          <span className="text-sm font-semibold tracking-wide text-zinc-100">JUDGE</span>
          <button
            onClick={onClose}
            className="rounded-lg p-1.5 text-zinc-400 hover:bg-zinc-900 hover:text-zinc-100"
            aria-label="Close"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {/* Primary Actions */}
        <div className="space-y-2.5 p-5">
          <button
            onClick={() => {
              onNewSession();
              onClose();
            }}
            className="flex w-full items-center justify-center gap-2 rounded-lg bg-zinc-100 px-4 py-2.5 text-sm font-medium text-zinc-900 hover:bg-zinc-200 transition-colors"
          >
            <Plus className="h-4 w-4" />
            New Session
          </button>

          {onOpenBenchmark && (
            <button
              onClick={() => {
                onClose();
                onOpenBenchmark();
              }}
              className="flex w-full items-center justify-center gap-2 rounded-lg border border-zinc-800 bg-zinc-900/70 px-4 py-2.5 text-sm font-medium text-zinc-200 hover:bg-zinc-900 transition-colors"
            >
              <BarChart3 className="h-4 w-4 text-amber-400" />
              Run Benchmark
            </button>
          )}

          {hasCompletedSession && (
            <button
              onClick={() => {
                onClose();
                onOpenComparison();
              }}
              className="flex w-full items-center justify-center gap-2 rounded-lg border border-zinc-800 bg-zinc-900/40 px-4 py-2 text-sm text-zinc-300 hover:bg-zinc-900 transition-colors"
            >
              Compare Results
            </button>
          )}
        </div>

        {/* History Search */}
        <div className="px-5 pb-3">
          <div className="relative">
            <Search className="absolute left-3 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-zinc-500" />
            <input
              type="text"
              value={searchQuery}
              onChange={(e) => setSearchQuery(e.target.value)}
              placeholder="Search sessions..."
              className="w-full rounded-lg border border-zinc-800 bg-zinc-900/60 py-2 pl-9 pr-3 text-xs text-zinc-200 placeholder-zinc-500 outline-none focus:border-zinc-700"
            />
          </div>
        </div>

        {/* Sessions List */}
        <div className="flex-1 overflow-y-auto px-5 py-2 space-y-2">
          <div className="flex items-center gap-1.5 text-[11px] font-medium uppercase tracking-wider text-zinc-500 pb-1">
            <History className="h-3.5 w-3.5" />
            <span>History</span>
          </div>

          {loadingHistory ? (
            <p className="py-6 text-center text-xs text-zinc-500">Loading...</p>
          ) : filteredSessions.length === 0 ? (
            <p className="py-6 text-center text-xs text-zinc-500">No sessions yet.</p>
          ) : (
            filteredSessions.map((s) => (
              <div
                key={s.id}
                onClick={() => {
                  onSelectSession(s);
                  onClose();
                }}
                className="group flex cursor-pointer items-center justify-between rounded-lg border border-transparent px-3 py-2.5 hover:border-zinc-800 hover:bg-zinc-900/60 transition-colors"
              >
                <span className="truncate text-xs text-zinc-300">{s.prompt || 'Untitled'}</span>
                <button
                  onClick={(e) => handleDeleteSession(s.id, e)}
                  className="opacity-0 group-hover:opacity-100 rounded p-1 text-zinc-500 hover:text-rose-400"
                  aria-label="Delete session"
                >
                  <Trash2 className="h-3.5 w-3.5" />
                </button>
              </div>
            ))
          )}
        </div>

        {/* Footer Settings Button */}
        <div className="border-t border-zinc-800/80 p-5">
          <button
            onClick={() => {
              onClose();
              onOpenSettings?.();
            }}
            className="flex w-full items-center gap-2.5 rounded-lg border border-zinc-800 bg-zinc-900/60 px-4 py-2.5 text-sm font-medium text-zinc-200 hover:bg-zinc-900 transition-colors"
          >
            <Settings className="h-4 w-4 text-zinc-400" />
            Settings
          </button>
        </div>
      </aside>
    </div>
  );
};
