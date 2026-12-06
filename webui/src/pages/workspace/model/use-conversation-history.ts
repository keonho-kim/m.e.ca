// Purpose: Own bounded conversation history reads, chronological projection and durable acknowledgement.
// Pattern: Query-backed history window with stable presentation references.
// Usage: Chat owns the viewport; this hook owns its cursor, page policy and saved/live boundary.
// Related: webui/src/pages/workspace/ui/chat/chat.tsx, webui/src/pages/workspace/model/stream-slice.ts.
import { useInfiniteQuery } from '@tanstack/react-query';
import { useLayoutEffect, useMemo, useState } from 'react';
import { historyRows } from '@/pages/workspace/model/history-rows';
import { presentationGroup } from '@/pages/workspace/model/presentation-order';
import { type Target, useWorkspaceStore } from '@/pages/workspace/model/store';
import { isActiveTask } from '@/pages/workspace/model/task-state';
import { call, type HistoryItemJson, queries } from '@/shared/api';

export function useConversationHistory(target: Target) {
  const liveGroups = useWorkspaceStore((state) =>
    [
      ...new Set(
        [
          ...Object.values(state.tasks)
            .filter(
              (task) =>
                task.workspace === target.workspace &&
                task.session === target.session &&
                isActiveTask(task.status)
            )
            .map((task) => task.presentationGroup ?? ''),
          ...Object.values(state.drafts).map((draft) => presentationGroup(draft.presentation)),
          ...state.events.map((event) => presentationGroup(event.presentation)),
        ].filter(Boolean)
      ),
    ]
      .sort()
      .join(',')
  );
  const [before, showBefore] = useState('0');
  const history = useInfiniteQuery({
    queryKey: ['history', target.workspace, target.session, before],
    initialPageParam: before,
    staleTime: before === '0' ? undefined : Infinity,
    queryFn: async ({ pageParam, signal }) => {
      const clientRevision = useWorkspaceStore.getState().historyRevision;
      const reply = await call(
        target.workspace,
        { history: { sessionId: target.session, before: pageParam, limit: 32 } },
        signal
      );
      return { ...reply.history!, clientRevision };
    },
    getNextPageParam: (last) => (last.before && BigInt(last.before) > 1n ? last.before : undefined),
  });
  const items = useMemo(() => {
    const result: HistoryItemJson[] = [];
    const pages = history.data?.pages ?? [];
    // Records are already ordered within each page; reverse only the pages.
    for (let index = pages.length - 1; index >= 0; index--)
      for (const item of pages[index]?.items ?? []) result.push(item);
    return result;
  }, [history.data]);
  const split = useMemo(() => {
    if (before !== '0' || !liveGroups) return { prefix: items, tail: [] };
    const groups = new Set(liveGroups.split(','));
    const first = items.findIndex((item) =>
      groups.has(presentationGroup(item.presentation ?? item.event?.presentation))
    );
    return first < 0
      ? { prefix: items, tail: [] }
      : { prefix: items.slice(0, first), tail: items.slice(first) };
  }, [items, before, liveGroups]);
  const rows = useMemo(() => historyRows(split.prefix), [split.prefix]);
  const { completion, visibleRows } = useMemo(() => {
    const last = rows.at(-1);
    const completion = before === '0' && last && 'completion' in last ? last : undefined;
    return { completion, visibleRows: completion ? rows.slice(0, -1) : rows };
  }, [rows, before]);
  useLayoutEffect(() => {
    if (!history.data || before !== '0') return;
    const seen = history.data.pages[0]?.clientRevision;
    if (seen === undefined) return;
    useWorkspaceStore
      .getState()
      .acknowledgeHistory(target, seen, { through: history.data.pages[0]?.through, items });
  }, [history.data, before, target, items]);
  const windowFull = (history.data?.pages.length ?? 0) >= 4;
  const loadEarlier = () => {
    if (windowFull) showBefore(history.data?.pages.at(-1)?.before ?? before);
    else void history.fetchNextPage();
  };
  const showLatest = () => {
    showBefore('0');
    void queries.resetQueries({
      queryKey: ['history', target.workspace, target.session, '0'],
      exact: true,
    });
  };
  return {
    history,
    before,
    items,
    tail: split.tail,
    completion,
    visibleRows,
    windowFull,
    loadEarlier,
    showBefore,
    showLatest,
  };
}
