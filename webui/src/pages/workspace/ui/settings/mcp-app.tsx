// Purpose: Display explicitly opened MCP UI resources without sharing workspace authority.
// Pattern: Scoped SDK bridge to an opaque, network-disabled frame.
// Usage: The server inspector loads this viewer for an MCP App response.
// Related: internal/serverapi/mcp_frame.go, webui/src/pages/workspace/ui/settings/mcp-settings.tsx.
import { AppBridge, PostMessageTransport } from '@modelcontextprotocol/ext-apps/app-bridge';
import { useEffect, useRef } from 'react';
import { call } from '@/shared/api';

export default function MCPApp({
  workspace,
  server,
  html,
}: {
  workspace: string;
  server: { name: string; revision?: string; scope: string };
  html: string;
}) {
  const frame = useRef<HTMLIFrameElement>(null);
  useEffect(() => {
    const target = frame.current;
    if (!target) return;
    const abort = new AbortController();
    const bridge = new AppBridge(
      null,
      { name: 'MECA', version: '1' },
      { serverTools: {}, serverResources: {} }
    );
    async function invoke(action: string, params: unknown) {
      const { name, scope, revision } = server;
      const reply = await call(
        workspace,
        { mcp: { action, name, scope, revision, paramsJson: JSON.stringify(params) } },
        abort.signal
      );
      return JSON.parse(reply.mcp.resultJson ?? '{}');
    }
    bridge.oncalltool = async (params) => invoke('tools/call', params);
    bridge.onreadresource = async (params) => invoke('resources/read', params);
    const start = () => {
      const source = target.contentWindow;
      if (!source) return;
      void bridge
        .connect(new PostMessageTransport(source, source))
        .then(() => {
          if (!abort.signal.aborted) source.postMessage({ mecaDocument: html }, '*');
        })
        .catch(() => abort.abort());
    };
    target.addEventListener('load', start, { once: true });
    target.src = '/ui/mcp-frame';
    return () => {
      abort.abort();
      target.removeEventListener('load', start);
      void bridge.close();
    };
  }, [workspace, server, html]);
  return (
    <iframe
      title="MCP App"
      sandbox="allow-scripts"
      referrerPolicy="no-referrer"
      ref={frame}
      width="100%"
      height={420}
    />
  );
}
