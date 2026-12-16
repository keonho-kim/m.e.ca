// Purpose: Project public child state and retain the latest 48 observed updates for one batch.
// Pattern: Bounded public activity for the selected batch.
// Usage: The primary board presents the current assignments and recent updates.
// Related: webui/src/pages/workspace/ui/chat/swarm-board.tsx, webui/src/pages/workspace/api/execution-state.ts.
import type { SnapshotJson } from '@/shared/api';
export const states = {
  running: ['running', 'accent'],
  queued: ['swarmQueued', 'neutral'],
  completed: ['swarmCompleted', 'success'],
  failed: ['failed', 'error'],
  blocked: ['swarmBlocked', 'warning'],
  cancelled: ['swarmCancelled', 'neutral'],
} as const;

export const phases = {
  model: 'swarmModel',
  waiting: 'swarmWaiting',
  dependency: 'swarmDependency',
  memory: 'swarmMemory',
} as const;

export type Job = NonNullable<SnapshotJson['assignments']>[number];

export type Entry = { row: Job; slot: number; time: string };

export type SwarmLog = { batch: string; entries: Entry[] };

export function initialActivity(rows: Job[]): Entry[] {
  return rows.map((row, slot) => ({ row, slot, time: row.time ?? '—' }));
}
