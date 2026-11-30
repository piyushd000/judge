import React, { useEffect, useRef, useState } from 'react';

/**
 * Court branding graphics for Judge:
 * - ScalesOfJustice: the courtroom balance used to weigh the models
 * - GavelEmblem: the judge's gavel ("order" hammer)
 * - OrderSeal: mini seal shown above a model column that completed well
 * - VerdictOverlay: gavel-strike verdict banner, pinned to the TOP-CENTER
 *   of the screen only (never anywhere else).
 */

interface GraphicProps {
  className?: string;
  sway?: boolean;
  strike?: boolean;
}

export const ScalesOfJustice: React.FC<GraphicProps> = ({ className = '', sway = false }) => (
  <svg viewBox="0 0 64 64" fill="none" className={className} aria-hidden="true">
    <defs>
      <linearGradient id="judgeGold" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stopColor="#fbbf24" />
        <stop offset="55%" stopColor="#d97706" />
        <stop offset="100%" stopColor="#92400e" />
      </linearGradient>
    </defs>

    {/* Base */}
    <rect x="21" y="57" width="22" height="3.5" rx="1.5" fill="url(#judgeGold)" />
    <rect x="26" y="52.5" width="12" height="5" rx="2" fill="url(#judgeGold)" />

    {/* Pillar */}
    <rect x="30" y="13" width="4" height="41" rx="1.6" fill="url(#judgeGold)" />
    <circle cx="32" cy="10" r="3.2" fill="url(#judgeGold)" />

    {/* Beam + chains + pans (sway group) */}
    <g className={sway ? 'scales-sway' : ''} style={sway ? { transformBox: 'fill-box', transformOrigin: '50% 0%' } : undefined}>
      <rect x="7" y="11.5" width="50" height="3" rx="1.5" fill="url(#judgeGold)" />

      {/* Left pan */}
      <line x1="10" y1="14.5" x2="5" y2="31" stroke="url(#judgeGold)" strokeWidth="1.4" />
      <line x1="10" y1="14.5" x2="15" y2="31" stroke="url(#judgeGold)" strokeWidth="1.4" />
      <path d="M2 31 A 8 8 0 0 0 18 31 Z" fill="url(#judgeGold)" opacity="0.92" />

      {/* Right pan */}
      <line x1="54" y1="14.5" x2="49" y2="31" stroke="url(#judgeGold)" strokeWidth="1.4" />
      <line x1="54" y1="14.5" x2="59" y2="31" stroke="url(#judgeGold)" strokeWidth="1.4" />
      <path d="M46 31 A 8 8 0 0 0 62 31 Z" fill="url(#judgeGold)" opacity="0.92" />
    </g>
  </svg>
);

export const GavelEmblem: React.FC<GraphicProps> = ({ className = '', strike = false }) => (
  <svg viewBox="0 0 64 64" fill="none" className={className} aria-hidden="true">
    <defs>
      <linearGradient id="gavelWood" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0%" stopColor="#a16207" />
        <stop offset="50%" stopColor="#854d0e" />
        <stop offset="100%" stopColor="#5c3a0a" />
      </linearGradient>
      <linearGradient id="gavelCap" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stopColor="#fbbf24" />
        <stop offset="100%" stopColor="#b45309" />
      </linearGradient>
    </defs>

    {/* Sound block (strike plate) */}
    <rect x="12" y="55" width="30" height="4.5" rx="2" fill="url(#gavelWood)" />
    <rect x="16" y="50.5" width="22" height="5" rx="2" fill="url(#gavelWood)" opacity="0.85" />

    {/* Gavel (animated wrapper for strike) */}
    <g
      className={strike ? 'gavel-strike' : ''}
      style={strike ? { transformBox: 'fill-box', transformOrigin: '88% 40%' } : undefined}
    >
      <g transform="rotate(-38 30 30)">
        {/* Handle */}
        <rect x="31" y="27" width="26" height="6" rx="3" fill="url(#gavelWood)" />
        {/* Head barrel */}
        <rect x="17" y="12" width="15" height="36" rx="6" fill="url(#gavelWood)" />
        {/* Head caps */}
        <rect x="17" y="12" width="15" height="7" rx="3.5" fill="url(#gavelCap)" />
        <rect x="17" y="41" width="15" height="7" rx="3.5" fill="url(#gavelCap)" />
        {/* Handle-end cap */}
        <circle cx="55" cy="30" r="3" fill="url(#gavelCap)" />
      </g>
    </g>
  </svg>
);

/** Small seal rendered above a model column that completed successfully. */
export const OrderSeal: React.FC<{ className?: string }> = ({ className = '' }) => (
  <div className={`order-drop flex items-center gap-1.5 px-2 py-0.5 rounded-b-md bg-gradient-to-r from-amber-500/15 via-amber-400/25 to-amber-500/15 border border-t-0 border-amber-500/40 backdrop-blur-sm ${className}`}>
    <ScalesOfJustice className="w-3 h-3 shrink-0" />
    <span className="text-[9px] font-mono font-bold uppercase tracking-widest text-amber-300/90">
      Order Passed
    </span>
  </div>
);

interface VerdictOverlayProps {
  /** Display name of the winning model, or null when hidden. */
  winner: string | null;
  /** Called after the banner fully exits. */
  onDone: () => void;
}

/**
 * The courtroom verdict banner. Pinned strictly to the TOP-CENTER of the
 * viewport (fixed top, horizontally centered) — it never renders elsewhere.
 */
export const VerdictOverlay: React.FC<VerdictOverlayProps> = ({ winner, onDone }) => {
  const [leaving, setLeaving] = useState(false);
  const timerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  useEffect(() => {
    if (!winner) return;
    setLeaving(false);
    timerRef.current = setTimeout(() => setLeaving(true), 2600);
    return () => {
      if (timerRef.current) clearTimeout(timerRef.current);
    };
  }, [winner]);

  if (!winner) return null;

  return (
    <div
      className={`fixed top-0 left-1/2 z-[100] pointer-events-none ${leaving ? 'verdict-out' : 'verdict-in'}`}
      onAnimationEnd={(e) => {
        if (leaving && e.target === e.currentTarget) onDone();
      }}
    >
      <div className="flex items-center gap-3 pl-4 pr-5 py-2.5 rounded-b-xl bg-gradient-to-r from-amber-950/90 via-[#14110a]/95 to-amber-950/90 border border-t-0 border-amber-500/50 shadow-2xl shadow-amber-900/30 backdrop-blur-md">
        <GavelEmblem strike className="w-10 h-10 shrink-0 drop-shadow-[0_2px_6px_rgba(251,191,36,0.35)]" />
        <div className="leading-tight">
          <div className="text-[10px] font-mono font-bold uppercase tracking-[0.2em] text-amber-400">
            Order Passed — Verdict Rendered
          </div>
          <div className="text-sm font-mono font-bold text-amber-100 truncate max-w-[320px]" title={winner}>
            {winner}
          </div>
        </div>
        <ScalesOfJustice sway className="w-8 h-8 shrink-0 opacity-80" />
      </div>
    </div>
  );
};
