# External execution hosts

## Server clients, providers and execution hosts

A client uses `--server` to submit work. Enable `--external-host` when a trusted application also needs to answer calls from MECA. For example, an editor can supply its own model connection or a tool that modifies the active document.

MECA manages context, scheduling and history. The application manages its provider credentials, document access and execution resources. For a normal provider connection, use [model settings](configuration.md#model-connections).

## Connection and request sequence

For a local example, start the server in one terminal. In a second terminal at the repository root, supply the server token through `MECA_TOKEN` and run the mock.

```sh
# Terminal 1
meca /path/to/project --server --external-host

# Terminal 2, with MECA_TOKEN set
bun run --cwd examples/host mock
```

The [mock](../examples/host/mock.ts) provides a fixed model response. Select app `example`, reference `chat`, version `v1` and model ID `example-model`. Use the [TypeScript client](../examples/host/client.ts) as a reference for registration and replies.

## Ownership and authentication

Start the [server](server.md#startup) with the host flag. Supply its current Bearer token to the trusted application. WebUI cookies cannot register a host. The app receives only calls routed to it. An unavailable external tool fails without falling back to a local command.

## Registration and protocol

Register an immutable model or tool catalog, then subscribe to private events before submitting work. Use a new catalog version for changed definitions. Keep the returned connection ID for this connection only.

| Identifier | Meaning |
| --- | --- |
| Registration `protocol: "meca.host.v2"` | Current private execution message contract |
| Registration `version`, such as `"v1"` | App-owned immutable model/tool catalog version, reused in selections |
| Public API `/v1` and Protobuf `meca.v1` | Server transport namespace, independent of the host protocol and app catalog |

| HTTP | RPC | Purpose |
| --- | --- | --- |
| `POST /v1/host` | `HostService.RegisterHost` | Register a protocol, app identity, catalog version, model descriptors and tool definitions |
| `GET /v1/host/events?connection_id=…&after=…` | `HostService.WatchHost` | Receive private execution calls and cancellation/release notices |
| `POST /v1/host/calls/{callId}/events` | `HostService.RespondHost` | Return ordered normalized responses |

## Model selection and request context

Send `setModel` to `POST /v1/command` with a registered external reference. Use `sessionId` instead of `defaultModel` for one conversation.

```json
{
  "setModel": {
    "defaultModel": true,
    "model": "example-model",
    "external": {"app": "example", "ref": "chat", "version": "v1"}
  }
}
```

The following example requires a separate app catalog that provides a canvas tool. Select the catalog per task using `hostContext.toolVersion`. Omit `hostContext` to use ordinary local tools.

```json
{
  "start": {
    "sessionId": "session_…",
    "key": "unique-request-key",
    "text": "Update the selected canvas",
    "hostContext": {
      "app": "example",
      "revision": "selection-r4",
      "instructions": "Use the selected canvas for this request.",
      "toolVersion": "v1",
      "externalOnly": true
    }
  }
}
```

## Private calls and payloads

Payloads are UTF-8 JSON described by the exported values in `internal/host`, `internal/provider/external` and `internal/tools/external`. Preserve the exact field names in each contract.

| Kind | Input | Terminal result |
| --- | --- | --- |
| `model.prepare` | `ModelRef`, lossless `Request` | `Ref`, `Budget` (`Window`, `InputTokens`, `OutputTokens`), `InputSource` |
| `model.generate` | `Ref` | Serial model events ending with `Done=true` |
| `model.tokens` | `ModelRef`, `Model`, `Before`, `After` | `Before`, `After` token counts, without generation |
| `tool.prepare` | Frozen `Call`, `Scope`, request `Context`, `Binding` | `Ref`, echoed `Binding`, `Revision`, `Preparation` |
| `tool.execute` | Frozen `Prepared`, same `Call` | Echoed `Ref`, `Binding`, normalized `Result` |
| `cancel` | Call ID in the envelope | Cancel owned work and collect actual partial effects |
| `release` | Preparation reference in the envelope's call-ID field | Release unused preparation resources |

## Effects and cleanup

Bind each preparation to its original arguments, connection and target revision. Check the target before executing and report partial effects on failure. Cancel owned work when requested and release preparation resources.

## Ordering, reconnect and limits

Respond with contiguous sequence numbers starting at 1. Retry a lost acknowledgement with identical response bytes. Reconnect using the last complete event cursor. For a multipart message, advance only after receiving the final part.

Never repeat an effect just because delivery failed. After process restart, inspect the actual target before resuming. The app's response acknowledgement and MECA's durable task completion are separate signals.

[Task admission and recovery](server.md#request-state-and-restoration) · [Code Mode tool selection](codemode.md#app-provided-tools)
