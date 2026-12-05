import React, { useState, useEffect } from 'react';
import { X, Zap, Award, Plus } from 'lucide-react';
import { ModelTarget } from '../../types';

interface BenchmarkModalProps {
  isOpen: boolean;
  onClose: () => void;
  models: ModelTarget[];
  onVerdictDecided?: (winnerModelName: string) => void;
}

export const BenchmarkModal: React.FC<BenchmarkModalProps> = ({
  isOpen,
  onClose,
  models,
  onVerdictDecided,
}) => {
  const [level, setLevel] = useState<'quick' | 'standard' | 'frontier' | string>('quick');
  const [customSuites, setCustomSuites] = useState<{ id: string; name: string }[]>([]);
  const [showNewSuite, setShowNewSuite] = useState(false);
  const [suiteName, setSuiteName] = useState('');
  const [suitePrompt, setSuitePrompt] = useState('');
  const [suiteExpected, setSuiteExpected] = useState('');
  const [targetScore, setTargetScore] = useState<number>(80);
  const [maxCostUsd, setMaxCostUsd] = useState<string>('0.50');
  const [running, setRunning] = useState(false);
  const [results, setResults] = useState<any>(null);

  useEffect(() => {
    if (isOpen) {
      fetch('/api/benchmark/suites')
        .then((r) => r.json())
        .then((data) => Array.isArray(data) && setCustomSuites(data))
        .catch(() => {});
    }
  }, [isOpen]);

  const handleCreateSuite = async () => {
    if (!suiteName.trim() || !suitePrompt.trim()) return;
    try {
      const res = await fetch('/api/benchmark/suites', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          name: suiteName.trim(),
          tasks: [{ prompt: suitePrompt.trim(), expected: suiteExpected.trim() }],
        }),
      });
      if (res.ok) {
        const created = await res.json();
        setCustomSuites((prev) => [created, ...prev]);
        setLevel(created.id);
        setSuiteName('');
        setSuitePrompt('');
        setSuiteExpected('');
        setShowNewSuite(false);
      }
    } catch (e) {
      console.error(e);
    }
  };

  if (!isOpen) return null;

  const handleStart = async () => {
    try {
      setRunning(true);
      setResults(null);
      const res = await fetch('/api/benchmark/run', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          level,
          models,
          target_score: targetScore,
          max_cost_usd: parseFloat(maxCostUsd) || 0,
        }),
      });
      const data = await res.json();
      setResults(data);
    } catch (e) {
      console.error(e);
    } finally {
      setRunning(false);
    }
  };

  const leaderboard = results?.leaderboard || results?.results || [];

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
      <div className="fixed inset-0 bg-black/70 backdrop-blur-sm" onClick={onClose} />

      <div className="relative z-10 w-full max-w-lg rounded-2xl border border-zinc-800 bg-zinc-950 p-6 text-zinc-100 shadow-2xl">
        <div className="mb-6 flex items-center justify-between">
          <h2 className="text-base font-semibold">Benchmark</h2>
          <button
            onClick={onClose}
            className="rounded-lg p-1.5 text-zinc-400 hover:bg-zinc-900 hover:text-zinc-100"
            aria-label="Close benchmark"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {/* Suite Level */}
        <div className="mb-5">
          <div className="mb-2 flex items-center justify-between">
            <label className="text-xs font-medium text-zinc-400">Suite</label>
            <button
              onClick={() => setShowNewSuite(!showNewSuite)}
              className="inline-flex items-center gap-1 text-[11px] text-zinc-200 hover:text-white"
            >
              <Plus className="h-3 w-3" />
              Custom
            </button>
          </div>
          <div className="grid grid-cols-3 gap-2">
            {(['quick', 'standard', 'frontier'] as const).map((lvl) => (
              <button
                key={lvl}
                onClick={() => setLevel(lvl)}
                className={`rounded-lg border py-2 text-xs font-medium capitalize transition-colors ${
                  level === lvl
                    ? 'border-zinc-100 bg-zinc-100 text-zinc-900'
                    : 'border-zinc-800 bg-zinc-900 text-zinc-300 hover:border-zinc-700'
                }`}
              >
                {lvl}
              </button>
            ))}
          </div>
          {customSuites.length > 0 && (
            <div className="mt-2 flex flex-wrap gap-1.5">
              {customSuites.map((s) => (
                <button
                  key={s.id}
                  onClick={() => setLevel(s.id)}
                  className={`rounded-md border px-2.5 py-1 text-[11px] transition-colors ${
                    level === s.id
                      ? 'border-zinc-100 bg-zinc-100 text-zinc-900'
                      : 'border-zinc-800 bg-zinc-900 text-zinc-400 hover:border-zinc-700'
                  }`}
                >
                  {s.name}
                </button>
              ))}
            </div>
          )}
          {showNewSuite && (
            <div className="mt-3 space-y-2 rounded-lg border border-zinc-800 bg-zinc-900/60 p-3">
              <input
                value={suiteName}
                onChange={(e) => setSuiteName(e.target.value)}
                placeholder="Suite name"
                className="w-full rounded border border-zinc-800 bg-zinc-950 px-2.5 py-1.5 text-xs text-zinc-100 outline-none"
              />
              <input
                value={suitePrompt}
                onChange={(e) => setSuitePrompt(e.target.value)}
                placeholder="Test prompt"
                className="w-full rounded border border-zinc-800 bg-zinc-950 px-2.5 py-1.5 text-xs text-zinc-100 outline-none"
              />
              <input
                value={suiteExpected}
                onChange={(e) => setSuiteExpected(e.target.value)}
                placeholder="Expected answer (optional)"
                className="w-full rounded border border-zinc-800 bg-zinc-950 px-2.5 py-1.5 text-xs text-zinc-100 outline-none"
              />
              <button
                onClick={handleCreateSuite}
                className="w-full rounded bg-zinc-100 py-1.5 text-xs font-medium text-zinc-900 hover:bg-zinc-200"
              >
                Save Suite
              </button>
            </div>
          )}
        </div>

        {/* Models */}
        <div className="mb-6">
          <label className="mb-2 block text-xs font-medium text-zinc-400">
            Models ({models.length})
          </label>
          <div className="flex flex-wrap gap-2">
            {models.map((m, i) => (
              <span
                key={i}
                className="rounded-md border border-zinc-800 bg-zinc-900 px-2.5 py-1 text-xs text-zinc-300"
              >
                {m.model_id}
              </span>
            ))}
          </div>
        </div>

        {/* Target Bar & Cost Cap */}
        <div className="mb-5 grid grid-cols-2 gap-3">
          <div>
            <label className="mb-1.5 block text-xs font-medium text-zinc-400">
              Target Score ({targetScore}%)
            </label>
            <input
              type="range"
              min={0}
              max={100}
              step={5}
              value={targetScore}
              onChange={(e) => setTargetScore(parseInt(e.target.value, 10))}
              className="w-full accent-zinc-100"
            />
          </div>
          <div>
            <label className="mb-1.5 block text-xs font-medium text-zinc-400">
              Max Cost ($)
            </label>
            <input
              type="number"
              step="0.05"
              min="0"
              value={maxCostUsd}
              onChange={(e) => setMaxCostUsd(e.target.value)}
              className="w-full rounded-lg border border-zinc-800 bg-zinc-900 px-3 py-1.5 text-xs text-zinc-100 outline-none focus:border-zinc-600"
            />
          </div>
        </div>

        {/* Run Button */}
        <button
          onClick={handleStart}
          disabled={running || models.length === 0}
          className="flex w-full items-center justify-center gap-2 rounded-lg bg-zinc-100 py-2.5 text-sm font-medium text-zinc-900 hover:bg-zinc-200 disabled:opacity-50"
        >
          <Zap className="h-4 w-4" />
          {running ? 'Running...' : 'Run Benchmark'}
        </button>

        {/* Results */}
        {Array.isArray(leaderboard) && leaderboard.length > 0 && (
          <div className="mt-6 space-y-2 border-t border-zinc-800 pt-4">
            <div className="flex items-center justify-between text-[11px] text-zinc-400 pb-1">
              <span>Target: {results?.target_score ?? targetScore}%</span>
              <span>
                Cost: ${(results?.total_cost_usd ?? 0).toFixed(4)}
                {results?.cost_cap_reached ? ' (Cap reached)' : ''}
              </span>
            </div>
            {leaderboard.map((row: any, idx: number) => {
              const name = row.model_id || row.model || `Model ${idx + 1}`;
              const score = row.composite_score ?? row.score ?? row.overall_score ?? '-';
              const passed = typeof score === 'number' ? score >= (results?.target_score ?? targetScore) : false;
              const isBestValue = results?.best_value_model === name;
              return (
                <div
                  key={idx}
                  className="flex items-center justify-between rounded-lg border border-zinc-800 bg-zinc-900/60 px-3 py-2 text-xs"
                >
                  <div className="flex items-center gap-2">
                    <span className="font-medium text-zinc-200">{name}</span>
                    <span
                      className={`rounded px-1.5 py-0.5 text-[10px] font-semibold ${
                        passed ? 'bg-emerald-500/20 text-emerald-300' : 'bg-rose-500/20 text-rose-300'
                      }`}
                    >
                      {passed ? 'PASS' : 'FAIL'}
                    </span>
                    {isBestValue && (
                      <span className="rounded bg-zinc-100/20 px-1.5 py-0.5 text-[10px] font-semibold text-zinc-100">
                        Best Value
                      </span>
                    )}
                  </div>
                  <div className="flex items-center gap-3">
                    <span className="tabular-nums text-zinc-400">{score}</span>
                    {onVerdictDecided && (
                      <button
                        onClick={() => {
                          onVerdictDecided(name);
                          onClose();
                        }}
                        className="inline-flex items-center gap-1 rounded bg-emerald-500/20 px-2 py-1 text-[11px] font-medium text-emerald-300 hover:bg-emerald-500/30"
                      >
                        <Award className="h-3 w-3" />
                        Approve
                      </button>
                    )}
                  </div>
                </div>
              );
            })}
            {results?.run_id && (
              <div className="flex items-center justify-end gap-2 pt-2">
                <a
                  href={`/api/benchmark/${results.run_id}/export/html`}
                  target="_blank"
                  rel="noreferrer"
                  className="rounded-md border border-zinc-700 bg-zinc-900 px-3 py-1.5 text-[11px] font-medium text-zinc-200 hover:bg-zinc-800"
                >
                  View Report (HTML)
                </a>
                <a
                  href={`/api/benchmark/${results.run_id}/export/markdown`}
                  download
                  className="rounded-md border border-zinc-700 bg-zinc-900 px-3 py-1.5 text-[11px] font-medium text-zinc-200 hover:bg-zinc-800"
                >
                  Download Markdown
                </a>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
};
