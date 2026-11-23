import React, { useState } from 'react';
import { X, Key, CheckCircle2, AlertCircle, RefreshCw, Eye, EyeOff, ShieldCheck } from 'lucide-react';
import { ProviderStatus } from '../../types';
import { api } from '../../services/api';

interface ProvidersModalProps {
  providers: ProviderStatus[];
  onRefresh: () => void;
  onClose: () => void;
}

export const ProvidersModal: React.FC<ProvidersModalProps> = ({ providers, onRefresh, onClose }) => {
  const [selectedProvider, setSelectedProvider] = useState<string>(providers[0]?.provider_id || 'openai');
  const [apiKey, setApiKey] = useState<string>('');
  const [baseUrl, setBaseUrl] = useState<string>('');
  const [showKey, setShowKey] = useState<boolean>(false);
  const [testing, setTesting] = useState<boolean>(false);
  const [saving, setSaving] = useState<boolean>(false);
  const [testResult, setTestResult] = useState<{ connected: boolean; models?: string[]; error?: string } | null>(null);

  const current = providers.find((p) => p.provider_id === selectedProvider);

  const handleSelectProvider = (pid: string) => {
    setSelectedProvider(pid);
    setApiKey('');
    const p = providers.find((x) => x.provider_id === pid);
    setBaseUrl(p?.base_url || '');
    setTestResult(null);
  };

  const handleSave = async () => {
    if (!apiKey.trim() && selectedProvider !== 'mock') return;
    try {
      setSaving(true);
      await api.saveProviderKey(selectedProvider, apiKey, { base_url: baseUrl || undefined });
      setApiKey('');
      onRefresh();
    } catch (err: any) {
      alert(err.message || 'Failed to save key');
    } finally {
      setSaving(false);
    }
  };

  const handleRemove = async (pid: string) => {
    if (confirm(`Remove stored API key for ${pid}?`)) {
      await api.removeProviderKey(pid);
      onRefresh();
    }
  };

  const handleTestConnection = async () => {
    try {
      setTesting(true);
      setTestResult(null);
      const res = await api.testProvider(selectedProvider, apiKey || undefined, baseUrl || undefined);
      setTestResult({ connected: res.connected, models: res.models });
    } catch (err: any) {
      setTestResult({ connected: false, error: err.message || 'Connection refused or invalid API key' });
    } finally {
      setTesting(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/80 backdrop-blur-sm flex items-center justify-center p-6 select-none">
      <div className="bg-[#121520] border border-zinc-800 rounded-2xl w-full max-w-3xl h-[70vh] flex flex-col shadow-2xl overflow-hidden">
        {/* Header */}
        <div className="px-6 py-4 bg-[#161a28] border-b border-zinc-800 flex items-center justify-between">
          <div className="flex items-center space-x-3">
            <div className="w-8 h-8 rounded-lg bg-indigo-600/20 border border-indigo-500/40 flex items-center justify-center text-indigo-400">
              <Key className="w-4 h-4" />
            </div>
            <div>
              <h2 className="text-sm font-bold text-zinc-100">AI Provider & API Configuration</h2>
              <p className="text-xs text-zinc-400">
                Credentials are encrypted with OS Keyring / AES-256 before disk storage.
              </p>
            </div>
          </div>
          <button
            onClick={onClose}
            className="p-1.5 rounded-lg text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 transition"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        {/* Body Split */}
        <div className="flex-1 flex overflow-hidden">
          {/* Provider Sidebar List */}
          <div className="w-60 border-r border-zinc-800 bg-[#0e111a] p-3 space-y-1 overflow-y-auto">
            {providers.map((p) => (
              <button
                key={p.provider_id}
                onClick={() => handleSelectProvider(p.provider_id)}
                className={`w-full flex items-center justify-between px-3 py-2.5 rounded-lg text-xs font-medium transition text-left ${
                  selectedProvider === p.provider_id
                    ? 'bg-indigo-600 text-white shadow-sm'
                    : 'text-zinc-400 hover:text-zinc-200 hover:bg-zinc-800/60'
                }`}
              >
                <span>{p.display_name}</span>
                {p.has_key && (
                  <CheckCircle2
                    className={`w-3.5 h-3.5 ${
                      selectedProvider === p.provider_id ? 'text-white' : 'text-emerald-400'
                    }`}
                  />
                )}
              </button>
            ))}
          </div>

          {/* Configuration Form */}
          <div className="flex-1 p-6 overflow-y-auto space-y-5 bg-[#121520]">
            <div className="space-y-1">
              <h3 className="text-sm font-bold text-zinc-200">
                {current?.display_name} Settings
              </h3>
              <p className="text-xs text-zinc-500 font-mono">
                Provider ID: {selectedProvider}
              </p>
            </div>

            {/* Key Status Alert */}
            <div className="flex items-center space-x-2 p-3 rounded-lg bg-[#0d0f17] border border-zinc-800 text-xs">
              <ShieldCheck className="w-4 h-4 text-emerald-400 shrink-0" />
              <span className="text-zinc-300">
                {current?.has_key
                  ? 'An API key is securely configured and active.'
                  : 'No active API key configured for this provider.'}
              </span>
              {current?.has_key && selectedProvider !== 'mock' && (
                <button
                  onClick={() => handleRemove(selectedProvider)}
                  className="ml-auto text-red-400 hover:text-red-300 text-xs underline"
                >
                  Remove Key
                </button>
              )}
            </div>

            {/* API Key Input */}
            {selectedProvider !== 'mock' && (
              <div className="space-y-2">
                <label className="text-xs font-medium text-zinc-300 block">
                  Enter API Key
                </label>
                <div className="relative">
                  <input
                    type={showKey ? 'text' : 'password'}
                    value={apiKey}
                    onChange={(e) => setApiKey(e.target.value)}
                    placeholder="sk-..."
                    className="w-full bg-[#0d0f17] border border-zinc-800 rounded-lg px-3.5 py-2 text-xs font-mono text-zinc-100 focus:outline-none focus:border-indigo-500 pr-10"
                  />
                  <button
                    type="button"
                    onClick={() => setShowKey(!showKey)}
                    className="absolute right-3 top-2.5 text-zinc-500 hover:text-zinc-300"
                  >
                    {showKey ? <EyeOff className="w-3.5 h-3.5" /> : <Eye className="w-3.5 h-3.5" />}
                  </button>
                </div>
              </div>
            )}

            {/* Custom Endpoint Base URL */}
            {(selectedProvider === 'custom' || selectedProvider === 'openrouter') && (
              <div className="space-y-2">
                <label className="text-xs font-medium text-zinc-300 block">
                  Custom Base URL
                </label>
                <input
                  type="text"
                  value={baseUrl}
                  onChange={(e) => setBaseUrl(e.target.value)}
                  placeholder={
                    selectedProvider === 'custom'
                      ? 'http://localhost:11434/v1'
                      : 'https://openrouter.ai/api/v1'
                  }
                  className="w-full bg-[#0d0f17] border border-zinc-800 rounded-lg px-3.5 py-2 text-xs font-mono text-zinc-100 focus:outline-none focus:border-indigo-500"
                />
              </div>
            )}

            {/* Available Models Preview */}
            <div className="space-y-2">
              <label className="text-xs font-medium text-zinc-400 block">
                Default Supported Models
              </label>
              <div className="flex flex-wrap gap-1.5">
                {current?.available_models.map((m) => (
                  <span
                    key={m}
                    className="px-2 py-0.5 rounded bg-zinc-900 border border-zinc-800 text-[11px] font-mono text-zinc-400"
                  >
                    {m}
                  </span>
                ))}
              </div>
            </div>

            {/* Connection Test Feedback */}
            {testResult && (
              <div
                className={`p-3 rounded-lg text-xs font-mono border ${
                  testResult.connected
                    ? 'bg-emerald-950/30 border-emerald-800/60 text-emerald-300'
                    : 'bg-red-950/30 border-red-800/60 text-red-300'
                }`}
              >
                {testResult.connected ? (
                  <div className="flex items-center space-x-2">
                    <CheckCircle2 className="w-4 h-4 text-emerald-400 shrink-0" />
                    <span>Connection verified successfully.</span>
                  </div>
                ) : (
                  <div className="flex items-center space-x-2">
                    <AlertCircle className="w-4 h-4 text-red-400 shrink-0" />
                    <span>{testResult.error || 'Connection failed.'}</span>
                  </div>
                )}
              </div>
            )}

            {/* Action Buttons */}
            <div className="pt-2 flex items-center justify-between border-t border-zinc-800/60">
              <button
                type="button"
                onClick={handleTestConnection}
                disabled={testing}
                className="flex items-center space-x-1.5 px-3 py-1.5 rounded-lg bg-zinc-800 hover:bg-zinc-700 text-zinc-200 text-xs font-medium transition"
              >
                <RefreshCw className={`w-3.5 h-3.5 ${testing ? 'animate-spin' : ''}`} />
                <span>{testing ? 'Verifying...' : 'Test Connection'}</span>
              </button>

              {selectedProvider !== 'mock' && (
                <button
                  type="button"
                  onClick={handleSave}
                  disabled={saving || !apiKey.trim()}
                  className="px-4 py-1.5 rounded-lg bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-medium transition disabled:opacity-50"
                >
                  {saving ? 'Encrypting & Saving...' : 'Save Configuration'}
                </button>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};
