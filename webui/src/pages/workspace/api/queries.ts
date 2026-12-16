// Purpose: Define workspace query identities and invalidate related server projections.
// Pattern: TanStack Query ownership and cancellation.
// Usage: Sidebar, conversation and settings share these keys.
// Related: webui/src/shared/api/client.ts, webui/src/pages/workspace/model/store.ts.

import { invalidate } from '@/pages/workspace/api/cache-refresh';
import { olderCursor, readSnapshot, snapshotMetadata } from '@/pages/workspace/api/snapshots';
import type { Target } from '@/pages/workspace/model/store';
import { call, queries, type SnapshotJson } from '@/shared/api';

export const capabilitiesOptions = {
  queryKey: ['capabilities'],
  queryFn: async ({ signal }: { signal: AbortSignal }) =>
    (await call('', { capabilities: {} }, signal)).capabilities,
};

export const workspaceOptions = () => ({
  queryKey: ['workspaces'],
  queryFn: async ({ signal }: { signal: AbortSignal }) =>
    (await call('', { listWorkspaces: {} }, signal)).workspaces,
});
export const stateOptions = (target: Target) => {
  const queryKey = ['state', target.workspace, target.session];
  return {
    queryKey,
    queryFn: async ({ signal }: { signal: AbortSignal }) => {
      const snapshot = snapshotMetadata(await readSnapshot(target, signal));
      const current = queries.getQueryData<SnapshotJson>(queryKey);
      // A read started before a live assignment or settings change may finish last.
      if (!current || !olderCursor(snapshot.cursor, current.cursor)) return snapshot;
      const { cursor, swarm, team, swarmConcurrency, assignments } = current;
      return {
        ...snapshot,
        cursor,
        swarm,
        team,
        swarmConcurrency,
        assignments,
      };
    },
  };
};
export const defaultModelOptions = {
  queryKey: ['state', 'default-model'],
  queryFn: async ({ signal }: { signal: AbortSignal }) =>
    (await call('', { state: { defaultModel: true } }, signal)).state,
};
export function changed(target: Target) {
  invalidate(['state', target.workspace, target.session]);
  invalidate(['sessions', target.workspace]);
  invalidate(['workspaces']);
}
