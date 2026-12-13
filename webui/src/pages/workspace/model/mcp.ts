// Purpose: Parse public server metadata and define selectable MCP methods.
// Pattern: Settings data boundary.
// Usage: MCPSettings consumes query results and validates imported definitions.
// Related: api/meca/v1/control.proto, webui/src/pages/workspace/ui/settings/mcp-settings.tsx.
export type Server = {
  name: string;
  scope: string;
  transport: string;
  target: string;
  revision?: string;
  env?: string;
  args?: string[];
  disabled?: boolean;
  status?: string;
  hasSecret?: boolean;
  sampling?: boolean;
  roots?: boolean;
};
export const blank: Server = { name: '', scope: 'project', target: '', transport: 'http' };
export function inspector(raw: string) {
  const data = JSON.parse(raw);
  if (!Array.isArray(data?.methods) || !data.methods.every((m: unknown) => typeof m === 'string')) {
    throw new Error('Invalid MCP methods');
  }
  return { servers: parseServers(data.servers), methods: data.methods as string[] };
}

export function serverList(raw: string) {
  return parseServers(JSON.parse(raw));
}
function parseServers(rows: unknown) {
  if (!Array.isArray(rows)) throw new Error('Invalid MCP server list');
  for (const item of rows) {
    if (!item || typeof item !== 'object') throw new Error('Invalid MCP server');
    const row = item as Server;
    if (
      typeof row.name !== 'string' ||
      typeof row.target !== 'string' ||
      !['stdio', 'http'].includes(row.transport) ||
      !['global', 'project'].includes(row.scope)
    )
      throw new Error('Invalid MCP server');
  }
  return rows as Server[];
}

// JSON is already validated by the host. Slice the original UTF-16 text
// without rounding numeric literals or cutting a surrogate pair.
export function resultPage(raw: string, page: number) {
  const size = 16384;
  function boundary(index: number) {
    const offset = index * size;
    const code = raw.charCodeAt(offset);
    return code >= 0xdc00 && code <= 0xdfff ? offset - 1 : offset;
  }
  return {
    text: raw.slice(boundary(page), boundary(page + 1)),
    count: Math.ceil(raw.length / size),
  };
}
