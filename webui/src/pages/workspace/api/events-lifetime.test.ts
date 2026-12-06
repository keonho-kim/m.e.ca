// Purpose: Verify delayed stream bodies release their timers and cannot update a closed observer.
// Pattern: Deterministic observer lifetime test over the actual batching path.
// Usage: bun test src/pages/workspace/api/events-lifetime.test.ts.
// Related: webui/src/pages/workspace/api/events.ts, webui/tests/event-stream.ts.
import { expect, test } from 'bun:test';
import { settleStream, streamClock, streamFetch, TestSocket } from '#test/event-stream';
import { observe } from '@/pages/workspace/api/events';
import { useWorkspaceStore } from '@/pages/workspace/model/store';
import { queries } from '@/shared/api';

test('closing an observer discards pending bodies and releases the batch timer', async () => {
  const original = {
    fetch: globalThis.fetch,
    socket: globalThis.WebSocket,
    state: useWorkspaceStore.getState(),
  };
  const clock = streamClock();
  const ready = Promise.withResolvers<TestSocket>();
  const target = { workspace: 'w', session: 's' };
  TestSocket.all = [];
  TestSocket.ready = ready.resolve;
  let close: (() => void) | undefined;
  try {
    queries.clear();
    useWorkspaceStore.setState({ ...useWorkspaceStore.getInitialState(), selection: target });
    globalThis.WebSocket = TestSocket as unknown as typeof WebSocket;
    globalThis.fetch = streamFetch(async () =>
      Response.json({ state: { cursor: 'epoch:1', workspaceId: 'w' } })
    );
    close = observe(target);
    const source = await ready.promise;
    await settleStream();
    const cacheTimers = clock.pending.size;
    const emit = (text: string) =>
      source.dispatchEvent(
        new MessageEvent('event', {
          data: JSON.stringify({
            event: {
              workspaceId: 'w',
              sessionId: 's',
              taskId: 't',
              agent: 'main',
              generation: '1',
              kind: 'assistant_delta',
              message: { role: 'assistant', text },
            },
          }),
        })
      );
    emit('한글🙂');
    expect(useWorkspaceStore.getState().drafts['t/main']).toBeUndefined();
    await clock.advance(32);
    expect(useWorkspaceStore.getState().drafts['t/main']).toBeUndefined();
    await clock.advance(1);
    expect(useWorkspaceStore.getState().drafts['t/main']?.text).toBe('한글🙂');
    emit('discarded');
    expect(clock.pending.size).toBe(cacheTimers + 1);
    close();
    close = undefined;
    expect(clock.pending.size).toBe(cacheTimers);
    await clock.advance(1000);
    expect(useWorkspaceStore.getState().drafts['t/main']?.text).toBe('한글🙂');
    expect(source.closed).toBe(true);
    queries.clear();
    expect(clock.pending.size).toBe(0);
  } finally {
    close?.();
    queries.clear();
    clock.restore();
    globalThis.fetch = original.fetch;
    globalThis.WebSocket = original.socket;
    useWorkspaceStore.setState(original.state);
    TestSocket.all = [];
    TestSocket.ready = () => {};
  }
});
