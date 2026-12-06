// Purpose: Publish unsaved-work warnings only when draft, queue or editor ownership changes.
// Pattern: Workspace-store adapter to the page-owned reload warning.
// Usage: WorkspaceShell subscribes on mount and releases the subscription on unmount.
// Related: webui/src/pages/workspace/model/store.ts, webui/src/shared/lib/reload/index.ts.
import { useWorkspaceStore } from '@/pages/workspace/model/store';
import { setReloadWarning } from '@/shared/lib/reload';

export function observeUnsavedWork() {
  const update = () => {
    const state = useWorkspaceStore.getState();
    setReloadWarning(
      state.fileDirty ||
        Object.values(state.inputs).some(
          (input) => input.text.length > 0 || input.files.length > 0
        ) ||
        Object.values(state.queues).some((queue) => queue.length > 0)
    );
  };
  update();
  return useWorkspaceStore.subscribe((state, previous) => {
    if (
      state.fileDirty !== previous.fileDirty ||
      state.inputs !== previous.inputs ||
      state.queues !== previous.queues
    )
      update();
  });
}
