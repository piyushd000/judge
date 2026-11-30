import React, { useState, useEffect } from 'react';
import { 
  X, Award, Download, Sparkles, 
  Star, MessageSquare, RefreshCw 
} from 'lucide-react';
import { Session, Evaluation } from '../../types';
import { api } from '../../services/api';

interface ComparisonModalProps {
  session: Session;
  onClose: () => void;
  onVerdictDecided?: (winnerModelName: string) => void;
}

export const ComparisonModal: React.FC<ComparisonModalProps> = ({ session, onClose, onVerdictDecided }) => {
  const [activeTab, setActiveTab] = useState<'table' | 'side-by-side' | 'ai-judge'>('table');
  const [evalData, setEvalData] = useState<any>(null);
  const [_loadingEval, setLoadingEval] = useState(true);
  const [aiJudgeLoading, setAiJudgeLoading] = useState(false);
  const [aiJudgeVerdict, setAiJudgeVerdict] = useState<string>('');
  const [selectedWinner, setSelectedWinner] = useState<string | null>(null);
  const [humanRating, setHumanRating] = useState<number>(5);
  const [humanFeedback, setHumanFeedback] = useState<string>('');
  const [savedFeedback, setSavedFeedback] = useState(false);

  useEffect(() => {
    loadEvaluations();
  }, [session.id]);

  const loadEvaluations = async () => {
    try {
      setLoadingEval(true);
      const res = await fetch(`/api/evaluation/${session.id}`);
      if (res.ok) {
        const data = await res.json();
        setEvalData(data);
        // Find existing human winner if saved
        const winnerEval = data.evaluations?.find((e: Evaluation) => e.metric_name === 'winner');
        if (winnerEval) {
          setSelectedWinner(winnerEval.execution_id || null);
        }
      }
    } catch (e) {
      console.error(e);
    } finally {
      setLoadingEval(false);
    }
  };

  const handlePickWinner = async (executionId: string) => {
    setSelectedWinner(executionId);
    // Courtroom verdict banner (top-center gavel strike)
    const winnerExec = session.executions.find((e) => e.id === executionId);
    if (onVerdictDecided && winnerExec) {
      onVerdictDecided(winnerExec.provider_id + '/' + winnerExec.model_id);
    }
    try {
      await api.addEvaluation(session.id, {
        execution_id: executionId,
        evaluator_type: 'human',
        metric_name: 'winner',
        score: 1.0,
        feedback: 'Selected as overall winner by user',
      });
      loadEvaluations();
    } catch (err) {
      console.error(err);
    }
  };

  const handleSaveFeedback = async () => {
    if (!humanFeedback.trim()) return;
    try {
      await api.addEvaluation(session.id, {
        evaluator_type: 'human',
        metric_name: 'general_quality',
        score: humanRating,
        feedback: humanFeedback,
      });
      setSavedFeedback(true);
      setTimeout(() => setSavedFeedback(false), 3000);
      loadEvaluations();
    } catch (err) {
      console.error(err);
    }
  };

  const handleRunAiJudge = async () => {
    try {
      setAiJudgeLoading(true);
      const res = await fetch(`/api/evaluation/${session.id}/ai-judge`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          evaluator_provider_id: 'mock',
          evaluator_model_id: 'judge-mock-reasoner',
        }),
      });
      if (res.ok) {
        const data = await res.json();
        setAiJudgeVerdict(data.verdict || '');
        loadEvaluations();
      }
    } catch (e) {
      console.error(e);
    } finally {
      setAiJudgeLoading(false);
    }
  };

  const handleExportMarkdown = () => {
    let md = `# JUDGE Evaluation Report\n\n`;
    md += `**Session Title:** ${session.title}\n`;
    md += `**Date:** ${new Date(session.created_at).toLocaleString()}\n\n`;
    md += `## Task Prompt\n\`\`\`\n${session.prompt}\n\`\`\`\n\n`;
    md += `## Metrics Comparison\n\n`;
    md += `| Model | Provider | Duration | Input Tokens | Output Tokens | Est. Cost | Status |\n`;
    md += `| :--- | :--- | :--- | :--- | :--- | :--- | :--- |\n`;

    session.executions.forEach((e) => {
      md += `| ${e.model_id} | ${e.provider_id} | ${(e.duration_ms / 1000).toFixed(2)}s | ${e.input_tokens} | ${e.output_tokens} | $${e.estimated_cost.toFixed(4)} | ${e.status} |\n`;
    });

    md += `\n## Model Outputs\n\n`;
    session.executions.forEach((e) => {
      md += `### ${e.provider_id} / ${e.model_id}\n\n`;
      md += `${e.final_output || '_No output_'}\n\n---\n\n`;
    });

    if (aiJudgeVerdict) {
      md += `## AI Judge Verdict\n\n${aiJudgeVerdict}\n`;
    }

    const blob = new Blob([md], { type: 'text/markdown' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `judge-report-${session.id.slice(0, 8)}.md`;
    a.click();
  };

  const rankings = evalData?.metrics_comparison?.rankings || [];

  return (
    <div className="fixed inset-0 z-50 bg-black/80 backdrop-blur-sm flex items-center justify-center p-6 select-none">
      <div className="bg-[#121520] border border-zinc-800 rounded-2xl w-full max-w-6xl h-[90vh] flex flex-col shadow-2xl overflow-hidden">
        {/* Header */}
        <div className="px-6 py-4 bg-[#161a28] border-b border-zinc-800 flex items-center justify-between">
          <div className="flex items-center space-x-3">
            <div className="w-8 h-8 rounded-lg bg-indigo-600/20 border border-indigo-500/40 flex items-center justify-center text-indigo-400">
              <Award className="w-4 h-4" />
            </div>
            <div>
              <h2 className="text-sm font-bold text-zinc-100 tracking-wide">
                Objective Model Comparison & Evaluation
              </h2>
              <p className="text-xs text-zinc-400 font-mono truncate max-w-xl">
                Task: "{session.prompt}"
              </p>
            </div>
          </div>

          <div className="flex items-center space-x-2">
            <button
              onClick={handleExportMarkdown}
              className="flex items-center space-x-1.5 px-3 py-1.5 rounded-lg bg-zinc-800 text-xs font-medium text-zinc-200 hover:bg-zinc-700 transition border border-zinc-700"
            >
              <Download className="w-3.5 h-3.5" />
              <span>Export Report</span>
            </button>

            <button
              onClick={onClose}
              className="p-1.5 rounded-lg text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 transition"
            >
              <X className="w-5 h-5" />
            </button>
          </div>
        </div>

        {/* Tab Selector */}
        <div className="px-6 border-b border-zinc-800 bg-[#131622] flex space-x-6 text-xs font-medium">
          <button
            onClick={() => setActiveTab('table')}
            className={`py-2.5 border-b-2 transition ${
              activeTab === 'table'
                ? 'border-indigo-500 text-indigo-400'
                : 'border-transparent text-zinc-400 hover:text-zinc-200'
            }`}
          >
            Metrics & Winner Selection
          </button>
          <button
            onClick={() => setActiveTab('side-by-side')}
            className={`py-2.5 border-b-2 transition ${
              activeTab === 'side-by-side'
                ? 'border-indigo-500 text-indigo-400'
                : 'border-transparent text-zinc-400 hover:text-zinc-200'
            }`}
          >
            Side-by-Side Outputs
          </button>
          <button
            onClick={() => setActiveTab('ai-judge')}
            className={`py-2.5 border-b-2 transition ${
              activeTab === 'ai-judge'
                ? 'border-indigo-500 text-indigo-400'
                : 'border-transparent text-zinc-400 hover:text-zinc-200'
            }`}
          >
            AI-Assisted Evaluation
          </button>
        </div>

        {/* Modal Body */}
        <div className="flex-1 p-6 overflow-y-auto space-y-6">
          {/* TAB 1: METRICS & WINNER SELECTION */}
          {activeTab === 'table' && (
            <div className="space-y-6">
              {/* Objective Metrics Table */}
              <div className="rounded-xl border border-zinc-800 bg-[#0d0f17] overflow-hidden">
                <table className="w-full text-left text-xs font-mono">
                  <thead className="bg-[#141824] text-zinc-400 border-b border-zinc-800 select-none">
                    <tr>
                      <th className="py-3 px-4">Model Target</th>
                      <th className="py-3 px-4">Status</th>
                      <th className="py-3 px-4">Duration</th>
                      <th className="py-3 px-4">Speed</th>
                      <th className="py-3 px-4">Tokens (In / Out)</th>
                      <th className="py-3 px-4">Est. Cost</th>
                      <th className="py-3 px-4 text-center">Winner</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-zinc-800/60 text-zinc-300">
                    {session.executions.map((e) => {
                      const ranking = rankings.find((r: any) => r.model_id === e.model_id);
                      const isWinner = selectedWinner === e.id;
                      return (
                        <tr
                          key={e.id}
                          className={`hover:bg-zinc-800/20 transition ${
                            isWinner ? 'bg-indigo-950/20' : ''
                          }`}
                        >
                          <td className="py-3 px-4 font-semibold text-zinc-100">
                            <span className="uppercase text-[10px] text-zinc-500 block">
                              {e.provider_id}
                            </span>
                            {e.model_id}
                          </td>
                          <td className="py-3 px-4">
                            <span className="px-2 py-0.5 rounded text-[10px] uppercase font-mono bg-zinc-800 text-zinc-300 border border-zinc-700/60">
                              {e.status}
                            </span>
                          </td>
                          <td className="py-3 px-4">
                            {(e.duration_ms / 1000).toFixed(2)}s
                            {ranking?.is_fastest && (
                              <span className="ml-1.5 px-1.5 py-0.2 rounded bg-emerald-950 text-emerald-400 border border-emerald-800 text-[10px]">
                                Fastest
                              </span>
                            )}
                          </td>
                          <td className="py-3 px-4">
                            {ranking?.tokens_per_second || 0} tok/s
                          </td>
                          <td className="py-3 px-4 text-zinc-400">
                            {e.input_tokens} / {e.output_tokens}
                          </td>
                          <td className="py-3 px-4 font-mono text-zinc-300">
                            ${e.estimated_cost.toFixed(4)}
                            {ranking?.is_cheapest && (
                              <span className="ml-1.5 px-1.5 py-0.2 rounded bg-indigo-950 text-indigo-400 border border-indigo-800 text-[10px]">
                                Cheapest
                              </span>
                            )}
                          </td>
                          <td className="py-3 px-4 text-center">
                            <button
                              onClick={() => handlePickWinner(e.id)}
                              className={`px-3 py-1 rounded-md text-xs font-sans font-semibold transition ${
                                isWinner
                                  ? 'bg-amber-500 text-black shadow-lg shadow-amber-500/20'
                                  : 'bg-zinc-800 text-zinc-400 hover:bg-zinc-700 hover:text-zinc-200'
                              }`}
                            >
                              {isWinner ? '★ Selected Winner' : 'Pick as Winner'}
                            </button>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>

              {/* Human Feedback & Qualitative Rating */}
              <div className="p-5 rounded-xl border border-zinc-800 bg-[#0d0f17] space-y-4">
                <div className="flex items-center space-x-2">
                  <MessageSquare className="w-4 h-4 text-indigo-400" />
                  <h3 className="text-xs font-bold text-zinc-200 uppercase tracking-wide">
                    Human Review & Qualitative Notes
                  </h3>
                </div>

                <div className="flex items-center space-x-4">
                  <span className="text-xs text-zinc-400">Score Rating:</span>
                  <div className="flex items-center space-x-1">
                    {[1, 2, 3, 4, 5].map((star) => (
                      <button
                        key={star}
                        onClick={() => setHumanRating(star)}
                        className={`p-1 transition ${
                          star <= humanRating ? 'text-amber-400' : 'text-zinc-600'
                        }`}
                      >
                        <Star className="w-4 h-4 fill-current" />
                      </button>
                    ))}
                  </div>
                </div>

                <textarea
                  value={humanFeedback}
                  onChange={(e) => setHumanFeedback(e.target.value)}
                  placeholder="Add evaluation comments, observations about code quality, edge cases handled, or hallucination notes..."
                  rows={2}
                  className="w-full bg-[#141824] border border-zinc-800 rounded-lg p-3 text-xs text-zinc-200 focus:outline-none focus:border-indigo-500/60"
                />

                <div className="flex items-center justify-between">
                  <span className="text-[11px] text-zinc-500">
                    Saved ratings are retained in the local SQLite database.
                  </span>
                  <button
                    onClick={handleSaveFeedback}
                    className="px-4 py-1.5 rounded-lg bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-medium transition"
                  >
                    {savedFeedback ? 'Saved!' : 'Save Evaluation Notes'}
                  </button>
                </div>
              </div>
            </div>
          )}

          {/* TAB 2: SIDE-BY-SIDE OUTPUTS */}
          {activeTab === 'side-by-side' && (
            <div className="grid grid-cols-3 gap-4 h-[65vh]">
              {session.executions.map((e) => (
                <div
                  key={e.id}
                  className="flex flex-col h-full bg-[#0d0f17] border border-zinc-800 rounded-xl overflow-hidden"
                >
                  <div className="px-3 py-2 bg-[#141824] border-b border-zinc-800 flex items-center justify-between">
                    <div>
                      <span className="text-[10px] uppercase font-mono text-zinc-500 block">
                        {e.provider_id}
                      </span>
                      <span className="text-xs font-bold text-zinc-200">{e.model_id}</span>
                    </div>
                    {selectedWinner === e.id && (
                      <span className="px-2 py-0.5 rounded bg-amber-500/20 text-amber-300 border border-amber-500/30 text-[10px] font-mono">
                        WINNER
                      </span>
                    )}
                  </div>
                  <div className="flex-1 p-3 overflow-y-auto text-xs font-mono text-zinc-300 whitespace-pre-wrap leading-relaxed select-text">
                    {e.final_output || 'No output recorded.'}
                  </div>
                </div>
              ))}
            </div>
          )}

          {/* TAB 3: AI-ASSISTED EVALUATOR */}
          {activeTab === 'ai-judge' && (
            <div className="space-y-4">
              <div className="flex items-center justify-between p-4 rounded-xl bg-[#0d0f17] border border-zinc-800">
                <div className="space-y-1">
                  <h3 className="text-xs font-bold text-zinc-100 flex items-center space-x-1.5">
                    <Sparkles className="w-3.5 h-3.5 text-indigo-400" />
                    <span>Independent Evaluator Model</span>
                  </h3>
                  <p className="text-xs text-zinc-400">
                    Runs an automated evaluation comparing accuracy, completeness, reasoning, and efficiency.
                  </p>
                </div>

                <button
                  onClick={handleRunAiJudge}
                  disabled={aiJudgeLoading}
                  className="flex items-center space-x-1.5 px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-500 text-white text-xs font-medium shadow-md transition disabled:opacity-50"
                >
                  <RefreshCw className={`w-3.5 h-3.5 ${aiJudgeLoading ? 'animate-spin' : ''}`} />
                  <span>{aiJudgeLoading ? 'Judging Outputs...' : 'Run AI Judge'}</span>
                </button>
              </div>

              {aiJudgeVerdict ? (
                <div className="p-4 rounded-xl bg-[#0d0f17] border border-zinc-800 font-mono text-xs text-zinc-200 whitespace-pre-wrap leading-relaxed select-text">
                  {aiJudgeVerdict}
                </div>
              ) : (
                <div className="py-16 text-center text-zinc-500 text-xs">
                  Click "Run AI Judge" to generate an independent evaluation verdict across all models.
                </div>
              )}
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
