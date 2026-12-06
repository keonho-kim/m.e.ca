// Purpose: Preserve unload protection while avoiding draft scans during unrelated stream updates.
// Pattern: Public warning and store-subscription contract tests.
// Usage: Bun runs these alongside workspace state tests.
// Related: webui/src/pages/workspace/model/unsaved-work.ts, webui/src/shared/lib/reload/index.ts.
import { afterEach, beforeEach, expect, test } from 'bun:test';
import { useWorkspaceStore } from '@/pages/workspace/model/store';
import { emptyInput } from '@/pages/workspace/model/types';
import { observeUnsavedWork } from '@/pages/workspace/model/unsaved-work';
import { setReloadWarning, watchReload } from '@/shared/lib/reload';

const releases: Array<() => void> = [];
beforeEach(() => useWorkspaceStore.setState(useWorkspaceStore.getInitialState(), true));
afterEach(() => {
  for (const release of releases.splice(0).reverse()) release();
  setReloadWarning(false);
  useWorkspaceStore.setState(useWorkspaceStore.getInitialState(), true);
});

test('stream updates do not rescan retained inputs; draft and queue changes do', () => {
  let scans = 0;
  const inputs = new Proxy(
    { 'workspace/session': emptyInput() },
    {
      ownKeys(target) {
        scans++;
        return Reflect.ownKeys(target);
      },
    }
  );
  useWorkspaceStore.getState().set({ inputs });
  releases.push(observeUnsavedWork());
  expect(scans).toBe(1);
  for (let index = 0; index < 100; index++)
    useWorkspaceStore.getState().set({ historyRevision: index, drafts: {} });
  expect(scans).toBe(1);
  useWorkspaceStore.getState().set({ queues: { 'workspace/session': [] } });
  expect(scans).toBe(2);
  useWorkspaceStore.getState().set({ inputs: new Proxy(inputs, {}) });
  expect(scans).toBe(3);
});

test('text, attachments, queues and editor changes preserve unload protection and cleanup', () => {
  const previous = Object.getOwnPropertyDescriptor(globalThis, 'window');
  const browser = new EventTarget();
  Object.defineProperty(globalThis, 'window', { configurable: true, value: browser });
  releases.push(() => {
    if (previous) Object.defineProperty(globalThis, 'window', previous);
    else Reflect.deleteProperty(globalThis, 'window');
  });
  releases.push(watchReload());
  const stop = observeUnsavedWork();
  releases.push(stop);
  const warned = () => !browser.dispatchEvent(new Event('beforeunload', { cancelable: true }));
  const state = useWorkspaceStore.getState();
  expect(warned()).toBe(false);
  state.set({ inputs: { draft: { ...emptyInput(), text: 'unsent' } } });
  expect(warned()).toBe(true);
  state.set({ inputs: { draft: { ...emptyInput(), files: [new File(['x'], 'x.png')] } } });
  expect(warned()).toBe(true);
  state.set({ inputs: {}, queues: { draft: [{ ...emptyInput(), text: 'queued', id: '1' }] } });
  expect(warned()).toBe(true);
  state.set({ queues: {}, fileDirty: true });
  expect(warned()).toBe(true);
  state.set({ fileDirty: false });
  expect(warned()).toBe(false);
  state.set({ fileDirty: true });
  stop();
  state.set({ fileDirty: false });
  // A failed workspace can unmount while independent recovery still protects its draft.
  expect(warned()).toBe(true);
});
