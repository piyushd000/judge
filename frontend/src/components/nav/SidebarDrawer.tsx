import React, { useState, useEffect } from 'react';
import { 
  X, Plus, History, Settings, Search, Trash2, 
  RefreshCw, Eye, EyeOff, ShieldCheck, Sliders, Server, KeyRound, Check, Zap,
  BarChart3
} from 'lucide-react';
import { Session, ProviderStatus } from '../../types';
import { api } from '../../services/api';

interface SidebarDrawerProps {
  isOpen: boolean;
  onClose: () => void;
  onNewSession: () => void;
  onSelectSession: (session: Session) => void;
  onOpenComparison: () => void;
  onOpenBenchmark?: () => void;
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
  onOpenBenchmark,
  hasCompletedSession,
  providers,
  onRefreshProviders,
}) => {
  const [activeTab, setActiveTab] = useState<'sessions' | 'settings'>('sessions');
  const [sessions, setSessions] = useState<Session[]>([]);
  const [searchQuery, setSearchQuery] = useState('');
  const [loadingHistory, setLoadingHistory] = useState(false);

  // Selected Provider Settings State
  const [selectedProviderId, setSelectedProviderId] = useState<string>(providers[0]?.provider_id || 'openai');
  const [apiKey, setApiKey] = useState('');
  const [baseUrl, setBaseUrl] = useState('');
  const [temperature, setTemperature] = useState<number>(0.7);
  const [maxTokens, setMaxTokens] = useState<number>(4096);
  const [organizationId, setOrganizationId] = useState('');
  const [showKey, setShowKey] = useState(false);
  const [savingKey, setSavingKey] = useState(false);
  const [testingKey, setTestingKey] = useState(false);
  const [saveSuccess, setSaveSuccess] = useState(false);
  const [testResult, setTestResult] = useState<{ connected: boolean; latencyMs?: number; models?: string[]; error?: string } | null>(null);

  const currentProvider = providers.find((p) => p.provider_id === selectedProviderId);

  // Sync state when provider selection changes
  useEffect(() => {
    if (currentProvider) {
      setBaseUrl(currentProvider.base_url || '');
      setTemperature(currentProvider.temperature ?? 0.7);
      setMaxTokens(currentProvider.max_tokens ?? 4096);
      setOrganizationId(currentProvider.organization_id || '');
      setApiKey('');
      setTestResult(null);
      setSaveSuccess(false);
    }
  }, [selectedProviderId, currentProvider]);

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
    if (confirm('Delete this evaluation session?')) {
      await api.deleteHistory(id);
      setSessions((prev) => prev.filter((s) => s.id !== id));
    }
  };

  const handleSaveSettings = async () => {
    try {
      setSavingKey(true);
      await api.saveProviderKey(selectedProviderId, apiKey, {
        base_url: baseUrl || undefined,
        temperature,
        max_tokens: maxTokens,
        organization_id: organizationId || undefined,
      });
      setApiKey('');
      setSaveSuccess(true);
      setTimeout(() => setSaveSuccess(false), 2500);
      onRefreshProviders();
    } catch (err: any) {
      alert(err.message || 'Failed to save settings');
    } finally {
      setSavingKey(false);
    }
  };

  const handleTestConnection = async () => {
    try {
      setTestingKey(true);
      setTestResult(null);
      const start = performance.now();
      const res = await api.testProvider(selectedProviderId, apiKey || undefined, baseUrl || undefined);
      const latencyMs = Math.round(performance.now() - start);
      setTestResult({ connected: res.connected, latencyMs, models: res.models });
    } catch (err: any) {
      setTestResult({ connected: false, error: err.message || 'Connection test failed' });
    } finally {
      setTestingKey(false);
    }
  };

  const handleRemoveKey = async () => {
    if (confirm(`Remove credentials for ${currentProvider?.display_name}?`)) {
      await api.removeProviderKey(selectedProviderId);
      setApiKey('');
      setTestResult(null);
      onRefreshProviders();
    }
  };

  if (!isOpen) return null;

  const filteredSessions = sessions.filter(
    (s) =>
      s.prompt.toLowerCase().includes(searchQuery.toLowerCase()) ||
      s.title.toLowerCase().includes(searchQuery.toLowerCase())
  );

  return (
    <div className="fixed inset-0 z-50 flex select-none">
      {/* Dim Backdrop */}
      <div 
        onClick={onClose}
        className="fixed inset-0 bg-black/60 backdrop-blur-xs transition-opacity" 
      />

      {/* Minimalist Slider Container */}
      <div className="relative w-84 sm:w-96 bg-[#08090d] border-r border-zinc-800/70 h-full flex flex-col shadow-2xl z-10 font-sans">
        {/* Top Header */}
        <div className="px-5 py-3.5 border-b border-zinc-800/60 flex items-center justify-between">
          <div className="flex items-center space-x-2">
            <span className="font-mono font-bold text-xs tracking-wider text-zinc-200">
              JUDGE
            </span>
            <span className="text-[10px] font-mono text-zinc-500">/ HARNESS</span>
          </div>

          <button
            onClick={onClose}
            className="p-1 rounded text-zinc-500 hover:text-zinc-200 hover:bg-zinc-800 transition"
          >
            <X className="w-3.5 h-3.5" />
          </button>
        </div>

        {/* Minimal Action: New Evaluation & Benchmark */}
        <div className="p-3 border-b border-zinc-800/50 space-y-2">
          <button
            onClick={() => {
              onNewSession();
              onClose();
            }}
            className="w-full flex items-center justify-center space-x-1.5 py-1.5 rounded-md border border-zinc-700/60 hover:border-zinc-500 bg-zinc-900/60 hover:bg-zinc-800 text-zinc-200 text-xs font-mono transition"
          >
            <Plus className="w-3 h-3 text-zinc-400" />
            <span>New Evaluation</span>
          </button>
          {onOpenBenchmark && (
            <button
              onClick={() => {
                onClose();
                onOpenBenchmark();
              }}
              className="w-full flex items-center justify-center space-x-1.5 py-1.5 rounded-md border border-indigo-700/60 hover:border-indigo-500 bg-indigo-950/40 hover:bg-indigo-900/50 text-indigo-200 text-xs font-mono transition"
            >
              <Zap className="w-3 h-3 text-indigo-400 fill-current" />
              <span>Run Benchmark Suite</span>
            </button>
          )}
          {onOpenComparison && hasCompletedSession && (
            <button
              onClick={() => {
                onClose();
                onOpenComparison();
              }}
              className="w-full flex items-center justify-center space-x-1.5 py-1.5 rounded-md border border-emerald-700/60 hover:border-emerald-500 bg-emerald-950/30 hover:bg-emerald-900/40 text-emerald-200 text-xs font-mono transition"
            >
              <BarChart3 className="w-3 h-3 text-emerald-400" />
              <span>Compare Outputs</span>
            </button>
          )}
        </div>

        {/* Navigation Tabs */}
        <div className="flex border-b border-zinc-800/60 text-xs font-mono">
          <button
            onClick={() => setActiveTab('sessions')}
            className={`flex-1 py-2 flex items-center justify-center space-x-1.5 border-b-2 transition ${
              activeTab === 'sessions'
                ? 'border-zinc-200 text-zinc-100 font-semibold'
                : 'border-transparent text-zinc-500 hover:text-zinc-300'
            }`}
          >
            <History className="w-3.5 h-3.5" />
            <span>Sessions</span>
          </button>

          <button
            onClick={() => setActiveTab('settings')}
            className={`flex-1 py-2 flex items-center justify-center space-x-1.5 border-b-2 transition ${
              activeTab === 'settings'
                ? 'border-zinc-200 text-zinc-100 font-semibold'
                : 'border-transparent text-zinc-500 hover:text-zinc-300'
            }`}
          >
            <Settings className="w-3.5 h-3.5" />
            <span>Settings</span>
          </button>
        </div>

        {/* Tab 1: Sessions History */}
        {activeTab === 'sessions' && (
          <div className="flex-1 overflow-y-auto p-3 space-y-2">
            <div className="relative mb-1">
              <Search className="w-3.5 h-3.5 absolute left-2.5 top-2.5 text-zinc-600" />
              <input
                type="text"
                value={searchQuery}
                onChange={(e) => setSearchQuery(e.target.value)}
                placeholder="Search history..."
                className="w-full bg-[#0d0f15] border border-zinc-800/80 rounded-md pl-8 pr-3 py-1.5 text-xs text-zinc-200 placeholder-zinc-600 focus:outline-none focus:border-zinc-700 font-mono"
              />
            </div>

            {loadingHistory ? (
              <div className="text-center py-8 text-xs text-zinc-600 font-mono">
                Loading...
              </div>
            ) : filteredSessions.length === 0 ? (
              <div className="text-center py-8 text-xs text-zinc-600 font-mono">
                No past sessions.
              </div>
            ) : (
              filteredSessions.map((s) => (
                <div
                  key={s.id}
                  onClick={() => {
                    onSelectSession(s);
                    onClose();
                  }}
                  className="p-2.5 rounded-md hover:bg-zinc-900/80 border border-transparent hover:border-zinc-800 transition cursor-pointer group space-y-1"
                >
                  <div className="flex items-center justify-between">
                    <span className="text-xs text-zinc-300 font-medium truncate max-w-[200px]">
                      {s.title}
                    </span>
                    <button
                      onClick={(e) => handleDeleteSession(s.id, e)}
                      className="opacity-0 group-hover:opacity-100 p-0.5 text-zinc-500 hover:text-red-400 transition"
                    >
                      <Trash2 className="w-3 h-3" />
                    </button>
                  </div>
                  <p className="text-[11px] text-zinc-500 line-clamp-1 font-mono">
                    {s.prompt}
                  </p>
                  <div className="text-[10px] font-mono text-zinc-600 flex justify-between pt-0.5">
                    <span>{s.executions.length} models</span>
                    <span>{new Date(s.created_at).toLocaleDateString()}</span>
                  </div>
                </div>
              ))
            )}
          </div>
        )}

        {/* Tab 2: Proper API Provider Settings */}
        {activeTab === 'settings' && (
          <div className="flex-1 overflow-y-auto p-4 space-y-5 text-xs font-sans">
            {/* Provider Selector Pills */}
            <div className="space-y-1.5">
              <label className="text-[11px] font-mono font-medium text-zinc-400 uppercase tracking-wider block">
                Select Provider
              </label>
              <div className="grid grid-cols-2 gap-1.5">
                {providers.map((p) => (
                  <button
                    key={p.provider_id}
                    onClick={() => {
                      setSelectedProviderId(p.provider_id);
                      setTestResult(null);
                    }}
                    className={`px-2.5 py-1.5 rounded-md text-left text-xs font-mono transition border truncate ${
                      selectedProviderId === p.provider_id
                        ? 'bg-zinc-800 border-zinc-600 text-zinc-100 font-semibold'
                        : 'bg-[#0d0f15] border-zinc-800/80 text-zinc-400 hover:text-zinc-200'
                    }`}
                  >
                    <span>{p.display_name}</span>
                  </button>
                ))}
              </div>
            </div>

            {/* Provider Configuration Options */}
            <div className="space-y-4 pt-1">
              {/* Key Status Header */}
              <div className="flex items-center justify-between p-2 rounded bg-[#0d0f15] border border-zinc-800/80 text-[11px] font-mono">
                <div className="flex items-center space-x-1.5">
                  <ShieldCheck className={`w-3.5 h-3.5 ${currentProvider?.has_key ? 'text-emerald-400' : 'text-zinc-600'}`} />
                  <span className={currentProvider?.has_key ? 'text-zinc-200' : 'text-zinc-500'}>
                    {currentProvider?.has_key ? 'Encrypted key active' : 'No key configured'}
                  </span>
                </div>
                {currentProvider?.has_key && selectedProviderId !== 'mock' && (
                  <button
                    onClick={handleRemoveKey}
                    className="text-red-400 hover:text-red-300 text-[10px] underline"
                  >
                    Revoke
                  </button>
                )}
              </div>

              {/* 1. API Key Field */}
              {selectedProviderId !== 'mock' && (
                <div className="space-y-1">
                  <div className="flex items-center justify-between text-[11px] font-mono text-zinc-400">
                    <span className="flex items-center space-x-1">
                      <KeyRound className="w-3 h-3 text-zinc-500" />
                      <span>API Key</span>
                    </span>
                  </div>
                  <div className="relative">
                    <input
                      type={showKey ? 'text' : 'password'}
                      value={apiKey}
                      onChange={(e) => setApiKey(e.target.value)}
                      placeholder={currentProvider?.has_key ? '••••••••••••••••' : 'Enter API key...'}
                      className="w-full bg-[#0d0f15] border border-zinc-800 rounded px-2.5 py-1.5 text-xs font-mono text-zinc-100 placeholder-zinc-600 focus:outline-none focus:border-zinc-600 pr-8"
                    />
                    <button
                      type="button"
                      onClick={() => setShowKey(!showKey)}
                      className="absolute right-2 top-2 text-zinc-500 hover:text-zinc-300"
                    >
                      {showKey ? <EyeOff className="w-3 h-3" /> : <Eye className="w-3 h-3" />}
                    </button>
                  </div>
                </div>
              )}

              {/* 2. Custom Base URL / Endpoint Field */}
              <div className="space-y-1">
                <div className="flex items-center justify-between text-[11px] font-mono text-zinc-400">
                  <span className="flex items-center space-x-1">
                    <Server className="w-3 h-3 text-zinc-500" />
                    <span>Base URL / Endpoint</span>
                  </span>
                </div>
                <input
                  type="text"
                  value={baseUrl}
                  onChange={(e) => setBaseUrl(e.target.value)}
                  placeholder="https://api.openai.com/v1"
                  className="w-full bg-[#0d0f15] border border-zinc-800 rounded px-2.5 py-1.5 text-xs font-mono text-zinc-100 placeholder-zinc-600 focus:outline-none focus:border-zinc-600"
                />
                {/* Presets for local models */}
                <div className="flex items-center space-x-1.5 pt-0.5">
                  <span className="text-[10px] text-zinc-600 font-mono">Presets:</span>
                  <button
                    type="button"
                    onClick={() => setBaseUrl('http://localhost:11434/v1')}
                    className="text-[10px] font-mono text-zinc-400 hover:text-zinc-200 underline"
                  >
                    Ollama
                  </button>
                  <span className="text-zinc-700">•</span>
                  <button
                    type="button"
                    onClick={() => setBaseUrl('http://localhost:1234/v1')}
                    className="text-[10px] font-mono text-zinc-400 hover:text-zinc-200 underline"
                  >
                    LM Studio
                  </button>
                </div>
              </div>

              {/* 3. Temperature Setting */}
              <div className="space-y-1.5 pt-1">
                <div className="flex items-center justify-between text-[11px] font-mono text-zinc-400">
                  <span className="flex items-center space-x-1">
                    <Sliders className="w-3 h-3 text-zinc-500" />
                    <span>Temperature</span>
                  </span>
                  <span className="text-zinc-200">{temperature.toFixed(2)}</span>
                </div>
                <input
                  type="range"
                  min="0"
                  max="1"
                  step="0.05"
                  value={temperature}
                  onChange={(e) => setTemperature(parseFloat(e.target.value))}
                  className="w-full accent-zinc-300 bg-zinc-800 h-1 rounded cursor-pointer"
                />
                <div className="flex justify-between text-[9px] font-mono text-zinc-600">
                  <span>0.0 (Deterministic)</span>
                  <span>1.0 (Creative)</span>
                </div>
              </div>

              {/* 4. Max Tokens Setting */}
              <div className="space-y-1 pt-1">
                <label className="text-[11px] font-mono text-zinc-400 block">
                  Max Output Tokens
                </label>
                <div className="flex items-center space-x-1.5">
                  {[1024, 2048, 4096, 8192].map((tokens) => (
                    <button
                      key={tokens}
                      type="button"
                      onClick={() => setMaxTokens(tokens)}
                      className={`flex-1 py-1 rounded text-[11px] font-mono border transition ${
                        maxTokens === tokens
                          ? 'bg-zinc-800 border-zinc-600 text-zinc-100 font-semibold'
                          : 'bg-[#0d0f15] border-zinc-800 text-zinc-400 hover:text-zinc-200'
                      }`}
                    >
                      {tokens}
                    </button>
                  ))}
                </div>
              </div>

              {/* 5. Organization ID (Optional) */}
              {(selectedProviderId === 'openai' || selectedProviderId === 'anthropic') && (
                <div className="space-y-1 pt-1">
                  <label className="text-[11px] font-mono text-zinc-400 block">
                    Organization / Project ID (Optional)
                  </label>
                  <input
                    type="text"
                    value={organizationId}
                    onChange={(e) => setOrganizationId(e.target.value)}
                    placeholder="org-..."
                    className="w-full bg-[#0d0f15] border border-zinc-800 rounded px-2.5 py-1.5 text-xs font-mono text-zinc-100 placeholder-zinc-600 focus:outline-none focus:border-zinc-600"
                  />
                </div>
              )}

              {/* Connection Verification Feedback */}
              {testResult && (
                <div className={`p-2 rounded text-[11px] font-mono border ${
                  testResult.connected
                    ? 'bg-emerald-950/20 border-emerald-800 text-emerald-300'
                    : 'bg-red-950/20 border-red-800 text-red-300'
                }`}>
                  {testResult.connected 
                    ? `✓ Connection ok (${testResult.latencyMs || 0}ms)` 
                    : `✗ ${testResult.error || 'Connection failed'}`}
                </div>
              )}

              {/* Action Buttons: Test Connection & Save */}
              <div className="pt-2 flex items-center justify-between border-t border-zinc-800/60">
                <button
                  type="button"
                  onClick={handleTestConnection}
                  disabled={testingKey}
                  className="px-3 py-1.5 rounded bg-zinc-900 border border-zinc-800 hover:bg-zinc-800 text-zinc-300 text-xs font-mono transition"
                >
                  <RefreshCw className={`w-3 h-3 inline mr-1 ${testingKey ? 'animate-spin' : ''}`} />
                  <span>Test API</span>
                </button>

                <button
                  type="button"
                  onClick={handleSaveSettings}
                  disabled={savingKey}
                  className="px-3.5 py-1.5 rounded bg-zinc-200 hover:bg-white text-zinc-950 text-xs font-mono font-medium transition shadow-sm"
                >
                  {saveSuccess ? (
                    <span className="flex items-center space-x-1">
                      <Check className="w-3 h-3 text-emerald-600" />
                      <span>Saved</span>
                    </span>
                  ) : savingKey ? (
                    'Saving...'
                  ) : (
                    'Save Settings'
                  )}
                </button>
              </div>

              {/* Supported Models Preview */}
              <div className="pt-3 border-t border-zinc-800/40 space-y-1">
                <span className="text-[10px] uppercase font-mono text-zinc-500 block">
                  Available Models ({currentProvider?.available_models.length || 0})
                </span>
                <div className="flex flex-wrap gap-1 max-h-24 overflow-y-auto">
                  {currentProvider?.available_models.map((m) => (
                    <span
                      key={m}
                      className="px-1.5 py-0.5 rounded bg-zinc-900 border border-zinc-800 text-[10px] font-mono text-zinc-400"
                    >
                      {m}
                    </span>
                  ))}
                </div>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>
  );
};
