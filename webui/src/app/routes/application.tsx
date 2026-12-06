// Purpose: Restore authentication before loading the workspace or connection form.
// Pattern: Lazy browser composition root.
// Usage: TanStack Router mounts App for every embedded UI route.
// Related: webui/src/pages/workspace/ui/workspace-page.tsx, webui/src/pages/connect/ui/connection-loading.tsx.

import { VStack } from '@astryxdesign/core/Layout';
import { lazy, Suspense, startTransition, useEffect, useState } from 'react';
import { establishSession, useServerSession } from '@/entities/server-session';
import { hasBrowserSession } from '@/features/server-access';
import { ConnectionLoading, Login } from '@/pages/connect';
import { call, queries } from '@/shared/api';

const loadWorkspace = () => import('@/pages/workspace');
const WorkspaceShell = lazy(loadWorkspace);
export function App() {
  const connected = useServerSession((s) => s.connected);
  const [checking, setChecking] = useState(true);
  const [opened, setOpened] = useState(false);
  useEffect(() => {
    if (connected) setOpened(true);
  }, [connected]);
  useEffect(() => {
    const controller = new AbortController();
    void hasBrowserSession(controller.signal)
      .then((authenticated) => {
        if (!authenticated || controller.signal.aborted) return null;
        // Authentication is already established. Load code alongside metadata
        // rather than adding another serial network boundary to startup.
        void loadWorkspace().catch(() => {});
        return call('', { capabilities: {} }, controller.signal);
      })
      .then((reply) => {
        if (!reply) return;
        if (!controller.signal.aborted && reply.capabilities)
          queries.setQueryData(['capabilities'], reply.capabilities);
        if (!controller.signal.aborted) establishSession(reply.capabilities?.language ?? 'auto');
      })
      .catch(() => {})
      .finally(() => {
        // Keep the visible startup view while the connection form's chunk loads.
        if (!controller.signal.aborted) startTransition(() => setChecking(false));
      });
    return () => controller.abort();
  }, []);
  const loading = <ConnectionLoading checking={checking} />;
  return (
    <>
      {!checking && (connected || opened) && (
        <VStack hidden={!connected} gap={4}>
          <Suspense fallback={loading}>
            <WorkspaceShell />
          </Suspense>
        </VStack>
      )}
      {/* Keep the boundary mounted while checking, so revealing the form needs no new fallback. */}
      <Suspense fallback={loading}>{checking ? loading : !connected ? <Login /> : null}</Suspense>
    </>
  );
}
