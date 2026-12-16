// Purpose: Collect explicit answers for pending OAuth and MCP information requests.
// Pattern: Short-lived workspace query with one response per identifier.
// Usage: The settings panel checks for server questions while open.
// Related: internal/mcp/interaction.go, webui/src/pages/workspace/ui/settings/mcp-settings.tsx.
import { Button } from '@astryxdesign/core/Button';
import { Text } from '@astryxdesign/core/Text';
import { TextInput } from '@astryxdesign/core/TextInput';
import { useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { call } from '@/shared/api';
import { useLocale } from '@/shared/i18n';

type Question = {
  id: string;
  server: string;
  session?: string;
  kind: string;
  payload: { url?: string; message?: string; requestedSchema?: unknown };
};
export function MCPInput({ workspace, busy }: { workspace: string; busy: boolean }) {
  const t = useLocale();
  const questions = useQuery({
    queryKey: ['mcp-input', workspace],
    gcTime: 0,
    retry: false,
    refetchInterval: busy ? 10000 : false,
    refetchIntervalInBackground: false,
    queryFn: async ({ signal }) =>
      JSON.parse(
        (await call(workspace, { mcp: { action: 'pending' } }, signal)).mcp.resultJson ?? '[]'
      ) as Question[],
  });
  const [reply, setReply] = useState({ id: '', value: '' });
  const [error, setError] = useState('');
  const q = questions.data?.[0];
  if (!q) return null;
  const value = reply.id === q.id ? reply.value : '';
  async function submit(question: Question, action: string) {
    try {
      const content =
        action !== 'accept'
          ? undefined
          : question.kind === 'oauth'
            ? value
            : JSON.parse(value || '{}');
      await call(workspace, {
        mcp: {
          action: 'respond',
          paramsJson: JSON.stringify({ id: question.id, action, content }),
        },
      });
      setReply({ id: '', value: '' });
      setError('');
      await questions.refetch();
    } catch {
      setError('Invalid MCP response');
    }
  }
  return (
    <>
      <Text>
        {q.server} · {q.kind} {q.session}
      </Text>
      <Text>{q.payload.message ?? ''}</Text>
      {q.payload.url && <Text>{q.payload.url}</Text>}
      {q.payload.requestedSchema !== undefined && (
        <Text>{JSON.stringify(q.payload.requestedSchema)}</Text>
      )}
      <TextInput
        label={q.kind === 'oauth' ? 'OAuth redirect URL' : 'JSON'}
        type={q.kind === 'oauth' ? 'password' : 'text'}
        value={value}
        onChange={(v) => setReply({ id: q.id, value: v })}
      />
      {error && <Text>{error}</Text>}
      <Button label={t('send')} onClick={() => void submit(q, 'accept')} />
      <Button label={t('cancel')} onClick={() => void submit(q, 'cancel')} />
    </>
  );
}
