import React, { useState, useEffect } from 'react';
import { 
  X, Plus, History, Key, BarChart3, Search, Trash2, 
  RefreshCw, Eye, EyeOff, ShieldCheck, Scale 
} from 'lucide-react';
import { Session, ProviderStatus } from '../../types';
import { api } from '../../services/api';

interface SidebarDrawerProps {
  isOpen: boolean;
  onClose: () => void;
  onNewSession: () => void;
  onSelectSession: (session: Session) => void;
  onOpenComparison: () => void;
  hasCompletedSession: boolean;
  providers: ProviderStatus[];
  onRefreshProviders: () => void;
}

export const SidebarDrawer: React.FC<SidebarDrawerProps> = ({
  isOpen,
  onClose,
  onNewSession,
  onSelectSession,
  onOpenComparison,
  hasCompletedSession,
  providers,
  onRefreshProviders,
}) => {
  const [activeTab, setActiveTab] = useState<'history' | 'providers'>('history');
  const [sessions, setSessions] = useState<Session[]>([]);
  const [searchQuery, setSearchQuery] = useState('');
  const [loadingHistory, setLoadingHistory] = useState(false);

  // Provider config state
  const [selectedProvider, setSelectedProvider] = useState<string>(providers[0]?.provider_id || 'openai');
  const [apiKey, setApiKey] = useState('');
  const [baseUrl, setBaseUrl] = useState('');
  const [showKey, setShowKey] = useState(false);
  const [savingKey, setSavingKey] = useState(false);
  const [testingKey, setTestingKey] = useState(false);
  const [testResult, setTestResult] = useState<{ connected: boolean; error?: string } | null>(null);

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
    if (confirm('Delete session?')) {
      await api.deleteHistory(id);
      setSessions((prev) => prev.filter((s) => s.id !== id));
    }
  };

  const handleSaveKey = async () => {
    if (!apiKey.trim()) return;
    try {
      setSavingKey(true);
      await api.saveProviderKey(selectedProvider, apiKey, baseUrl || undefined);
      setApiKey('');
      onRefreshProviders();
      setTestResult({ connected: true });
    } catch (err: any) {
      alert(err.message || 'Failed to save key');
    } finally {
      setSavingKey(false);
    }
  };

  const handleTestKey = async () => {
    try {
      setTestingKey(true);
      setTestResult(null);
      const res = await api.testProvider(selectedProvider, apiKey || undefined, baseUrl || undefined);
      setTestResult({ connected: res.connected });
    } catch (err: any) {
      setTestResult({ connected: false, error: err.message || 'Connection failed' });
    } finally {
      setTestingKey(false);
    }
  };

  if (!isOpen) return null;

  const filteredSessions = sessions.filter(
    (s) =>
      s.prompt.toLowerCase().includes(searchQuery.toLowerCase()) ||
      s.title.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const currentProviderInfo = providers.find((p) => p.provider_id === selectedProvider);

  return (
    <div className="fixed inset-0 z-50 flex select-none">
      {/* Backdrop */}
      <div 
        onClick={onClose}
        className="fixed inset-0 bg-black/60 backdrop-blur-xs transition-opacity" 
      />

      {/* Drawer Container */}
      <div className="relative w-84 sm:w-96 bg-[#0c0e14] border-r border-zinc-800/80 h-full flex flex-col shadow-2xl z-10">
        {/* Drawer Header */}
        <div className="p-4 border-b border-zinc-800/80 flex items-center justify-between">
          <div className="flex items-center space-x-2.5">
            <div className="w-6 h-6 rounded bg-indigo-600/20 border border-indigo-500/30 flex items-center justify-center text-indigo-400">
              <Scale className="w-3.5 h-3.5" />
            </div>
            <span className="font-bold text-sm tracking-tight text-zinc-100 font-mono">
              JUDGE
            </span>
            <span className="text-[10px] px-1 py-0.2 rounded bg-zinc-800 text-zinc-400 font-mono">
              v1.0
            </span>
          </div>

          <button
            onClick={onClose}
            className="p-1 rounded-md text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 transition"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Quick Action: New Session & Compare */}
        <div className="p-3 border-b border-zinc-800/60 space-y-2">
          <button
            onClick={() => {
              onNewSession();
              onClose();
            }}
            className="w-full flex items-center justify-center space-x-2 py-2 rounded-lg bg-indigo-600/90 hover:bg-indigo-500 text-white text-xs font-semibold shadow-sm transition"
          >
            <Plus className="w-3.5 h-3.5" />
            <span>New Evaluation</span>
          </button>

          {hasCompletedSession && (
            <button
              onClick={() => {
                onOpenComparison();
                onClose();
              }}
              className="w-full flex items-center justify-center space-x-2 py-1.5 rounded-lg bg-zinc-800/80 hover:bg-zinc-700/80 text-indigo-300 text-xs font-medium border border-zinc-700/60 transition"
            >
              <BarChart3 className="w-3.5 h-3.5" />
              <span>Compare & Evaluate Results</span>
            </button>
          )}
        </div>

        {/* Navigation Tabs */}
        <div className="flex border-b border-zinc-800 text-xs font-medium text-zinc-400">
          <button
            onClick={() => setActiveTab('history')}
            className={`flex-1 py-2 flex items-center justify-center space-x-1.5 border-b-2 transition ${
              activeTab === 'history'
                ? 'border-indigo-500 text-zinc-100'
                : 'border-transparent hover:text-zinc-300'
            }`}
          >
            <History className="w-3.5 h-3.5" />
            <span>Past Sessions</span>
          </button>

          <button
            onClick={() => setActiveTab('providers')}
            className={`flex-1 py-2 flex items-center justify-center space-x-1.5 border-b-2 transition ${
              activeTab === 'providers'
                ? 'border-indigo-500 text-zinc-100'
                : 'border-transparent hover:text-zinc-300'
            }`}
          >
            <Key className="w-3.5 h-3.5" />
            <span>API Providers</span>
          </button>
        </div>

        {/* Drawer Content */}
        <div className="flex-1 overflow-y-auto p-3">
          {activeTab === 'history' ? (
            <div className="space-y-2">
              <div className="relative mb-2">
                <Search className="w-3.5 h-3.5 absolute left-2.5 top-2.5 text-zinc-500" />
                <input
                  type="text"
                  value={searchQuery}
                  onChange={(e) => setSearchQuery(e.target.value)}
                  placeholder="Search past prompts..."
                  className="w-full bg-[#121520] border border-zinc-800 rounded-lg pl-8 pr-3 py-1.5 text-xs text-zinc-200 placeholder-zinc-500 focus:outline-none focus:border-indigo-500"
                />
              </div>

              {loadingHistory ? (
                <div className="text-center py-8 text-xs text-zinc-500 font-mono">
                  Loading history...
                </div>
              ) : filteredSessions.length === 0 ? (
                <div className="text-center py-8 text-xs text-zinc-500">
                  No sessions found.
                </div>
              ) : (
                filteredSessions.map((s) => (
                  <div
                    key={s.id}
                    onClick={() => {
                      onSelectSession(s);
                      onClose();
                    }}
                    className="p-2.5 rounded-lg bg-[#121520] hover:bg-[#181d2c] border border-zinc-800/80 transition cursor-pointer group space-y-1"
                  >
                    <div className="flex items-center justify-between">
                      <span className="text-[11px] font-semibold text-zinc-200 truncate max-w-[190px]">
                        {s.title}
                      </span>
                      <button
                        onClick={(e) => handleDeleteSession(s.id, e)}
                        className="opacity-0 group-hover:opacity-100 p-0.5 text-zinc-500 hover:text-red-400 transition"
                      >
                        <Trash2 className="w-3 h-3" />
                      </button>
                    </div>
                    <p className="text-[11px] text-zinc-400 line-clamp-1">
                      {s.prompt}
                    </p>
                    <div className="text-[10px] font-mono text-zinc-500 pt-1 flex justify-between">
                      <span>{s.executions.length} models</span>
                      <span>{new Date(s.created_at).toLocaleDateString()}</span>
                    </div>
                  </div>
                ))
              )}
            </div>
          ) : (
            <div className="space-y-4 text-xs">
              <div>
                <label className="text-[11px] font-medium text-zinc-400 block mb-1">
                  Select Provider
                </label>
                <div className="grid grid-cols-2 gap-1.5">
                  {providers.map((p) => (
                    <button
                      key={p.provider_id}
                      onClick={() => {
                        setSelectedProvider(p.provider_id);
                        setTestResult(null);
                      }}
                      className={`px-2.5 py-1.5 rounded-md text-left truncate border transition ${
                        selectedProvider === p.provider_id
                          ? 'bg-indigo-600/20 border-indigo-500/50 text-indigo-200 font-semibold'
                          : 'bg-[#121520] border-zinc-800 text-zinc-400 hover:text-zinc-200'
                      }`}
                    >
                      {p.display_name}
                    </button>
                  ))}
                </div>
              </div>

              {currentProviderInfo?.has_key && (
                <div className="flex items-center space-x-1.5 text-emerald-400 text-[11px] font-mono bg-emerald-950/20 border border-emerald-800/40 p-2 rounded-md">
                  <ShieldCheck className="w-3.5 h-3.5 shrink-0" />
                  <span>Key is securely encrypted and active.</span>
                </div>
              )}

              {selectedProvider !== 'mock' && (
                <div className="space-y-1.5">
                  <label className="text-[11px] font-medium text-zinc-400 block">
                    API Key
                  </label>
                  <div className="relative">
                    <input
                      type={showKey ? 'text' : 'password'}
                      value={apiKey}
                      onChange={(e) => setApiKey(e.target.value)}
                      placeholder="sk-..."
                      className="w-full bg-[#121520] border border-zinc-800 rounded-lg px-2.5 py-1.5 text-xs font-mono text-zinc-100 focus:outline-none focus:border-indigo-500 pr-8"
                    />
                    <button
                      type="button"
                      onClick={() => setShowKey(!showKey)}
                      className="absolute right-2 top-2 text-zinc-500 hover:text-zinc-300"
                    >
                      {showKey ? <EyeOff className="w-3.5 h-3.5" /> : <Eye className="w-3.5 h-3.5" />}
                    </button>
                  </div>
                </div>
              )}

              {(selectedProvider === 'custom' || selectedProvider === 'openrouter') && (
                <div className="space-y-1.5">
                  <label className="text-[11px] font-medium text-zinc-400 block">
                    Custom Base URL
                  </label>
                  <input
                    type="text"
                    value={baseUrl}
                    onChange={(e) => setBaseUrl(e.target.value)}
                    placeholder={selectedProvider === 'custom' ? 'http://localhost:11434/v1' : 'https://openrouter.ai/api/v1'}
                    className="w-full bg-[#121520] border border-zinc-800 rounded-lg px-2.5 py-1.5 text-xs font-mono text-zinc-100 focus:outline-none focus:border-indigo-500"
                  />
                </div>
              )}

              {testResult && (
                <div className={`p-2 rounded text-[11px] font-mono border ${
                  testResult.connected 
                    ? 'bg-emerald-950/30 border-emerald-800 text-emerald-300'
                    : 'bg-red-950/30 border-red-800 text-red-300'
                }`}>
                  {testResult.connected ? '✓ Connection verified' : `✗ ${testResult.error || 'Failed'}`}
                </div>
              )}

              <div className="pt-2 flex items-center justify-between">
                <button
                  type="button"
                  onClick={handleTestKey}
                  disabled={testingKey}
                  className="px-2.5 py-1 rounded bg-zinc-800 hover:bg-zinc-700 text-zinc-300 text-xs transition"
                >
                  <RefreshCw className={`w-3 h-3 inline mr-1 ${testingKey ? 'animate-spin' : ''}`} />
                  <span>Test</span>
                </button>

                {selectedProvider !== 'mock' && (
                  <button
                    type="button"
                    onClick={handleSaveKey}
                    disabled={savingKey || !apiKey.trim()}
                    className="px-3 py-1 rounded bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-medium transition disabled:opacity-50"
                  >
                    {savingKey ? 'Saving...' : 'Save Key'}
                  </button>
                )}
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
