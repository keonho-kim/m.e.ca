# MCP servers, tool discovery and browser sessions

MECA can connect to local and remote MCP servers from the terminal, WebUI and server API. Agents can use registered tools alongside built-in file, command, skill and browser tools.

## Connect a server

1. Open `!mcp` and choose **Add MCP server**. Enter a STDIO command or Streamable HTTP endpoint, import a JSON definition or search the public registry.
2. Choose project or global scope. Configure credentials separately and enable Roots or Sampling only if needed.
3. Open **MCP servers** to test the connection, inspect tools and resources, edit settings or disconnect. In the terminal, use Right to enter and Left to return.

Enable only trusted servers. Their tools can execute automatically and receive task data. Interactive authorization and input requests appear in the terminal or MCP settings. Headless execution declines interactive input.

The WebUI can display self-contained MCP Apps in a sandboxed frame with network access disabled. Both interfaces preserve large numeric identifiers when displaying JSON and let you browse long results without repeating the operation.

## Find and run tools

- Name a server in your request to use it directly. If names collide across scopes, the agent can select the matching registration by ID.
- Code Mode exposes `catalog.search`, `catalog.describe` and `catalog.browse` for local tools, skills and MCP capabilities. Remote tool schemas are retrieved on demand.
- MCP search returns partial matches or small alternative catalogs when an exact search misses. Concurrent searches and listings can share the same server response.
- API clients can use the `mcp` command to manage connections and inspect capabilities. This works without `--external-host`.

## Browser and resource management

- `web_fetch` reads JavaScript-rendered documents. MECA can reuse the Chromium process across reads while isolating each document's storage.
- Reopening the current interactive page preserves edits and scroll position. Use `reload` for a fresh page. A recent read-only document can satisfy a text inspection without starting another browser.
- MECA releases idle browsers and keeps team members' interactive profiles separate. Large browser responses, tool arguments and server settings use bounded buffers or indexes to reduce repeated allocation.

## Upgrade

Stop running MECA processes and back up `~/.meca`. Run `meca upgrade` to update the installed distribution and migrate supported sessions. Bundled prompts and skills are refreshed, so keep personal instructions in project `AGENTS.md` files or separate skills. Run `meca install --ext browser` if you need browser tools.

[Setup and credentials](https://github.com/keonho-kim/m.e.ca/blob/main/docs/configuration.md#mcp-servers) · [Tool guide](https://github.com/keonho-kim/m.e.ca/blob/main/docs/codemode.md) · [Server API](https://github.com/keonho-kim/m.e.ca/blob/main/docs/server.md#mcp-operations) · [All guides](https://github.com/keonho-kim/m.e.ca/blob/main/docs/README.md)
