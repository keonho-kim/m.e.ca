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
import { Recovery } from '@/shared/ui/recovery';

const loadWorkspace = () => import('@/pages/workspace');
const LazyWorkspace = lazy(loadWorkspace);
export function App() {
  const connected = useServerSession((s) => s.connected);
  const [restored, setRestored] = useState<Awaited<ReturnType<typeof loadWorkspace>>>();
  const WorkspaceShell = restored?.default ?? LazyWorkspace;
  const [startup, setStartup] = useState<'checking' | 'preparing' | 'ready'>('checking');
  const [opened, setOpened] = useState(false);
  useEffect(() => {
    if (connected) setOpened(true);
  }, [connected]);
  useEffect(() => {
    const controller = new AbortController();
    void hasBrowserSession(controller.signal)
      .then((authenticated) => {
        if (!authenticated || controller.signal.aborted) return null;
        setStartup('preparing');
        // Mount the resolved component directly so restoration never suspends a second time.
        return Promise.all([
          loadWorkspace().catch(() => ({ default: Recovery })),
          call('', { capabilities: {} }, controller.signal),
        ]);
      })
      .then((result) => {
        if (!result || controller.signal.aborted) return;
        const [workspace, reply] = result;
        setRestored(workspace);
        queries.setQueryData(['capabilities'], reply.capabilities);
        return establishSession(reply.capabilities.language ?? 'auto');
      })
      .catch(() => {})
      .finally(() => {
        // Keep the visible startup view while the connection form's chunk loads.
        if (!controller.signal.aborted) startTransition(() => setStartup('ready'));
      });
    return () => controller.abort();
  }, []);
  const loading = <ConnectionLoading checking={startup === 'checking'} />;
  return (
    <>
      {startup === 'ready' && (connected || opened) && (
        <VStack hidden={!connected} gap={4}>
          <Suspense fallback={loading}>
            <WorkspaceShell />
          </Suspense>
        </VStack>
      )}
      {/* Keep the boundary mounted while checking, so revealing the form needs no new fallback. */}
      <Suspense fallback={loading}>
        {startup !== 'ready' ? loading : !connected ? <Login /> : null}
      </Suspense>
    </>
  );
}
