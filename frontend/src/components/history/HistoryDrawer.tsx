import React, { useState, useEffect } from 'react';
import { X, Search, Clock, Trash2, Layers } from 'lucide-react';
import { Session } from '../../types';
import { api } from '../../services/api';

interface HistoryDrawerProps {
  onSelectSession: (session: Session) => void;
  onClose: () => void;
}

export const HistoryDrawer: React.FC<HistoryDrawerProps> = ({ onSelectSession, onClose }) => {
  const [sessions, setSessions] = useState<Session[]>([]);
  const [loading, setLoading] = useState(true);
  const [searchQuery, setSearchQuery] = useState('');

  useEffect(() => {
    loadHistory();
  }, []);

  const loadHistory = async () => {
    try {
      setLoading(true);
      const data = await api.listHistory();
      setSessions(data);
    } catch (e) {
      console.error(e);
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = async (sessionId: string, e: React.MouseEvent) => {
    e.stopPropagation();
    if (confirm('Delete this evaluation session?')) {
      await api.deleteHistory(sessionId);
      setSessions((prev) => prev.filter((s) => s.id !== sessionId));
    }
  };

  const filtered = sessions.filter(
    (s) =>
      s.prompt.toLowerCase().includes(searchQuery.toLowerCase()) ||
      s.title.toLowerCase().includes(searchQuery.toLowerCase())
  );

  return (
    <div className="fixed inset-y-0 right-0 z-50 w-96 bg-[#121520] border-l border-zinc-800 shadow-2xl flex flex-col select-none">
      {/* Header */}
      <div className="p-4 border-b border-zinc-800 flex items-center justify-between bg-[#151926]">
        <div className="flex items-center space-x-2">
          <Clock className="w-4 h-4 text-indigo-400" />
          <h2 className="text-sm font-bold text-zinc-100">Session History</h2>
        </div>
        <button
          onClick={onClose}
          className="p-1 rounded text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 transition"
        >
          <X className="w-4 h-4" />
        </button>
      </div>

      {/* Search Input */}
      <div className="p-3 border-b border-zinc-800/80 bg-[#0e111a]">
        <div className="relative">
          <Search className="w-3.5 h-3.5 absolute left-3 top-2.5 text-zinc-500" />
          <input
            type="text"
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            placeholder="Search past prompts or titles..."
            className="w-full bg-[#141824] border border-zinc-800 rounded-lg pl-9 pr-3 py-1.5 text-xs text-zinc-200 placeholder-zinc-500 focus:outline-none focus:border-indigo-500"
          />
        </div>
      </div>

      {/* Session List */}
      <div className="flex-1 overflow-y-auto p-3 space-y-2">
        {loading ? (
          <div className="text-center py-10 text-xs text-zinc-500 font-mono">
            Loading session history...
          </div>
        ) : filtered.length === 0 ? (
          <div className="text-center py-12 text-xs text-zinc-500">
            No evaluation sessions found.
          </div>
        ) : (
          filtered.map((s) => (
            <div
              key={s.id}
              onClick={() => {
                onSelectSession(s);
                onClose();
              }}
              className="p-3 rounded-xl bg-[#141824] hover:bg-[#181d2c] border border-zinc-800/80 transition cursor-pointer group space-y-1.5"
            >
              <div className="flex items-center justify-between">
                <span className="text-[11px] font-mono text-indigo-400 font-semibold truncate max-w-[200px]">
                  {s.title}
                </span>
                <button
                  onClick={(e) => handleDelete(s.id, e)}
                  className="opacity-0 group-hover:opacity-100 p-1 text-zinc-500 hover:text-red-400 transition"
                  title="Delete session"
                >
                  <Trash2 className="w-3.5 h-3.5" />
                </button>
              </div>

              <p className="text-xs text-zinc-300 font-sans line-clamp-2 leading-relaxed">
                {s.prompt}
              </p>

              <div className="flex items-center justify-between text-[10px] font-mono text-zinc-500 pt-1 border-t border-zinc-800/50">
                <span className="flex items-center space-x-1">
                  <Layers className="w-3 h-3 text-zinc-600" />
                  <span>{s.executions.length} models</span>
                </span>
                <span>{new Date(s.created_at).toLocaleDateString()}</span>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
};
