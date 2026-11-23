import React from 'react';
import { ColumnCard } from './ColumnCard';
import { Execution, ModelTarget, ProviderStatus } from '../../types';

interface ExecutionColumnsProps {
  targets: ModelTarget[];
  executions: Execution[];
  streamMap: Record<number, string>;
  providers: ProviderStatus[];
  onUpdateTarget: (index: number, updated: Partial<ModelTarget>) => void;
  onRemoveColumn: (index: number) => void;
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
  onRemoveColumn,
  onInspect,
  onStop,
  onRetry,
}) => {
  return (
    <div className="flex-1 overflow-x-auto p-4 flex gap-4 min-h-0 bg-[#0d0f17]">
      {targets.map((target, idx) => {
        // Match execution by column_index or index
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
            onRemoveColumn={onRemoveColumn}
            onInspect={onInspect}
            onStop={onStop}
            onRetry={onRetry}
            canRemove={targets.length > 1}
          />
        );
      })}
    </div>
  );
};
