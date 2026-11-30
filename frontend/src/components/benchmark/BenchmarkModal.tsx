import React, { useState } from 'react';
import { 
  X, Zap, Award, Download, FileText, RefreshCw, ChevronRight 
} from 'lucide-react';
import { ModelTarget } from '../../types';

interface BenchmarkModalProps {
  isOpen: boolean;
  onClose: () => void;
  models: ModelTarget[];
  onVerdictDecided?: (winnerModelName: string) => void;
}

export const BenchmarkModal: React.FC<BenchmarkModalProps> = ({ isOpen, onClose, models, onVerdictDecided }) => {
  const [level, setLevel] = useState<'quick' | 'standard' | 'frontier'>('quick');
  const [running, setRunning] = useState(false);
  const [results, setResults] = useState<any>(null);
  const [activeProofIndex, setActiveProofIndex] = useState<number | null>(null);

  if (!isOpen) return null;

  const handleStartBenchmark = async () => {
    try {
      setRunning(true);
      setResults(null);

      const res = await fetch('/api/benchmark/run', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          models,
          level,
        }),
      });

      if (!res.ok) {
        throw new Error('Benchmark run failed');
      }

      const data = await res.json();
      setResults(data);
      // Courtroom verdict banner (top-center gavel strike) for the benchmark winner
      if (onVerdictDecided && data?.winner_model) {
        onVerdictDecided(data.winner_model);
      }
    } catch (e: any) {
      alert(e.message || 'Benchmark error');
    } finally {
      setRunning(false);
    }
  };

  const handleDownloadHtml = () => {
    if (!results?.run_id) return;
    window.open(`/api/benchmark/${results.run_id}/export/html`, '_blank');
  };

  const handleDownloadMarkdown = () => {
    if (!results?.run_id) return;
    window.open(`/api/benchmark/${results.run_id}/export/markdown`, '_blank');
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/80 backdrop-blur-sm flex items-center justify-center p-6 select-none font-sans">
      <div className="bg-[#0b0d13] border border-zinc-800 rounded-2xl w-full max-w-4xl max-h-[90vh] flex flex-col shadow-2xl overflow-hidden">
        {/* Header */}
        <div className="px-6 py-4 bg-[#0e111a] border-b border-zinc-800 flex items-center justify-between">
          <div className="flex items-center space-x-2.5">
            <div className="w-7 h-7 rounded-lg bg-indigo-600/20 border border-indigo-500/40 flex items-center justify-center text-indigo-400">
              <Zap className="w-4 h-4 fill-current" />
            </div>
            <div>
              <h2 className="text-sm font-bold text-zinc-100 font-mono tracking-tight">
                JUDGE AI BENCHMARK PROTOCOL
              </h2>
              <p className="text-[11px] text-zinc-400 font-mono">
                MMLU • HumanEval (Pass@1) • GSM8K (Math) • IFEval (Constraints)
              </p>
            </div>
          </div>

          <button
            onClick={onClose}
            className="p-1 rounded text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 transition"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Modal Body */}
        <div className="flex-1 overflow-y-auto p-6 space-y-6">
          {!results && !running && (
            <div className="space-y-6">
              {/* Effort / Intelligence Level Selection */}
              <div className="space-y-2">
                <label className="text-xs font-mono font-medium text-zinc-300 uppercase tracking-wider block">
                  Select Benchmark Protocol Level
                </label>
                <div className="grid grid-cols-3 gap-3">
                  <button
                    onClick={() => setLevel('quick')}
                    className={`p-4 rounded-xl border text-left transition space-y-1.5 ${
                      level === 'quick'
                        ? 'bg-zinc-800/80 border-indigo-500/70 ring-1 ring-indigo-500/40'
                        : 'bg-[#11141e] border-zinc-800 hover:border-zinc-700'
                    }`}
                  >
                    <div className="flex items-center justify-between">
                      <span className="font-bold text-xs text-zinc-100 font-mono">Quick Smoke Test</span>
                      <span className="text-[10px] font-mono px-1.5 py-0.5 rounded bg-zinc-700/60 text-zinc-300">4 Tasks</span>
                    </div>
                    <p className="text-[11px] text-zinc-400 leading-relaxed">
                      1 HumanEval, 1 GSM8K, 1 MMLU, 1 IFEval. Fast sanity check (~30-60s).
                    </p>
                  </button>

                  <button
                    onClick={() => setLevel('standard')}
                    className={`p-4 rounded-xl border text-left transition space-y-1.5 ${
                      level === 'standard'
                        ? 'bg-zinc-800/80 border-indigo-500/70 ring-1 ring-indigo-500/40'
                        : 'bg-[#11141e] border-zinc-800 hover:border-zinc-700'
                    }`}
                  >
                    <div className="flex items-center justify-between">
                      <span className="font-bold text-xs text-zinc-100 font-mono">Standard Benchmark</span>
                      <span className="text-[10px] font-mono px-1.5 py-0.5 rounded bg-indigo-900/60 text-indigo-300">8 Tasks</span>
                    </div>
                    <p className="text-[11px] text-zinc-400 leading-relaxed">
                      2 of each protocol. Statistically balanced evaluation (~2-3 mins).
                    </p>
                  </button>

                  <button
                    onClick={() => setLevel('frontier')}
                    className={`p-4 rounded-xl border text-left transition space-y-1.5 ${
                      level === 'frontier'
                        ? 'bg-zinc-800/80 border-indigo-500/70 ring-1 ring-indigo-500/40'
                        : 'bg-[#11141e] border-zinc-800 hover:border-zinc-700'
                    }`}
                  >
                    <div className="flex items-center justify-between">
                      <span className="font-bold text-xs text-zinc-100 font-mono">Frontier Stress Test</span>
                      <span className="text-[10px] font-mono px-1.5 py-0.5 rounded bg-purple-900/60 text-purple-300">16 Tasks</span>
                    </div>
                    <p className="text-[11px] text-zinc-400 leading-relaxed">
                      Full deep reasoning, algorithmic challenges, and strict constraints.
                    </p>
                  </button>
                </div>
              </div>

              {/* Target Models Overview */}
              <div className="p-4 rounded-xl bg-[#11141e] border border-zinc-800/80 space-y-2">
                <span className="text-[11px] font-mono text-zinc-400 block uppercase">
                  Models in this Benchmark ({models.length})
                </span>
                <div className="flex flex-wrap gap-2">
                  {models.map((m, idx) => (
                    <span
                      key={idx}
                      className="px-2.5 py-1 rounded-md bg-zinc-800 text-xs font-mono text-zinc-200 border border-zinc-700/60"
                    >
                      {m.provider_id} / <strong className="text-white">{m.model_id}</strong>
                    </span>
                  ))}
                </div>
              </div>

              {/* Run Trigger */}
              <button
                onClick={handleStartBenchmark}
                className="w-full py-3 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-white font-mono font-semibold text-xs tracking-wide transition shadow-lg shadow-indigo-600/20 flex items-center justify-center space-x-2"
              >
                <Zap className="w-4 h-4 fill-current" />
                <span>START ONE-CLICK BENCHMARK</span>
              </button>
            </div>
          )}

          {/* Running State */}
          {running && (
            <div className="py-20 flex flex-col items-center justify-center space-y-4">
              <RefreshCw className="w-8 h-8 text-indigo-400 animate-spin" />
              <div className="text-center space-y-1">
                <p className="text-sm font-mono font-bold text-zinc-100">
                  Executing Standardized Benchmarks...
                </p>
                <p className="text-xs font-mono text-zinc-400">
                  Testing Python sandboxes, math proofs, knowledge keys, and constraint adherence
                </p>
              </div>
            </div>
          )}

          {/* Completed Benchmark Results */}
          {results && (
            <div className="space-y-6">
              {/* Winner Podium */}
              <div className="p-5 rounded-xl bg-gradient-to-r from-amber-950/20 via-zinc-900 to-indigo-950/20 border border-zinc-800 flex items-center justify-between">
                <div className="space-y-1">
                  <div className="flex items-center space-x-2">
                    <Award className="w-5 h-5 text-amber-400" />
                    <span className="text-xs font-mono uppercase tracking-wider text-amber-400 font-bold">
                      Benchmark Winner
                    </span>
                  </div>
                  <h3 className="text-lg font-bold font-mono text-white">
                    🏆 {results.winner_model}
                  </h3>
                  <p className="text-xs text-zinc-400 font-mono">
                    Completed {results.total_tasks} standardized tasks in {results.total_elapsed_sec}s
                  </p>
                </div>

                <div className="flex items-center space-x-2">
                  <button
                    onClick={handleDownloadHtml}
                    className="flex items-center space-x-1.5 px-3 py-1.5 rounded-lg bg-zinc-800 hover:bg-zinc-700 border border-zinc-700 text-xs font-mono text-zinc-200 transition"
                  >
                    <Download className="w-3.5 h-3.5" />
                    <span>Download HTML</span>
                  </button>

                  <button
                    onClick={handleDownloadMarkdown}
                    className="flex items-center space-x-1.5 px-3 py-1.5 rounded-lg bg-zinc-800 hover:bg-zinc-700 border border-zinc-700 text-xs font-mono text-zinc-200 transition"
                  >
                    <FileText className="w-3.5 h-3.5" />
                    <span>Export Markdown</span>
                  </button>
                </div>
              </div>

              {/* Benchmark Leaderboard Table */}
              <div className="rounded-xl border border-zinc-800 overflow-hidden bg-[#0d0f15]">
                <table className="w-full text-left text-xs font-mono">
                  <thead className="bg-[#141824] text-zinc-400 border-b border-zinc-800">
                    <tr>
                      <th className="py-3 px-4">Rank</th>
                      <th className="py-3 px-4">Model</th>
                      <th className="py-3 px-4 text-center">Composite</th>
                      <th className="py-3 px-4 text-center">Code (HumanEval)</th>
                      <th className="py-3 px-4 text-center">Math (GSM8K)</th>
                      <th className="py-3 px-4 text-center">MMLU</th>
                      <th className="py-3 px-4 text-center">IFEval</th>
                      <th className="py-3 px-4">Speed</th>
                      <th className="py-3 px-4">Cost</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-zinc-800/60 text-zinc-300">
                    {results.rankings.map((r: any, idx: number) => {
                      const d = r.domain_scores || {};
                      return (
                        <tr key={idx} className="hover:bg-zinc-800/30 transition">
                          <td className="py-3 px-4 font-bold text-zinc-100">
                            {idx === 0 ? '🥇 1st' : idx === 1 ? '🥈 2nd' : idx === 2 ? '🥉 3rd' : `#${idx+1}`}
                          </td>
                          <td className="py-3 px-4">
                            <span className="text-[10px] text-zinc-500 uppercase block">{r.provider_id}</span>
                            <span className="font-semibold text-zinc-100">{r.model_id}</span>
                          </td>
                          <td className="py-3 px-4 text-center font-bold text-indigo-400 text-sm">
                            {r.overall_score}%
                          </td>
                          <td className="py-3 px-4 text-center text-emerald-400">{d.humaneval || 0}%</td>
                          <td className="py-3 px-4 text-center text-sky-400">{d.gsm8k || 0}%</td>
                          <td className="py-3 px-4 text-center text-pink-400">{d.mmlu || 0}%</td>
                          <td className="py-3 px-4 text-center text-amber-400">{d.ifeval || 0}%</td>
                          <td className="py-3 px-4 text-zinc-400">{r.speed_tokens_per_sec} tok/s</td>
                          <td className="py-3 px-4 text-emerald-400/90 font-mono">${(r.total_cost || 0).toFixed(4)}</td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>

              {/* Task Proof Details Selector */}
              {results.rankings.length > 0 && (
                <div className="space-y-3">
                  <h4 className="text-xs font-mono font-bold text-zinc-200 uppercase tracking-wider">
                    Verification Proof & Execution Traces ({results.rankings[0].model_id})
                  </h4>
                  <div className="space-y-2">
                    {results.rankings[0].task_results.map((t: any, i: number) => (
                      <div
                        key={i}
                        className="rounded-lg border border-zinc-800/80 bg-[#10131d] overflow-hidden"
                      >
                        <div
                          onClick={() => setActiveProofIndex(activeProofIndex === i ? null : i)}
                          className="p-3 flex items-center justify-between cursor-pointer hover:bg-zinc-800/40 transition select-none"
                        >
                          <div className="flex items-center space-x-2">
                            <span className={`w-2 h-2 rounded-full ${t.passed ? 'bg-emerald-400' : 'bg-red-400'}`} />
                            <span className="text-xs font-semibold text-zinc-200">{t.title}</span>
                            <span className="text-[10px] uppercase font-mono px-1.5 py-0.2 rounded bg-zinc-800 text-zinc-400">
                              {t.protocol}
                            </span>
                          </div>
                          <div className="flex items-center space-x-3 text-xs font-mono">
                            <span className={t.passed ? 'text-emerald-400 font-semibold' : 'text-red-400 font-semibold'}>
                              {t.passed ? 'PASS' : 'FAIL'}
                            </span>
                            <ChevronRight className={`w-3.5 h-3.5 text-zinc-500 transition-transform ${activeProofIndex === i ? 'rotate-90' : ''}`} />
                          </div>
                        </div>

                        {activeProofIndex === i && (
                          <div className="p-3.5 bg-[#090b10] border-t border-zinc-800/80 space-y-2 text-xs font-mono">
                            <div className="text-zinc-400 text-[11px]">
                              Proof: <code className="text-indigo-300">{t.proof}</code> • Latency: {t.duration_ms}ms
                            </div>
                            <pre className="p-2.5 rounded bg-zinc-950 text-zinc-300 text-[11px] overflow-x-auto whitespace-pre-wrap">
                              {t.output}
                            </pre>
                          </div>
                        )}
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
