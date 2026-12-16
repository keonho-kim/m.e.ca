// Purpose: Present every settings command and navigation shortcut in one scoped modal.
// Pattern: Stateful settings surface with explicit per-operation saves.
// Usage: The sidebar gear and composer commands open the same Settings component.
// Related: webui/src/pages/workspace/ui/settings/model-form.tsx, webui/src/pages/workspace/ui/settings/model-fields.tsx.

import { AlertDialog } from '@astryxdesign/core/AlertDialog';
import { Banner } from '@astryxdesign/core/Banner';
import { Dialog, DialogHeader } from '@astryxdesign/core/Dialog';
import { useMediaQuery } from '@astryxdesign/core/hooks';
import { Layout, LayoutContent, LayoutPanel, VStack } from '@astryxdesign/core/Layout';
import { Switch } from '@astryxdesign/core/Switch';
import { Text } from '@astryxdesign/core/Text';
import { useQuery } from '@tanstack/react-query';
import { lazy, Suspense, useCallback, useEffect, useState } from 'react';
import { reportError } from '@/entities/server-session';
import { changed, stateOptions } from '@/pages/workspace/api/queries';
import { useWorkspaceStore } from '@/pages/workspace/model/store';
import type { WorkspaceState } from '@/pages/workspace/model/types';
import { ExecutionStatus } from '@/pages/workspace/ui/composer/execution-status';
import { ModelForm } from '@/pages/workspace/ui/settings/model-form';
import { SettingsNavigation } from '@/pages/workspace/ui/settings/settings-navigation';
import { call } from '@/shared/api';
import { useLocale } from '@/shared/i18n';
import { captureError, describeError } from '@/shared/lib/errors';

const MCPSettings = lazy(() => import('@/pages/workspace/ui/settings/mcp-settings'));
export default function Settings({
  settings,
}: {
  settings: NonNullable<WorkspaceState['settings']>;
}) {
  const t = useLocale();
  const compact = useMediaQuery('(max-width: 900px)');
  const [tab, setTab] = useState(settings.tab),
    [dirty, setDirty] = useState(false),
    [discard, setDiscard] = useState(false);
  const [busy, setBusy] = useState(false);
  const onSaved = useCallback(() => useWorkspaceStore.getState().set({ settings: null }), []);
  const [modelBusy, setModelBusy] = useState(false),
    [error, setError] = useState<Error | string>('');
  const target = settings.target,
    state = useQuery({
      ...stateOptions(target),
      enabled: tab === 'execution' && !!target.workspace,
    });
  const onDirty = useCallback((value: boolean) => setDirty(value), []);
  useEffect(() => {
    if (!dirty) return;
    const warn = (event: BeforeUnloadEvent) => {
      event.preventDefault();
    };
    window.addEventListener('beforeunload', warn);
    return () => window.removeEventListener('beforeunload', warn);
  }, [dirty]);
  const close = () => {
    if (busy || modelBusy) return;
    if (dirty) setDiscard(true);
    else useWorkspaceStore.getState().set({ settings: null });
  };
  const configure = async (team: boolean, mode: 'team' | 'swarm' = 'team') => {
    setBusy(true);
    setError('');
    try {
      await call(target.workspace, {
        setSettings: { [mode]: team, sessionId: target.session },
      });
      changed(target);
    } catch (error) {
      setError(captureError(error));
      reportError(error);
    } finally {
      setBusy(false);
    }
  };
  return (
    <>
      <Dialog
        isOpen
        onOpenChange={(open) => {
          if (!open) close();
        }}
        width={1040}
        purpose="form"
      >
        <Layout
          header={
            <VStack gap={0}>
              <DialogHeader title={t('settings')} onOpenChange={() => close()} />
              {compact && (
                <VStack paddingInline={4} paddingBlockEnd={3}>
                  <SettingsNavigation compact tab={tab} onChange={setTab} />
                </VStack>
              )}
            </VStack>
          }
          start={
            compact ? undefined : (
              <LayoutPanel width={224} padding={2}>
                <SettingsNavigation tab={tab} onChange={setTab} />
              </LayoutPanel>
            )
          }
          content={
            <LayoutContent padding={0}>
              {error && <Banner status="error" title={describeError(error, t)} />}
              <ModelForm
                active={tab === 'model'}
                onDirty={onDirty}
                onBusy={setModelBusy}
                onSaved={onSaved}
              />
              {tab === 'mcp' && (
                <Suspense fallback={<Text>{t('loading')}</Text>}>
                  <MCPSettings key={target.workspace} workspace={target.workspace} />
                </Suspense>
              )}
              <VStack hidden={tab !== 'execution'} padding={6} gap={5}>
                <Text type="label" weight="semibold">
                  {state.data?.model?.model} · {t('currentChat')}
                </Text>
                {tab === 'execution' && <ExecutionStatus target={target} />}
                <Switch
                  label="Swarm"
                  description={t('commandSwarm')}
                  value={!!state.data?.swarm}
                  isDisabled={busy || !target.session || !!state.data?.execution}
                  onChange={(enabled) => {
                    void configure(enabled, 'swarm');
                  }}
                />
                <Switch
                  label={t('team')}
                  description={t('teamHelp')}
                  value={!!state.data?.team}
                  isDisabled={busy || !target.session || !!state.data?.swarm}
                  onChange={(team) => {
                    void configure(team);
                  }}
                />
              </VStack>
            </LayoutContent>
          }
        />
      </Dialog>
      {discard && (
        <AlertDialog
          isOpen={discard}
          onOpenChange={setDiscard}
          title={t('dirty')}
          description={t('unsavedModel')}
          cancelLabel={t('keepEditing')}
          actionLabel={t('discard')}
          isActionLoading={busy || modelBusy}
          onAction={() => {
            if (!busy && !modelBusy) useWorkspaceStore.getState().set({ settings: null });
          }}
        />
      )}
    </>
  );
}
