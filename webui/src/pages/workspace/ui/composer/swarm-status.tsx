// Purpose: Keep live Swarm assignments and batch progress visible alongside the composer.
// Pattern: Read-only view of the current conversation snapshot.
// Usage: Composer mounts this panel only in Swarm chat.
// Related: internal/commands/teamrequest/dashboard.go, webui/src/pages/workspace/ui/composer/composer.tsx.
import { useMediaQuery } from '@astryxdesign/core/hooks';
import { Icon } from '@astryxdesign/core/Icon';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { ProgressBar } from '@astryxdesign/core/ProgressBar';
import { ScrollableArea } from '@astryxdesign/core/ScrollableArea';
import { StatusDot } from '@astryxdesign/core/StatusDot';
import { Text } from '@astryxdesign/core/Text';
import { Tooltip } from '@astryxdesign/core/Tooltip';
import { useQuery } from '@tanstack/react-query';
import { Network } from 'lucide-react';
import { stateOptions } from '@/pages/workspace/api/queries';
import type { Target } from '@/pages/workspace/model/store';
import type { SnapshotJson } from '@/shared/api';
import { useLocale } from '@/shared/i18n';

const states = {
  running: ['running', 'accent'],
  queued: ['swarmQueued', 'neutral'],
  completed: ['swarmCompleted', 'success'],
  failed: ['failed', 'error'],
  blocked: ['swarmBlocked', 'warning'],
  cancelled: ['swarmCancelled', 'neutral'],
} as const;

const phases = {
  model: 'swarmModel',
  waiting: 'swarmWaiting',
  dependency: 'swarmDependency',
  memory: 'swarmMemory',
} as const;

type Job = NonNullable<SnapshotJson['assignments']>[number];

function AssignmentRow({ detail, index, narrow }: { detail: Job; index: number; narrow: boolean }) {
  const t = useLocale();
  const { title, time, mode, status } = detail;
  if (!title || !status || !Object.hasOwn(states, status)) return null;
  const [key, variant] = states[status as keyof typeof states];

  const phase = detail.phase;
  const current =
    phase && Object.hasOwn(phases, phase) ? t(phases[phase as keyof typeof phases]) : detail.tool;
  const objective = (
    <Tooltip content={title}>
      <Text type="supporting" maxLines={1}>
        {title}
      </Text>
    </Tooltip>
  );
  return (
    <VStack gap={0}>
      <HStack gap={2} align="center" width="100%" wrap={narrow ? 'wrap' : 'nowrap'}>
        <StatusDot variant={variant} label={t(key)} />
        <Text type="supporting" weight="semibold" hasTabularNumbers>
          #{index + 1}
        </Text>
        <Text type="supporting" hasTabularNumbers color="secondary">
          {time}
        </Text>
        <Text type="supporting" weight="semibold">
          {mode === 'team' ? 'Team' : 'Single'}
        </Text>
        <VStack data-slot="swarm-objective">{!narrow && objective}</VStack>
        <Text type="supporting" color={status === 'running' ? 'accent' : 'secondary'} maxLines={1}>
          {current || t(key)}
        </Text>
      </HStack>
      {narrow && objective}
      {detail.progress && (
        <Tooltip content={detail.progress}>
          <Text type="supporting" color="secondary" maxLines={1}>
            {detail.progress}
          </Text>
        </Tooltip>
      )}
    </VStack>
  );
}

export function SwarmStatus({ target, active }: { target: Target; active: boolean }) {
  const t = useLocale();
  const narrow = useMediaQuery('(max-width: 600px)');
  // The composer owns fetching. Subscribe only to assignment changes here.
  const { data: jobs = [] } = useQuery({
    ...stateOptions(target),
    enabled: false,
    select: (state) => state.assignments,
  });
  const total = jobs.length;
  let running = 0,
    queued = 0,
    incomplete = 0;
  for (const job of jobs) {
    if (job.status === 'running') running++;
    else if (job.status === 'queued') queued++;
    else if (job.status !== 'completed') incomplete++;
  }
  const done = total - running - queued;
  const summary =
    total && (active || done === total)
      ? [
          `${t(done === total ? 'swarmSettled' : 'swarmProgress')} ${done}/${total}`,
          running ? `${t('running')} ${running}` : '',
          queued ? `${t('swarmQueued')} ${queued}` : '',
          incomplete ? `${t('swarmIncomplete')} ${incomplete}` : '',
        ]
          .filter(Boolean)
          .join(' · ')
      : t(active ? 'swarmAssigning' : 'swarmReady');
  const rows = active
    ? jobs.map((job, index) => (
        <AssignmentRow key={job.id} detail={job} index={index} narrow={narrow} />
      ))
    : null;
  return (
    <VStack
      data-surface="swarm"
      data-testid="swarm-status"
      padding={3}
      gap={2}
      role="group"
      aria-label={t('swarmAssignments')}
    >
      <HStack align="center" gap={2} wrap="wrap">
        <Icon icon={Network} size="sm" />
        <Text type="label" weight="semibold">
          Swarm
        </Text>
        <Text type="supporting" color="secondary" role="status" hasTabularNumbers>
          {summary}
        </Text>
      </HStack>
      {active && total > 0 && (
        <>
          <ProgressBar
            label={t(done === total ? 'swarmSettled' : 'swarmProgress')}
            value={done}
            max={total}
            isLabelHidden
            variant={incomplete ? 'warning' : 'accent'}
          />
          {total > 2 ? (
            <ScrollableArea
              label={t('swarmAssignments')}
              height={narrow ? 'min(25dvh, 10rem)' : 'min(23dvh, 9rem)'}
            >
              <VStack gap={1}>{rows}</VStack>
            </ScrollableArea>
          ) : (
            rows
          )}
        </>
      )}
    </VStack>
  );
}
