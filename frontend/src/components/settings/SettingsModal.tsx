import React, { useState, useEffect } from 'react';
import { X, Eye, EyeOff, Check, KeyRound, Sliders, Download, Trash2 } from 'lucide-react';
import { ProviderStatus } from '../../types';
import { api } from '../../services/api';

interface SettingsModalProps {
  isOpen: boolean;
  onClose: () => void;
  providers: ProviderStatus[];
  onRefreshProviders: () => void;
}

export const SettingsModal: React.FC<SettingsModalProps> = ({
  isOpen,
  onClose,
  providers,
  onRefreshProviders,
}) => {
  const [selectedId, setSelectedId] = useState<string>(providers[0]?.provider_id || 'openai');
  const [apiKey, setApiKey] = useState('');
  const [baseUrl, setBaseUrl] = useState('');
  const [temperature, setTemperature] = useState(0.7);
  const [maxTokens, setMaxTokens] = useState(4096);
  const [showKey, setShowKey] = useState(false);
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);
  const [testing, setTesting] = useState(false);
  const [testMsg, setTestMsg] = useState<string | null>(null);
  const [localModels, setLocalModels] = useState<{ id: string; name: string; progress: number; status: string }[]>([]);
  const [modelUrl, setModelUrl] = useState('');

  useEffect(() => {
    if (!isOpen) return;
    const load = () => {
      fetch('/api/models/local')
        .then((r) => r.json())
        .then((d) => Array.isArray(d) && setLocalModels(d))
        .catch(() => {});
    };
    load();
    const t = setInterval(load, 1500);
    return () => clearInterval(t);
  }, [isOpen]);

  const handleDownloadModel = async () => {
    if (!modelUrl.trim()) return;
    const res = await fetch('/api/models/download', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ url: modelUrl.trim() }),
    });
    if (res.ok) {
      const m = await res.json();
      setLocalModels((prev) => [m, ...prev]);
      setModelUrl('');
    }
  };

  const handleDeleteLocalModel = async (id: string) => {
    await fetch(`/api/models/local/${id}`, { method: 'DELETE' });
    setLocalModels((prev) => prev.filter((m) => m.id !== id));
  };

  const current = providers.find((p) => p.provider_id === selectedId);

  useEffect(() => {
    if (current) {
      setBaseUrl(current.base_url || '');
      setTemperature(current.temperature ?? 0.7);
      setMaxTokens(current.max_tokens ?? 4096);
      setApiKey('');
      setTestMsg(null);
      setSaved(false);
    }
  }, [selectedId, current]);

  if (!isOpen) return null;

  const handleSave = async () => {
    try {
      setSaving(true);
      await api.saveProviderKey(selectedId, apiKey, {
        base_url: baseUrl || undefined,
        temperature,
        max_tokens: maxTokens,
      });
      setApiKey('');
      setSaved(true);
      setTimeout(() => setSaved(false), 2000);
      onRefreshProviders();
    } catch (e: any) {
      setTestMsg(e.message || 'Save failed');
    } finally {
      setSaving(false);
    }
  };

  const handleTest = async () => {
    try {
      setTesting(true);
      setTestMsg(null);
      const res = await api.testProvider(selectedId, apiKey || undefined, baseUrl || undefined);
      setTestMsg(res.connected ? 'Connected' : 'Failed');
    } catch (e: any) {
      setTestMsg(e.message || 'Connection error');
    } finally {
      setTesting(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
      <div className="fixed inset-0 bg-black/70 backdrop-blur-sm" onClick={onClose} />

      <div className="relative z-10 w-full max-w-lg rounded-2xl border border-zinc-800 bg-zinc-950 p-6 text-zinc-100 shadow-2xl">
        <div className="mb-6 flex items-center justify-between">
          <h2 className="text-base font-semibold">Settings</h2>
          <button
            onClick={onClose}
            className="rounded-lg p-1.5 text-zinc-400 hover:bg-zinc-900 hover:text-zinc-100"
            aria-label="Close settings"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="space-y-5">
          {/* Provider Select */}
          <div>
            <label className="mb-2 block text-xs font-medium text-zinc-400">Provider</label>
            <div className="flex flex-wrap gap-2">
              {providers.map((p) => (
                <button
                  key={p.provider_id}
                  onClick={() => setSelectedId(p.provider_id)}
                  className={`rounded-lg border px-3 py-1.5 text-xs font-medium transition-colors ${
                    selectedId === p.provider_id
                      ? 'border-zinc-100 bg-zinc-100 text-zinc-900'
                      : 'border-zinc-800 bg-zinc-900 text-zinc-300 hover:border-zinc-700'
                  }`}
                >
                  {p.display_name || p.provider_id}
                </button>
              ))}
            </div>
          </div>

          {/* API Key */}
          <div>
            <label className="mb-2 flex items-center gap-1.5 text-xs font-medium text-zinc-400">
              <KeyRound className="h-3.5 w-3.5" />
              API Key
            </label>
            <div className="relative">
              <input
                type={showKey ? 'text' : 'password'}
                value={apiKey}
                onChange={(e) => setApiKey(e.target.value)}
                placeholder={current?.has_key ? '•••••••••••• (saved)' : 'Enter API key'}
                className="w-full rounded-lg border border-zinc-800 bg-zinc-900 px-3.5 py-2.5 pr-10 text-sm text-zinc-100 placeholder-zinc-500 outline-none focus:border-zinc-600"
              />
              <button
                type="button"
                onClick={() => setShowKey(!showKey)}
                className="absolute right-3 top-1/2 -translate-y-1/2 text-zinc-500 hover:text-zinc-300"
              >
                {showKey ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
              </button>
            </div>
          </div>

          {/* Model Defaults */}
          <div className="grid grid-cols-2 gap-4 pt-1">
            <div>
              <label className="mb-2 flex items-center gap-1.5 text-xs font-medium text-zinc-400">
                <Sliders className="h-3.5 w-3.5" />
                Temperature ({temperature})
              </label>
              <input
                type="range"
                min={0}
                max={2}
                step={0.1}
                value={temperature}
                onChange={(e) => setTemperature(parseFloat(e.target.value))}
                className="w-full accent-zinc-100"
              />
            </div>

            <div>
              <label className="mb-2 block text-xs font-medium text-zinc-400">Max Tokens</label>
              <input
                type="number"
                value={maxTokens}
                onChange={(e) => setMaxTokens(parseInt(e.target.value || '4096', 10))}
                className="w-full rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-2 text-sm text-zinc-100 outline-none focus:border-zinc-600"
              />
            </div>
          </div>

          {testMsg && <p className="text-xs text-zinc-400">{testMsg}</p>}

          {/* Actions */}
          <div className="flex items-center justify-end gap-2.5 pt-2">
            <button
              onClick={handleTest}
              disabled={testing}
              className="rounded-lg border border-zinc-800 bg-zinc-900 px-4 py-2 text-xs font-medium text-zinc-200 hover:bg-zinc-800 disabled:opacity-50"
            >
              {testing ? 'Testing...' : 'Test'}
            </button>
            <button
              onClick={handleSave}
              disabled={saving}
              className="inline-flex items-center gap-1.5 rounded-lg bg-zinc-100 px-4 py-2 text-xs font-medium text-zinc-900 hover:bg-zinc-200 disabled:opacity-50"
            >
              {saved ? <Check className="h-3.5 w-3.5" /> : null}
              {saved ? 'Saved' : saving ? 'Saving...' : 'Save'}
            </button>
          </div>

          {/* Local Models (Hugging Face / URL) */}
          <div className="border-t border-zinc-800 pt-4">
            <label className="mb-2 flex items-center gap-1.5 text-xs font-medium text-zinc-400">
              <Download className="h-3.5 w-3.5" />
              Local Models (Hugging Face / URL)
            </label>
            <div className="flex gap-2">
              <input
                value={modelUrl}
                onChange={(e) => setModelUrl(e.target.value)}
                placeholder="Paste Hugging Face or direct GGUF URL..."
                className="flex-1 rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-2 text-xs text-zinc-100 placeholder-zinc-500 outline-none focus:border-zinc-600"
              />
              <button
                onClick={handleDownloadModel}
                className="rounded-lg bg-zinc-100 px-3 py-2 text-xs font-medium text-zinc-900 hover:bg-zinc-200"
              >
                Download
              </button>
            </div>
            {localModels.length > 0 && (
              <div className="mt-2.5 max-h-28 space-y-1.5 overflow-y-auto">
                {localModels.map((m) => (
                  <div
                    key={m.id}
                    className="flex items-center justify-between rounded-md border border-zinc-800 bg-zinc-900/60 px-2.5 py-1.5 text-xs"
                  >
                    <span className="truncate text-zinc-200">{m.name}</span>
                    <div className="flex items-center gap-2">
                      <span className="tabular-nums text-[11px] text-zinc-400">
                        {m.status === 'running'
                          ? 'Running (:8081)'
                          : m.status === 'ready'
                          ? 'Ready'
                          : `${Math.round(m.progress)}%`}
                      </span>
                      {(m.status === 'ready' || m.status === 'running') && (
                        <button
                          onClick={async () => {
                            const action = m.status === 'running' ? 'stop' : 'start';
                            await fetch(`/api/models/local/${m.id}/${action}`, { method: 'POST' });
                          }}
                          className={`rounded px-2 py-0.5 text-[10px] font-medium ${
                            m.status === 'running'
                              ? 'bg-rose-500/20 text-rose-300 hover:bg-rose-500/30'
                              : 'bg-emerald-500/20 text-emerald-300 hover:bg-emerald-500/30'
                          }`}
                        >
                          {m.status === 'running' ? 'Stop' : 'Run'}
                        </button>
                      )}
                      <button
                        onClick={() => handleDeleteLocalModel(m.id)}
                        className="text-zinc-500 hover:text-rose-400"
                        aria-label="Delete local model"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
};
