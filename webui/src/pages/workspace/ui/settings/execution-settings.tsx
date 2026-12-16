// Purpose: Edit and commit the active conversation's execution preferences.
// Pattern: Local draft reconciled with authoritative session state.
// Usage: Settings retains the draft when navigating between sections.
// Related: webui/src/pages/workspace/api/execution-state.ts, webui/src/pages/workspace/ui/settings/settings.tsx.

import { Banner } from '@astryxdesign/core/Banner';
import { VStack } from '@astryxdesign/core/Layout';
import { Switch } from '@astryxdesign/core/Switch';
import { Text } from '@astryxdesign/core/Text';
import { useQuery } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
import { reportError } from '@/entities/server-session';
import { savePreferences } from '@/pages/workspace/api/execution-state';
import { stateOptions } from '@/pages/workspace/api/queries';
import type { Target } from '@/pages/workspace/model/store';
import { ExecutionStatus } from '@/pages/workspace/ui/composer/execution-status';
import { SettingsActions } from '@/pages/workspace/ui/settings/settings-actions';
import { SwarmConcurrency } from '@/pages/workspace/ui/settings/swarm-concurrency';
import { useLocale } from '@/shared/i18n';
import { captureError, describeError } from '@/shared/lib/errors';
export function ExecutionSettings({
  target,
  active,
  onDirty,
  onBusy,
}: {
  target: Target;
  active: boolean;
  onDirty: (dirty: boolean) => void;
  onBusy: (busy: boolean) => void;
}) {
  const t = useLocale();
  const [draft, setDraft] = useState<{ swarm?: boolean; team?: boolean; limit?: number }>({});
  const [invalid, setInvalid] = useState(false);
  const [editing, setEditing] = useState(false);
  const [busy, setBusy] = useState(false);

  const [error, setError] = useState<Error | string>('');
  const state = useQuery({
    ...stateOptions(target),
    enabled: active && !!target.workspace,
    select: ({ model, swarm, team, swarmConcurrency, execution }) => ({
      model,
      swarm,
      team,
      swarmConcurrency,
      execution: !!execution,
    }),
  });
  const current = state.data;
  const swarm = draft.swarm ?? !!current?.swarm;
  const team = draft.team ?? !!current?.team;
  const limit = draft.limit ?? current?.swarmConcurrency;
  const modeChanged = swarm !== !!current?.swarm;
  const teamChanged = !swarm && team !== !!current?.team;
  const limitChanged = swarm && limit !== undefined && limit !== current?.swarmConcurrency;
  const executionDirty = modeChanged || teamChanged || limitChanged;

  useEffect(() => onDirty(executionDirty), [executionDirty, onDirty]);
  const saveExecution = async () => {
    if (!executionDirty || busy || !target.session) return;
    setBusy(true);
    onBusy(true);
    setError('');
    try {
      await savePreferences(target, {
        ...(modeChanged ? { swarm } : {}),
        ...(teamChanged ? { team } : {}),
        ...(limitChanged ? { swarmConcurrency: limit } : {}),
      });
      setDraft({});
    } catch (error) {
      setError(captureError(error));
      reportError(error);
    } finally {
      setBusy(false);
      onBusy(false);
    }
  };
  return (
    <VStack hidden={!active} padding={6} gap={5}>
      {error && <Banner status="error" title={describeError(error, t)} />}
      <Text type="label" weight="semibold">
        {state.data?.model?.model && `${state.data.model.model} · `}
        {t('currentChat')}
      </Text>
      {active && <ExecutionStatus target={target} />}
      <Switch
        label="Swarm"
        description={t('commandSwarm')}
        value={swarm}
        isDisabled={busy || !current || !target.session || !!current.execution}
        onChange={(enabled) => {
          setDraft({ swarm: enabled });
          setInvalid(false);
        }}
      />
      {limit !== undefined && (
        <SwarmConcurrency
          key={String(swarm)}
          value={limit}
          disabled={busy || !swarm || !target.session}
          onChange={(n) => setDraft((prev) => ({ ...prev, limit: n }))}
          onInvalid={setInvalid}
          onEditing={setEditing}
        />
      )}
      <Switch
        label={t('team')}
        description={t('teamHelp')}
        value={team}
        isDisabled={busy || !current || !target.session || swarm}
        onChange={(next) => setDraft((prev) => ({ ...prev, team: next }))}
      />
      {active && (
        <SettingsActions
          busy={busy}
          disabled={
            !target.session ||
            (!executionDirty && !editing) ||
            (swarm && invalid) ||
            (modeChanged && !!current?.execution)
          }
          onSave={() => void saveExecution()}
        />
      )}
    </VStack>
  );
}
