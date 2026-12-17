// Purpose: Present every settings command and navigation shortcut in one scoped modal.
// Pattern: Stateful settings surface with explicit per-page saves.
// Usage: The sidebar gear and composer commands open the same Settings component.
// Related: webui/src/pages/workspace/ui/settings/model-form.tsx, webui/src/pages/workspace/ui/settings/execution-settings.tsx.

import { AlertDialog } from '@astryxdesign/core/AlertDialog';
import { Dialog, DialogHeader } from '@astryxdesign/core/Dialog';
import { useMediaQuery } from '@astryxdesign/core/hooks';
import { HStack, Layout, LayoutContent, LayoutPanel, VStack } from '@astryxdesign/core/Layout';
import { Text } from '@astryxdesign/core/Text';
import { lazy, Suspense, useCallback, useEffect, useState } from 'react';
import { type Target, useWorkspaceStore } from '@/pages/workspace/model/store';
import type { WorkspaceState } from '@/pages/workspace/model/types';
import { useComposerSession } from '@/pages/workspace/model/use-composer-session';
import { ExecutionSettings } from '@/pages/workspace/ui/settings/execution-settings';
import { ModelForm } from '@/pages/workspace/ui/settings/model-form';
import { SettingsFooter } from '@/pages/workspace/ui/settings/settings-actions';
import { SettingsNavigation } from '@/pages/workspace/ui/settings/settings-navigation';
import { useLocale } from '@/shared/i18n';

const MCPSettings = lazy(() => import('@/pages/workspace/ui/settings/mcp-settings'));
export default function Settings({
  settings,
  onCreated,
}: {
  onCreated: (next: Target) => void;
  settings: NonNullable<WorkspaceState['settings']>;
}) {
  const t = useLocale();
  const compact = useMediaQuery('(max-width: 900px)');
  const [tab, setTab] = useState(settings.tab),
    [dirty, setDirty] = useState(false),
    [discard, setDiscard] = useState(false);
  const [footer, setFooter] = useState<HTMLElement | null>(null);
  const [busy, setBusy] = useState(false);
  const [modelBusy, setModelBusy] = useState(false);
  const [executionDirty, setExecutionDirty] = useState(false);
  const target = settings.target;
  const prepareSession = useComposerSession(target, (next) => {
    useWorkspaceStore.getState().set({ settings: { tab: 'execution', target: next } });
    onCreated(next);
  });
  const onSaved = useCallback(() => {
    if (!executionDirty) useWorkspaceStore.getState().set({ settings: null });
  }, [executionDirty]);
  const onDirty = useCallback((value: boolean) => setDirty(value), []);
  useEffect(() => {
    if (!dirty && !executionDirty) return;
    const warn = (event: BeforeUnloadEvent) => {
      event.preventDefault();
    };
    window.addEventListener('beforeunload', warn);
    return () => window.removeEventListener('beforeunload', warn);
  }, [dirty, executionDirty]);
  const close = () => {
    if (busy || modelBusy) return;
    if (dirty || executionDirty) setDiscard(true);
    else useWorkspaceStore.getState().set({ settings: null });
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
        <SettingsFooter value={footer}>
          <Layout
            footer={<HStack ref={setFooter} justify="end" />}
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
                <ExecutionSettings
                  prepareSession={prepareSession}
                  target={target}
                  active={tab === 'execution'}
                  onBusy={setBusy}
                  onDirty={setExecutionDirty}
                />
              </LayoutContent>
            }
          />
        </SettingsFooter>
      </Dialog>
      {discard && (
        <AlertDialog
          isOpen={discard}
          onOpenChange={setDiscard}
          title={t('dirty')}
          description={t(executionDirty ? 'error_draft_changed' : 'unsavedModel')}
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
