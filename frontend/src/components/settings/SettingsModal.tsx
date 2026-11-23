import React from 'react';
import { X, Settings, Moon } from 'lucide-react';

interface SettingsModalProps {
  onClose: () => void;
}

export const SettingsModal: React.FC<SettingsModalProps> = ({ onClose }) => {
  return (
    <div className="fixed inset-0 z-50 bg-black/80 backdrop-blur-sm flex items-center justify-center p-6 select-none">
      <div className="bg-[#121520] border border-zinc-800 rounded-2xl w-full max-w-lg shadow-2xl overflow-hidden">
        {/* Header */}
        <div className="px-6 py-4 bg-[#161a28] border-b border-zinc-800 flex items-center justify-between">
          <div className="flex items-center space-x-2.5">
            <Settings className="w-4 h-4 text-indigo-400" />
            <h2 className="text-sm font-bold text-zinc-100">Preferences & Settings</h2>
          </div>
          <button
            onClick={onClose}
            className="p-1 rounded text-zinc-400 hover:text-zinc-100 hover:bg-zinc-800 transition"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Settings Body */}
        <div className="p-6 space-y-5 text-xs text-zinc-300">
          {/* Appearance */}
          <div className="space-y-2">
            <label className="font-semibold text-zinc-200 block uppercase tracking-wider text-[11px]">
              Theme & Appearance
            </label>
            <div className="flex items-center space-x-2">
              <button className="flex-1 flex items-center justify-center space-x-1.5 py-2 rounded-lg bg-zinc-800 text-zinc-100 border border-zinc-700">
                <Moon className="w-3.5 h-3.5" />
                <span>Dark Theme (Developer Default)</span>
              </button>
            </div>
          </div>

          {/* Local Data Storage */}
          <div className="space-y-2 border-t border-zinc-800/80 pt-4">
            <label className="font-semibold text-zinc-200 block uppercase tracking-wider text-[11px]">
              Local-First Storage
            </label>
            <p className="text-zinc-400 leading-relaxed">
              Judge stores session history, tokens, and model evaluations locally in SQLite at{' '}
              <code className="text-indigo-400 bg-zinc-900 px-1 py-0.5 rounded font-mono">
                data/judge.db
              </code>
              . No third-party tracking or cloud sync required.
            </p>
          </div>

          {/* Open Source License Info */}
          <div className="space-y-2 border-t border-zinc-800/80 pt-4">
            <label className="font-semibold text-zinc-200 block uppercase tracking-wider text-[11px]">
              Open-Source License
            </label>
            <div className="p-3 rounded-lg bg-[#0e111a] border border-zinc-800 space-y-1">
              <div className="flex items-center justify-between">
                <span className="font-bold text-zinc-200">Mozilla Public License 2.0 (MPL-2.0)</span>
                <span className="text-[10px] text-zinc-500 font-mono">Judge v1.0</span>
              </div>
              <p className="text-zinc-400 text-[11px]">
                Free and open-source desktop evaluation harness. API usage is billed directly by your configured AI providers.
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};
