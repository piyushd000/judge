import React from 'react';

export type VerdictTier = 'good' | 'okay' | 'bad';

interface VerdictAnimationsProps {
  tier?: VerdictTier;
  decisionMade?: boolean;
}

export const VerdictAnimations: React.FC<VerdictAnimationsProps> = ({ tier, decisionMade }) => {
  const tierStyles: Record<VerdictTier, string> = {
    good: 'text-emerald-400 border-emerald-500/40 bg-emerald-500/10',
    okay: 'text-amber-400 border-amber-500/40 bg-amber-500/10',
    bad: 'text-rose-400 border-rose-500/40 bg-rose-500/10',
  };

  return (
    <div className="flex items-center gap-3">
      {tier && (
        <span
          className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-xs font-medium animate-bounce ${tierStyles[tier]}`}
        >
          <span>🔨</span>
          <span className="capitalize">{tier}</span>
        </span>
      )}
      {decisionMade && (
        <span
          className="inline-flex items-center gap-1.5 rounded-full border border-indigo-500/40 bg-indigo-500/10 px-2.5 py-1 text-xs font-medium text-indigo-300 animate-pulse"
          title="Courtroom Decision Rendered"
        >
          <span>⚖️</span>
          <span>Verdict Approved</span>
        </span>
      )}
    </div>
  );
};
