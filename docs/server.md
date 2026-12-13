# Server API

Use the server to run tasks from a client or the embedded WebUI. MECA owns the agent loop, tools and saved sessions. Enable [external hosts](host.md) when an application also provides a model or tools.

## Startup

```sh
meca /path/to/project --server
meca /path/to/project --server --ui
meca /path/to/project --server --protocol grpc --listen 127.0.0.1:8788
```

Use `server` or `full` for the API. Only `full` includes `--ui`. The default listener is `127.0.0.1:8787`. Set `--concurrency N` to allow more than one active task across workspaces. Each session runs one task at a time. Overlapping changes may still wait for workspace access.

## Authentication and network

MECA prints a new server token at startup and stores it in `~/.meca/server.token` unless you set `--token-file`. Send it in the Authorization header for HTTP, SSE and RPC. Keep the token private. Authenticated clients can initiate host commands.

Outside loopback, provide both `--tls-cert` and `--tls-key`. Use repeatable `--allow-host` and `--allow-origin` options for exact additional authorities and origins.

## Common commands

Send one operation per request to `POST /v1/command`. With the default listener and token file, create a session in the startup workspace.

```sh
curl -sS http://127.0.0.1:8787/v1/command \
  -H "Authorization: Bearer $(cat ~/.meca/server.token)" \
  -H 'Content-Type: application/json' \
  -d '{"id":"new-session","selectSession":{"create":true}}'
```

Choose a model with `setModel` if no default is available. Submit the following JSON with the returned session ID and a unique request key.

```json
{"id":"submit","start":{"sessionId":"<returned-session-id>","key":"<stable-request-key>","text":"Review README"}}
```

| Task | Operations |
| --- | --- |
| Choose a workspace | `listWorkspaces`, `addWorkspace`, `browseFolders` |
| Restore a conversation | `listSessions`, `selectSession`, `state` |
| Configure a model | `providers`, `discoverModels`, `diagnoseModel`, `setModel` |
| Work with files | `directory`, `mutateFile`, `lookupMutation` |
| Read skills | `listSkills`, `getSkill`, `readSkillFile` |
| Manage work | `start`, `listTasks`, `cancel` |

Set `workspaceId` for another workspace. The optional `id` correlates a reply with a command. Inspect `reply.error` as well as the transport status. A capacity error returns HTTP 429.

The [command](../api/meca/v1/control.proto), [reply](../api/meca/v1/state.proto) and [service](../api/meca/v1/service.proto) definitions specify the full contract. JSON uses lower camel case, decimal strings for 64-bit integers and Base64 for bytes.

## Request state and restoration

Reuse the same `start.key` and unchanged input after a lost acknowledgement. Use `lookupRequest` to check admission before submitting again. Changing input requires a new key. Inspect uncertain changes before retrying a file mutation or a command.

Closing the client leaves accepted tasks running. Send `cancel` with the task ID to stop work. Wait for `request_finished` and check persistence before treating the result as saved.

## SSE

All transports expose the HTTP command endpoint and event stream. Open the stream before submitting work to see progress.

```sh
curl --no-buffer -H "Authorization: Bearer $(cat ~/.meca/server.token)" \
  http://127.0.0.1:8787/v1/events
```

Use `workspace_id`, `session_id` or `task_id` to scope the stream. Track event IDs in order, including cursor-only events. Reconnect with `Last-Event-ID`. Reload state and saved history if replay is unavailable.

## WebSocket

With `--protocol socket`, connect to `/v1/socket` and send `{"authenticate":"<token>"}` as the first text frame within five seconds. Then send command or watch frames.

## gRPC, gRPC-Web and Connect

With `--protocol grpc`, use `MecaService.Call` for commands and `MecaService.WatchEvents` for streaming notifications. Authenticate through Bearer metadata.

## MCP operations

Send an authenticated `mcp` command in the selected workspace and parse `mcp.resultJson` as JSON. Local MCP support works without `--external-host`.

```json
{"id":"inspect","mcp":{"action":"catalog"}}
```

- `catalog` returns servers and inspector methods. `list` returns only registrations. Both work offline.
- `save` accepts a [server definition](configuration.md#mcp-servers) and optional `secret` or `clearSecret`. Include the current revision when updating or removing a registration.
- Supply `name`, `scope` and `revision` for a selected server. Use `connect`, `reconnect` or `disconnect` to manage its connection. Refresh the registration if its revision is stale.
- Encode method inputs as a JSON string in `paramsJson`. Use [tool discovery](codemode.md#mcp-tools) before `tools/call` when needed. Available methods depend on the connected server.
- `pending` lists OAuth and elicitation questions. Use `respond` with the question ID, action and content. Each response is single-use.

## Browser integration

Open `/ui/` on a server started with `--ui`. Sign in with the current server token. Browser login exchanges it for an HttpOnly cookie. Cookie-authenticated writes require the matching Origin and `X-Meca-UI: 1`. External host calls always require Bearer authentication.

[WebUI controls](usage.md#web-interface) · [Configuration](configuration.md)
