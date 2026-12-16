// Purpose: Manage workspace MCP connections and inspect server capabilities.
// Pattern: Scoped settings panel with lazy server queries and cancellable operations.
// Usage: Settings mounts the panel for the active workspace.
// Related: webui/src/pages/workspace/ui/settings/settings.tsx, api/meca/v1/control.proto.
import { Banner } from '@astryxdesign/core/Banner';
import { Button } from '@astryxdesign/core/Button';
import { HStack, VStack } from '@astryxdesign/core/Layout';
import { List, ListItem } from '@astryxdesign/core/List';
import { Selector } from '@astryxdesign/core/Selector';
import { Switch } from '@astryxdesign/core/Switch';
import { Text } from '@astryxdesign/core/Text';
import { TextArea } from '@astryxdesign/core/TextArea';
import { TextInput } from '@astryxdesign/core/TextInput';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { lazy, Suspense, useEffect, useMemo, useRef, useState } from 'react';
import {
  argumentDraft,
  argumentValues,
  blank,
  inspector,
  type Server,
  serverList,
} from '@/pages/workspace/model/mcp';
import { MCPArguments } from '@/pages/workspace/ui/settings/mcp-arguments';
import { MCPInput } from '@/pages/workspace/ui/settings/mcp-input';
import { MCPOutput } from '@/pages/workspace/ui/settings/mcp-output';
import { SettingsActions } from '@/pages/workspace/ui/settings/settings-actions';
import { call } from '@/shared/api';
import { useLocale } from '@/shared/i18n';

const MCPApp = lazy(() => import('@/pages/workspace/ui/settings/mcp-app'));
export default function MCPSettings({ workspace }: { workspace: string }) {
  const t = useLocale();
  const cache = useQueryClient();
  const servers = useQuery({
    queryKey: ['mcp', workspace],
    gcTime: 0,
    retry: false,
    queryFn: async ({ signal }) =>
      inspector(
        (await call(workspace, { mcp: { action: 'catalog' } }, signal)).mcp.resultJson ?? '{}'
      ),
  });
  const methods = servers.data?.methods;
  const methodOptions = useMemo(
    () => methods?.map((value) => ({ value, label: value })) ?? [],
    [methods]
  );
  const [page, setPage] = useState<'home' | 'add' | 'servers' | 'detail' | 'form' | 'remove'>(
    'home'
  );
  const [form, setForm] = useState(blank),
    [args, setArgs] = useState(() => argumentDraft()),
    [secret, setSecret] = useState(''),
    [clear, setClear] = useState(false);
  const [search, setSearch] = useState(''),
    [query, setQuery] = useState(''),
    [matches, setMatches] = useState<Server[]>([]),
    [source, setSource] = useState('');
  const [output, setOutput] = useState(''),
    [error, setError] = useState(''),
    [params, setParams] = useState('{}');
  const [method, setMethod] = useState('tools/list'),
    [busy, setBusy] = useState(false);
  const pending = useRef<AbortController | null>(null);
  useEffect(
    () => () => {
      pending.current?.abort();
    },
    []
  );
  function select(s: Server, edit: boolean) {
    setForm(s);
    setSecret('');
    setClear(false);
    setArgs(argumentDraft(s.args));
    setParams('{}');
    setOutput('');
    setHTML('');
    setError('');
    setPage(edit ? 'form' : 'detail');
  }
  const [html, setHTML] = useState('');
  function back() {
    pending.current?.abort();
    pending.current = null;
    setBusy(false);
    setError('');
    setOutput('');
    setHTML('');
    setSecret('');
    if (page === 'remove') setPage('detail');
    else if (page === 'form' && form.revision) {
      const original = rows.find((s) => s.revision === form.revision);
      if (original) select(original, false);
      else setPage('servers');
    } else if (page === 'form') setPage('add');
    else if (page === 'detail') {
      setPage('servers');
      void servers.refetch();
    } else setPage('home');
  }
  async function run(action: string) {
    if (pending.current) return;
    const controller = new AbortController();
    pending.current = controller;
    setBusy(true);
    setError('');
    setOutput('');
    setHTML('');
    try {
      const saving = action === 'save';
      const { name, scope, transport, target, env, revision, disabled } = form;
      const values = transport === 'stdio' && saving ? argumentValues(args) : [];
      if (!values) throw new Error(t('invalidArgs'));
      const payload =
        action === 'registry'
          ? { action, paramsJson: JSON.stringify({ search: query }) }
          : {
              action,
              name,
              scope,
              revision,
              transport,
              target,
              env,
              disabled,
              sampling: form.sampling,
              roots: form.roots,
              args: values,
              secret: saving ? secret : undefined,
              clearSecret: saving && clear,
              paramsJson: methods?.includes(action) ? params : undefined,
            };
      const result =
        (await call(workspace, { mcp: payload }, controller.signal)).mcp.resultJson ?? '{}';
      controller.signal.throwIfAborted();
      if (action === 'registry') setMatches(serverList(result));
      else if (saving || action === 'remove' || action === 'disconnect') {
        const updated = serverList(result);
        await cache.cancelQueries({ queryKey: ['mcp', workspace], exact: true });
        controller.signal.throwIfAborted();
        cache.setQueryData<ReturnType<typeof inspector>>(['mcp', workspace], (prev) =>
          prev ? { ...prev, servers: updated } : undefined
        );
        if (!servers.data) void servers.refetch();
        setSecret('');
        setForm(blank);
        setArgs([]);
        setPage('servers');
      } else {
        if (action === 'resources/read') {
          const content = JSON.parse(result)?.contents?.[0];
          if (content?.mimeType === 'text/html;profile=mcp-app' && typeof content.text === 'string')
            setHTML(content.text);
        }
        setOutput(result);
      }
    } catch (e) {
      if (!controller.signal.aborted) setError(e instanceof Error ? e.message : 'MCP');
    } finally {
      if (pending.current === controller) {
        pending.current = null;
        setBusy(false);
      }
    }
  }
  const button = (label: string, action: string) => (
    <Button label={label} isDisabled={busy} onClick={() => void run(action)} />
  );
  const patch = (value: Partial<Server>) => setForm({ ...form, ...value });
  const rows = servers.data?.servers ?? [];
  const filtered = useMemo(() => {
    const needle = search.toLowerCase();
    return needle ? rows.filter((row) => row.name.toLowerCase().includes(needle)) : rows;
  }, [rows, search]);
  return (
    <VStack padding={5} gap={3}>
      {page !== 'home' && <Button label={t('back')} onClick={back} />}
      {(error || servers.error) && (
        <Banner status="error" title={error || servers.error?.message || 'MCP'} />
      )}
      {(busy || rows.length > 0) && <MCPInput workspace={workspace} busy={busy} />}
      {busy && <Text>{t('loading')}</Text>}
      {page === 'home' && (
        <List>
          <ListItem label={t('mcpAdd')} onClick={() => setPage('add')} />
          <ListItem label={`${t('mcp')} (${rows.length})`} onClick={() => setPage('servers')} />
        </List>
      )}
      {page === 'servers' && (
        <>
          <TextInput label={t('search')} value={search} onChange={setSearch} />
          <List>
            {filtered.map((s) => (
              <ListItem
                key={s.revision}
                label={s.name}
                description={[s.scope, s.transport, s.status].join(' · ')}
                onClick={() => select(s, false)}
              />
            ))}
          </List>
        </>
      )}
      {page === 'add' && (
        <>
          <HStack gap={2}>
            <Button label="Streamable HTTP" onClick={() => select(blank, true)} />
            <Button label="STDIO" onClick={() => select({ ...blank, transport: 'stdio' }, true)} />
          </HStack>
          <TextInput label={t('mcpRegistry')} value={query} onChange={setQuery} />
          {button(t('search'), 'registry')}
          <List>
            {matches.map((s) => (
              <ListItem
                key={s.name + s.target}
                label={s.name}
                description={s.target}
                onClick={() => select(s, true)}
              />
            ))}
          </List>
          <TextArea label={t('mcpImport')} value={source} onChange={setSource} />
          <Button
            label={t('mcpImport')}
            onClick={() => {
              try {
                const s = serverList(`[${source}]`)[0];
                if (!s) throw new Error();
                select({ ...s, revision: undefined, hasSecret: false }, true);
                setSource('');
              } catch {
                setError('Invalid MCP JSON');
              }
            }}
          />
        </>
      )}
      {page === 'form' && (
        <>
          <Text>{t('mcpTrust')}</Text>
          <TextInput
            label={t('mcpName')}
            value={form.name}
            onChange={(name) => patch({ name })}
            isDisabled={!!form.revision}
          />
          <Selector
            label={t('mcpScope')}
            options={[
              { value: 'project', label: t('mcpProject') },
              { value: 'global', label: t('mcpGlobal') },
            ]}
            value={form.scope}
            isDisabled={!!form.revision}
            onChange={(scope) => patch({ scope })}
          />
          <TextInput
            label={form.transport === 'http' ? 'URL' : t('mcpCommand')}
            value={form.target}
            onChange={(target) => patch({ target })}
          />
          {form.transport === 'stdio' && (
            <>
              <MCPArguments draft={args} onChange={setArgs} disabled={busy} />
              <TextInput label="ENV" value={form.env ?? ''} onChange={(env) => patch({ env })} />
            </>
          )}
          <TextInput
            type="password"
            autoComplete="new-password"
            label={t('mcpSecret')}
            description={form.transport === 'http' ? 'Bearer / OAuth JSON' : undefined}
            value={secret}
            onChange={setSecret}
            isDisabled={clear}
          />
          {form.hasSecret && <Switch label={t('mcpClear')} value={clear} onChange={setClear} />}
          <Switch
            label={t('mcpEnable')}
            value={!form.disabled}
            onChange={(v) => patch({ disabled: !v })}
          />
          <Switch
            label="Sampling"
            value={!!form.sampling}
            onChange={(sampling) => patch({ sampling })}
          />
          <Switch label="Roots" value={!!form.roots} onChange={(roots) => patch({ roots })} />
          <SettingsActions busy={busy} onSave={() => void run('save')} />
        </>
      )}
      {page === 'detail' && (
        <>
          <Text weight="semibold">{form.name}</Text>
          <Text>{form.target}</Text>
          <HStack gap={2}>
            <Button label={t('mcpConfig')} onClick={() => select(form, true)} />
            <Button label={t('remove')} onClick={() => setPage('remove')} />
          </HStack>
          {!form.disabled && (
            <>
              {button(t('mcpTest'), 'connect')}
              {button(t('mcpReconnect'), 'reconnect')}
              {button(t('mcpDisconnect'), 'disconnect')}
              <Selector label="MCP" value={method} onChange={setMethod} options={methodOptions} />
              <TextArea label={`${t('mcpParams')} (JSON)`} value={params} onChange={setParams} />
              {button(method, method)}
              {html && (
                <Suspense fallback={null}>
                  <MCPApp workspace={workspace} server={form} html={html} />
                </Suspense>
              )}
              {output && <MCPOutput raw={output} />}
            </>
          )}
        </>
      )}
      {page === 'remove' && (
        <>
          <Text>{form.name}</Text>
          {button(t('remove'), 'remove')}
        </>
      )}
    </VStack>
  );
}
