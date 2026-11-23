import React from 'react';
import { ColumnCard } from './ColumnCard';
import { Execution, ModelTarget, ProviderStatus } from '../../types';

interface ExecutionColumnsProps {
  targets: ModelTarget[];
  executions: Execution[];
  streamMap: Record<number, string>;
  providers: ProviderStatus[];
  onUpdateTarget: (index: number, updated: Partial<ModelTarget>) => void;
  onInspect: (index: number) => void;
  onStop: (executionId: string) => void;
  onRetry: (executionId: string) => void;
}

export const ExecutionColumns: React.FC<ExecutionColumnsProps> = ({
  targets,
  executions,
  streamMap,
  providers,
  onUpdateTarget,
  onInspect,
  onStop,
  onRetry,
}) => {
  return (
    <div className="flex-1 w-full h-full flex divide-x divide-zinc-800/80 border-t border-zinc-800/60 overflow-hidden bg-transparent">
      {targets.map((target, idx) => {
        const exec = executions.find((e) => e.column_index === idx);
        return (
          <ColumnCard
            key={idx}
            index={idx}
            target={target}
            execution={exec}
            streamText={streamMap[idx] || ''}
            providers={providers}
            onUpdateTarget={onUpdateTarget}
            onInspect={onInspect}
            onStop={onStop}
            onRetry={onRetry}
          />
        );
      })}
    </div>
  );
};
