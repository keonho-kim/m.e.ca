// Purpose: Reconcile execution preferences and individual Swarm rows with cached conversation state.
// Pattern: Session-scoped event projection with snapshot recovery on a gap.
// Usage: Event delivery and settings replies use the same preference projection.
// Related: webui/src/pages/workspace/api/event-cache.ts, webui/src/pages/workspace/api/queries.ts.
import { invalidate } from '@/pages/workspace/api/cache-refresh';
import { stateOptions } from '@/pages/workspace/api/queries';
import { olderCursor } from '@/pages/workspace/api/snapshots';
import { type Target, useWorkspaceStore } from '@/pages/workspace/model/store';
import { initialActivity, type Job } from '@/pages/workspace/model/swarm';
import { call, type EventJson, queries, type SnapshotJson } from '@/shared/api';

type Preferences = NonNullable<EventJson['preferences']>;

export function applyPreferences(target: Target, preferences: Preferences, cursor?: string) {
  const { team = false, swarm = false, swarmConcurrency } = preferences;
  if (swarmConcurrency) {
    queries.setQueriesData<SnapshotJson>(
      { queryKey: ['state'], predicate: (q) => q.queryKey.length === 3 },
      (old) =>
        old && !olderCursor(cursor, old.cursor) && old.swarmConcurrency !== swarmConcurrency
          ? { ...old, swarmConcurrency, cursor: cursor ?? old.cursor }
          : old
    );
  }
  queries.setQueryData<SnapshotJson>(stateOptions(target).queryKey, (old) => {
    if (!old || olderCursor(cursor, old.cursor) || (!!old.team === team && !!old.swarm === swarm))
      return old;
    return {
      ...old,
      cursor: cursor ?? old.cursor,
      team,
      swarm,
      assignments: !!old.swarm === swarm ? old.assignments : [],
    };
  });
}

export async function savePreferences(target: Target, patch: Preferences) {
  try {
    const { state } = await call(target.workspace, {
      setSettings: { sessionId: target.session, ...patch },
    });
    applyPreferences(
      target,
      {
        team: state.team,
        swarm: state.swarm,
        swarmConcurrency: patch.swarmConcurrency === undefined ? undefined : state.swarmConcurrency,
      },
      state.cursor
    );
  } catch (error) {
    // A failed reply may follow a committed session change.
    invalidate(stateOptions(target).queryKey);
    throw error;
  }
}

export function applyAssignments(target: Target, event: EventJson) {
  const key = stateOptions(target).queryKey;
  const update = event.assignmentUpdate;
  const rows = update?.rows;
  const old = queries.getQueryData<SnapshotJson>(key);
  if (!old || olderCursor(event.cursor, old.cursor)) return;
  if (!rows?.length || !old.swarm) {
    invalidate(key);
    return;
  }
  if (update?.replace) {
    publishActivity(target, rows);
    queries.setQueryData(key, {
      ...old,
      cursor: event.cursor ?? old.cursor,
      assignments: rows,
    });
    return;
  }
  const row = rows[0];
  const current = old.assignments;
  const index = current?.findIndex((item) => item.id === row?.id) ?? -1;
  const previous = current?.[index];
  if (!previous || !row?.revision || row.revision > (previous.revision ?? 0) + 1) {
    invalidate(key);
    return;
  }
  if (row.revision <= (previous.revision ?? 0)) return;
  const assignments = current.slice();
  assignments[index] = { ...row, title: previous.title };
  publishActivity(target, current, index, assignments[index], event.occurredAt);
  queries.setQueryData(key, { ...old, cursor: event.cursor ?? old.cursor, assignments });
}

const activityLimit = 48;

// Append each accepted revision before React can coalesce consecutive updates.
function publishActivity(target: Target, rows: Job[], slot = 0, row?: Job, at?: string) {
  const { selection, swarmLog, set } = useWorkspaceStore.getState();
  const batch = rows[0]?.id;
  if (!batch || target.workspace !== selection.workspace || target.session !== selection.session)
    return;
  const entries = row && swarmLog?.batch === batch ? swarmLog.entries : initialActivity(rows);
  if (!row) {
    set({ swarmLog: { batch, entries } });
    return;
  }
  const stamp = at ? new Date(at) : new Date();
  const time = stamp.toTimeString().slice(0, 8);
  set({ swarmLog: { batch, entries: [...entries.slice(1 - activityLimit), { row, slot, time }] } });
}
