// Purpose: Verify live-output memory bounds and the history handoff without final-response flicker.
// Pattern: Pure presentation contract tests.
// Usage: bun test src/pages/workspace/model/stream-projection.test.ts.
// Related: webui/src/pages/workspace/model/stream-projection.ts, webui/src/shared/lib/utf8/index.ts.
import { expect, test } from 'bun:test';
import type { WorkspaceState } from '@/pages/workspace/model/store';
import { useWorkspaceStore } from '@/pages/workspace/model/store';
import { applyEvents } from '@/pages/workspace/model/stream-projection';
import { trimTasks } from '@/pages/workspace/model/task-state';

test('a completed draft remains visible until durable history takes over', () => {
  let state = {
    selection: { workspace: 'w', session: 's' },
    drafts: {},
    tasks: {},
    events: [],
    approvals: [],
    historyRevision: 0,
  } as unknown as WorkspaceState;
  state = {
    ...state,
    ...applyEvents(state, [
      {
        workspaceId: 'w',
        sessionId: 's',
        taskId: 't',
        kind: 'assistant_delta',
        message: { role: 'assistant', text: 'final answer' },
      },
    ]).state,
  };
  state = {
    ...state,
    ...applyEvents(state, [
      {
        workspaceId: 'w',
        sessionId: 's',
        taskId: 't',
        kind: 'request_finished',
        status: 'answered',
      },
    ]).state,
  };
  expect(state.drafts['t/']?.text).toBe('final answer');
  expect(state.drafts['t/']?.doneRevision).toBe(1);
  state = {
    ...state,
    ...applyEvents(state, [
      {
        workspaceId: 'elsewhere',
        sessionId: 's',
        taskId: 'other',
        kind: 'assistant_delta',
        message: { role: 'assistant', text: 'never retain' },
      },
    ]).state,
  };
  expect(Object.keys(state.drafts)).toEqual(['t/']);
});
test('a streamed draft releases text beyond the display window', () => {
  const state = {
    selection: { workspace: 'w', session: 's' },
    drafts: {},
    tasks: {},
    events: [],
    approvals: [],
    historyRevision: 0,
  } as unknown as WorkspaceState;
  const result = applyEvents(state, [
    {
      workspaceId: 'w',
      sessionId: 's',
      taskId: 't',
      kind: 'assistant_delta',
      message: { role: 'assistant', text: 'a'.repeat(256 * 1024) },
    },
  ]).state;
  expect(result.drafts?.['t/']?.text.length).toBe(128 * 1024);
  expect(result.drafts?.['t/']?.truncated).toBe(true);
});

test('display limits never retain one half of a Unicode surrogate pair', () => {
  const state = {
    ...useWorkspaceStore.getInitialState(),
    selection: { workspace: 'w', session: 's' },
  };
  const result = applyEvents(state, [
    {
      workspaceId: 'w',
      sessionId: 's',
      taskId: 't',
      kind: 'assistant_delta',
      message: {
        role: 'assistant',
        text: 'x😀' + 'a'.repeat(128 * 1024 - 1),
        thinking: 'x😀' + 'b'.repeat(128 * 1024 - 1),
      },
    },
  ]).state;
  const draft = result.drafts?.['t/'];
  expect(draft?.text).toBe('a'.repeat(128 * 1024 - 1));
  expect(draft?.thinking).toBe('b'.repeat(128 * 1024 - 1));
});

test('final usage remains available after durable history releases live activity', () => {
  const state = {
    selection: { workspace: 'w', session: 's' },
    drafts: {},
    tasks: {},
    events: [],
    approvals: [],
    historyRevision: 0,
    statistics: null,
  } as unknown as WorkspaceState;
  const projected = applyEvents(state, [
    {
      workspaceId: 'w',
      sessionId: 's',
      taskId: 't',
      kind: 'request_finished',
      status: 'answered',
      statistics: { usage: { input: '7', output: '5' } },
    },
  ]).state;
  expect({ ...projected, events: [] }.statistics?.usage?.output).toBe('5');
});

test('delta compaction preserves generation reset ordering', () => {
  const state = {
    ...useWorkspaceStore.getInitialState(),
    selection: { workspace: 'w', session: 's' },
  };
  const base = { workspaceId: 'w', sessionId: 's', taskId: 't' };
  const result = applyEvents(state, [
    {
      ...base,
      kind: 'assistant_delta',
      generation: '1',
      message: { role: 'assistant', text: 'a' },
    },
    {
      ...base,
      kind: 'assistant_delta',
      generation: '1',
      message: { role: 'assistant', text: 'b' },
    },
    { ...base, kind: 'draft_reset', generation: '2' },
    {
      ...base,
      kind: 'assistant_delta',
      generation: '2',
      message: { role: 'assistant', text: 'c' },
    },
    {
      ...base,
      kind: 'assistant_delta',
      generation: '2',
      message: { role: 'assistant', text: 'd' },
    },
  ]).state;
  expect(result.drafts?.['t//1']?.text).toBe('ab');
  expect(result.drafts?.['t/']?.text).toBe('cd');
});
test('terminal cache eviction protects accepted and canceling work', () => {
  const tasks = Object.fromEntries(
    Array.from({ length: 1025 }, (_, i) => [
      String(i),
      {
        id: String(i),
        workspace: 'w',
        session: String(i),
        status: i === 0 ? 'accepted' : i === 1 ? 'canceling' : 'answered',
      },
    ])
  );
  trimTasks(tasks);
  expect(tasks['0']?.status).toBe('accepted');
  expect(tasks['1']?.status).toBe('canceling');
  expect(Object.keys(tasks)).toHaveLength(1024);
});

test('interleaved deltas preserve statistics and generation changes for each source', () => {
  const state = {
    ...useWorkspaceStore.getInitialState(),
    selection: { workspace: 'w', session: 's' },
  };
  const delta = {
    kind: 'assistant_delta',
    workspaceId: 'w',
    sessionId: 's',
    taskId: 't',
    generation: '1',
  };
  const result = applyEvents(state, [
    {
      ...delta,
      agent: 'a',
      message: { role: 'assistant', text: 'first' },
      statistics: { usage: { output: '4' } },
    },
    { ...delta, agent: 'a', message: { role: 'assistant', text: ' follows' } },
    { ...delta, agent: 'b', message: { role: 'assistant', thinking: 'inspect' } },
    { ...delta, agent: 'a', generation: '2', message: { role: 'assistant', text: 'new' } },
    { ...delta, agent: 'b', message: { role: 'assistant', thinking: ' safely' } },
    { ...delta, agent: 'a', generation: '1', message: { role: 'assistant', text: 'replacement' } },
    { ...delta, agent: 'b', reset: true, message: { role: 'assistant', thinking: 'reset' } },
    { ...delta, agent: 'a', message: { role: 'assistant', text: ' kept' } },
  ]).state;
  expect(result.statistics?.usage?.output).toBe('4');
  expect(result.drafts?.['t/a']?.text).toBe('replacement kept');
  expect(result.drafts?.['t/b']?.thinking).toBe('reset');
});

test('a history receipt drops settled text without discarding activity from the running request', () => {
  const previous = useWorkspaceStore.getState();
  const target = { workspace: 'w', session: 's' };
  const tool = { kind: 'tool_succeeded', workspaceId: 'w', sessionId: 's', taskId: 't' };
  try {
    useWorkspaceStore.setState({
      ...useWorkspaceStore.getInitialState(),
      selection: target,
      tasks: { t: { id: 't', ...target, status: 'running' } },
      events: [tool],
      drafts: {
        't//1': {
          task: 't',
          agent: '',
          generation: '1',
          text: 'Saved response',
          thinking: '',
          truncated: false,
          doneRevision: 1,
        },
      },
    });
    useWorkspaceStore.getState().acknowledgeHistory(target, 0, { through: '0' });
    expect(useWorkspaceStore.getState().drafts['t//1']).toBeDefined();
    useWorkspaceStore.getState().acknowledgeHistory(target, 1, { through: '0' });
    expect(useWorkspaceStore.getState().drafts['t//1']).toBeUndefined();
    expect(useWorkspaceStore.getState().events).toEqual([tool]);
  } finally {
    useWorkspaceStore.setState(previous);
  }
});

test('an active request keeps its display group between generations and after live tool handoff', () => {
  let state = {
    selection: { workspace: 'w', session: 's' },
    drafts: {},
    tasks: {},
    events: [],
    approvals: [],
    historyRevision: 0,
  } as unknown as WorkspaceState;
  const base = { workspaceId: 'w', sessionId: 's', taskId: 't' };
  state = {
    ...state,
    ...applyEvents(state, [
      { ...base, kind: 'request_started' },
      { ...base, kind: 'draft_reset', generation: '1', presentation: 'scope.00000000000000000001' },
    ]).state,
  };
  expect(state.tasks.t?.presentationGroup).toBe('scope');
  const next = applyEvents(state, [
    {
      ...base,
      kind: 'tool_started',
      presentation: 'scope.00000000000000000002',
      tool: { executionId: 'call', name: 'inspect' },
    },
  ]).state;
  expect((next.tasks ?? state.tasks).t?.presentationGroup).toBe('scope');
});

test('a provider retry replaces its unfinished draft instead of retaining an unsaved attempt', () => {
  const state = {
    ...useWorkspaceStore.getInitialState(),
    selection: { workspace: 'w', session: 's' },
  };
  const base = { workspaceId: 'w', sessionId: 's', taskId: 't' };
  const result = applyEvents(state, [
    {
      ...base,
      kind: 'assistant_delta',
      generation: '1',
      message: { role: 'assistant', text: 'Abandoned' },
    },
    { ...base, kind: 'draft_reset', generation: '2', measurement: { attempt: 2 } },
  ]).state;
  expect(result.drafts?.['t//1']).toBeUndefined();
  expect(result.drafts?.['t/']?.text).toBe('');
});

test('redaction replacement keeps only one draft for the same display identity', () => {
  const state = {
    ...useWorkspaceStore.getInitialState(),
    selection: { workspace: 'w', session: 's' },
  };
  const base = {
    workspaceId: 'w',
    sessionId: 's',
    taskId: 't',
    presentation: 'scope.00000000000000000001',
  };
  const result = applyEvents(state, [
    {
      ...base,
      kind: 'assistant_delta',
      generation: '1',
      message: { role: 'assistant', text: 'Old projection' },
    },
    { ...base, kind: 'draft_reset', generation: '2' },
    {
      ...base,
      kind: 'assistant_delta',
      generation: '2',
      message: { role: 'assistant', text: 'Masked projection' },
    },
  ]).state;
  expect(Object.values(result.drafts ?? {}).map((d) => d.text)).toEqual(['Masked projection']);
});

test('history acknowledgement releases a steer echo while the task keeps running', () => {
  const previous = useWorkspaceStore.getState();
  const target = { workspace: 'w', session: 's' };
  const event = {
    kind: 'user_message',
    taskId: 't',
    presentation: 'scope.00000000000000000001',
    message: { role: 'user', text: 'Steer' },
  };
  try {
    useWorkspaceStore.setState({
      ...useWorkspaceStore.getInitialState(),
      selection: target,
      events: [event],
      tasks: { t: { id: 't', workspace: 'w', session: 's', status: 'running' } },
    });
    useWorkspaceStore.getState().acknowledgeHistory(target, 0, {
      through: '8',
      items: [{ sequence: '8', presentation: event.presentation, message: event.message }],
    });
    expect(useWorkspaceStore.getState().events).toEqual([]);
    expect(useWorkspaceStore.getState().tasks.t?.status).toBe('running');
  } finally {
    useWorkspaceStore.setState(previous, true);
  }
});
