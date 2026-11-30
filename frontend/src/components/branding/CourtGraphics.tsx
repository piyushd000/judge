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
      <linearGradient id="jGold" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stopColor="#fde68a" />
        <stop offset="45%" stopColor="#f59e0b" />
        <stop offset="100%" stopColor="#92400e" />
      </linearGradient>
      <linearGradient id="jGoldDark" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stopColor="#d97706" />
        <stop offset="100%" stopColor="#78350f" />
      </linearGradient>
    </defs>

    {/* Soft floor shadow */}
    <ellipse cx="32" cy="60" rx="15" ry="2.2" fill="#000" opacity="0.45" />

    {/* Stepped base */}
    <rect x="19" y="55.5" width="26" height="3.2" rx="1.6" fill="url(#jGoldDark)" />
    <rect x="23.5" y="51.5" width="17" height="4.4" rx="2" fill="url(#jGold)" />
    <rect x="24.5" y="51.5" width="15" height="1.4" rx="0.7" fill="#fde68a" opacity="0.35" />

    {/* Pillar + capital */}
    <rect x="30.4" y="14" width="3.2" height="38" rx="1.4" fill="url(#jGold)" />
    <rect x="27.5" y="13" width="9" height="2.6" rx="1.3" fill="url(#jGoldDark)" />
    <circle cx="32" cy="9.6" r="2.8" fill="url(#jGold)" />
    <circle cx="32" cy="9.6" r="1" fill="#fde68a" opacity="0.8" />

    {/* Beam + hangers + pans (sway group) */}
    <g
      className={sway ? 'scales-sway' : ''}
      style={sway ? { transformBox: 'fill-box', transformOrigin: '50% 0%' } : undefined}
    >
      {/* Beam */}
      <rect x="6" y="11" width="52" height="2.7" rx="1.35" fill="url(#jGold)" />
      {/* Beam end knobs + center medallion */}
      <circle cx="6.6" cy="12.35" r="2.1" fill="url(#jGoldDark)" />
      <circle cx="57.4" cy="12.35" r="2.1" fill="url(#jGoldDark)" />
      <circle cx="32" cy="12.35" r="2.3" fill="url(#jGoldDark)" />

      {/* Left pan: chain links + bowl */}
      <line x1="6.6" y1="14.5" x2="3.2" y2="31.5" stroke="#d97706" strokeWidth="1.2" strokeDasharray="2.4 1.7" />
      <line x1="6.6" y1="14.5" x2="10.8" y2="31.5" stroke="#d97706" strokeWidth="1.2" strokeDasharray="2.4 1.7" />
      <line x1="0.6" y1="31.5" x2="13.4" y2="31.5" stroke="#fbbf24" strokeWidth="1.6" />
      <path d="M0.6 31.5 A 6.4 6.4 0 0 0 13.4 31.5 Z" fill="url(#jGold)" opacity="0.95" />

      {/* Right pan: chain links + bowl */}
      <line x1="57.4" y1="14.5" x2="53.2" y2="31.5" stroke="#d97706" strokeWidth="1.2" strokeDasharray="2.4 1.7" />
      <line x1="57.4" y1="14.5" x2="60.8" y2="31.5" stroke="#d97706" strokeWidth="1.2" strokeDasharray="2.4 1.7" />
      <line x1="50.6" y1="31.5" x2="63.4" y2="31.5" stroke="#fbbf24" strokeWidth="1.6" />
      <path d="M50.6 31.5 A 6.4 6.4 0 0 0 63.4 31.5 Z" fill="url(#jGold)" opacity="0.95" />
    </g>
  </svg>
);

export const GavelEmblem: React.FC<GraphicProps> = ({ className = '', strike = false }) => (
  <svg viewBox="0 0 64 64" fill="none" className={className} aria-hidden="true">
    <defs>
      <linearGradient id="gWood" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0%" stopColor="#b45309" />
        <stop offset="55%" stopColor="#854d0e" />
        <stop offset="100%" stopColor="#5c3a0a" />
      </linearGradient>
      <linearGradient id="gCap" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stopColor="#fcd34d" />
        <stop offset="100%" stopColor="#b45309" />
      </linearGradient>
      <linearGradient id="gBlock" x1="0" y1="0" x2="0" y2="1">
        <stop offset="0%" stopColor="#92610f" />
        <stop offset="100%" stopColor="#5c3a0a" />
      </linearGradient>
    </defs>

    {/* Soft floor shadow */}
    <ellipse cx="29" cy="61.5" rx="19" ry="2" fill="#000" opacity="0.45" />

    {/* Sound block (strike plate) with lit top face */}
    <rect x="14" y="53.5" width="30" height="6" rx="2.2" fill="url(#gBlock)" />
    <rect x="17" y="49.5" width="24" height="4.5" rx="1.8" fill="url(#gWood)" />
    <rect x="18.5" y="50.2" width="21" height="1.3" rx="0.65" fill="#fcd34d" opacity="0.35" />

    {/* Gavel (animated wrapper for strike) */}
    <g
      className={strike ? 'gavel-strike' : ''}
      style={strike ? { transformBox: 'fill-box', transformOrigin: '90% 42%' } : undefined}
    >
      <g transform="rotate(-38 30 30)">
        {/* Handle with grip cap */}
        <rect x="31" y="27.2" width="24.5" height="5.6" rx="2.8" fill="url(#gWood)" />
        <rect x="48" y="26.6" width="8" height="6.8" rx="2.4" fill="url(#gCap)" />
        <rect x="33" y="28.4" width="14" height="1.2" rx="0.6" fill="#fde68a" opacity="0.3" />

        {/* Head barrel */}
        <rect x="16.5" y="12" width="15.5" height="36" rx="6.8" fill="url(#gWood)" />
        {/* Head caps */}
        <rect x="16.5" y="12" width="15.5" height="7.2" rx="3.6" fill="url(#gCap)" />
        <rect x="16.5" y="40.8" width="15.5" height="7.2" rx="3.6" fill="url(#gCap)" />
        {/* Center band where the handle meets */}
        <rect x="16.5" y="26.6" width="15.5" height="6.8" fill="#78350f" opacity="0.85" />
        {/* Sheen highlight */}
        <rect x="18.6" y="14.5" width="2.2" height="31" rx="1.1" fill="#fde68a" opacity="0.28" />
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
