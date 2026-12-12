# External execution hosts

Use `meca --server --external-host` when another application uses MECA as its agent engine and supplies a model connection, its own tools or both. The app handles the selected calls. MECA manages the agent loop, Code Mode, context, team coordination and durable history. The option is off by default and available in `server` and `full`.

## Server clients, providers and execution hosts

| Connection | Responsibility | Setup |
| --- | --- | --- |
| Server client, including WebUI or another program | Submit tasks and read state, events and results from MECA | `--server` or `--server --ui` for the embedded WebUI |
| Direct model provider, including LM Studio or OpenAI | MECA calls the configured provider directly | Select the provider/model through ordinary model settings |
| External execution host | Register app-owned models/tools and handle execution calls from MECA | `--server --external-host`, then app registration and explicit selection |

One application can play both roles. For example, an editor submits “update the selected canvas” as a client. As an execution host, it receives a call to its registered `canvas_render` tool, checks the canvas revision and saves the change. MECA can use the editor’s model connection or call a provider such as LM Studio directly.

## Connection and request sequence

1. Start MECA with the private host channel enabled.
2. The app registers its models, tools or both, then subscribes to host calls.
3. The client keeps its direct provider or chooses a registered model through `setModel` or WebUI settings.
4. The client submits a task. To include app tools, it sets `start.hostContext.toolVersion` to the registered catalog version.
5. MECA builds context and runs its agent loop. It sends only the calls assigned to the app over the private channel. The app returns model events or tool results.
6. MECA commits outcomes, continues within its budgets and publishes the task result to its clients.

For a local example, start the server in one terminal. In a second terminal at the repository root, supply the server token through `MECA_TOKEN` and run the mock.

```sh
# Terminal 1
meca /path/to/project --server --external-host

# Terminal 2, with MECA_TOKEN set
bun run --cwd examples/host mock
```

The [mock](../examples/host/mock.ts) registers a model only. Select app `example`, reference `chat`, catalog `v1` and model ID `example-model`. The mock returns a fixed response without calling a provider. The canvas examples below illustrate a separate integration that implements a tool. [TypeScript client](../examples/host/client.ts) · [Server startup](server.md#startup).

The app can select a model and its reasoning controls through MECA's model API. Context size, inference limits, compaction and resource admission remain governed by MECA's configured engine budgets. [Model settings](models.md#external-app-models) · [Engine settings](configuration.md#inference-settings-by-role).

## Ownership and authentication

- One process owns one registered app connection. Each call carries its workspace, session, task and optional peer identity. Discovery and diagnostics can run without a task.
- All host HTTP and RPC endpoints require the existing server Bearer token, including in `full`. WebUI cookies do not authorize execution-host access. Existing Host, Origin, CORS and input rules remain active.
- Give the token only to the trusted integration app. The app owns provider credentials, browser permissions, generated-app isolation and service handles.
- Select the model independently of the [request’s tool catalog](codemode.md#app-provided-tools). An app providing only tools receives its tool calls and request context. An app providing the model receives the model input prepared by MECA.
- External tool names are routed explicitly. Unknown, disconnected or unavailable external handlers never fall back to local shell or filesystem effects.
- File APIs still address the MECA workspace. App documents and canvases use registered app tools; they are not implicitly mounted as files.

## Registration and protocol

Read `capabilities.host.enabled` and `capabilities.host.protocol` before registering. The server accepts only `meca.host.v2`. The [Protobuf contract](../api/meca/v1/host.proto) defines the HTTP and RPC messages. In HTTP JSON, encode bytes as base64 and 64-bit integers as decimal strings.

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

Pass the following object to `HostClient.register`. For raw HTTP, encode its UTF-8 JSON as base64 in the `registrationJson` field of `POST /v1/host`. A registration can contain up to 128 models and 128 tools, subject to the 1 MiB registration limit.

```json
{
  "protocol": "meca.host.v2",
  "app": "example",
  "version": "v1",
  "models": [{
    "ref": "chat",
    "source": "app-owned-source-identity",
    "info": {"id": "actual-model-id", "context_window": 32768},
    "tools": true,
    "streaming": true,
    "token_comparison": false
  }],
  "tools": [{
    "Name": "canvas_render",
    "Description": "Save text to the selected canvas.",
    "Effect": 1,
    "Parameters": [{"Name": "text", "Kind": "text", "Required": true, "MaxBytes": 4096}]
  }]
}
```

`info` uses the existing `connection.ModelInfo` contract, including declared image and reasoning capabilities. A descriptor identifies the actual model separately from the app's `ref`. The app must report real capabilities and limits; an identifier alone does not establish Vision or reasoning support.

Tool definitions use MECA’s [parameter schema](../internal/agent/tool/schema.go). Supported kinds are `text`, `single_line_text`, `text_list`, `literal_path`, `object_list` and `integer`. Effects are Read=0, Change=1, Command=2 and ProcessControl=3. Registration rejects `codemode` and duplicate names. Routing rejects team names and collisions with enabled local tools. The example adds `tools.canvas_render({text: "Hello"})` to [Code Mode](codemode.md#app-provided-tools) when selected.

An optional registration `key` makes an identical registration retry idempotent after a lost acknowledgement; changed content with that key conflicts. Registration returns a temporary connection ID and protocol limits. A second registration requires `replace` equal to the current connection ID and no in-flight calls. An app/version catalog is immutable; changing it requires a new version. Replacement invalidates old connection responses. Re-register after an app restart instead of treating uncertain old deliveries as new execution requests.

## Model selection and request context

Send the following commands separately to `POST /v1/command`. Use `defaultModel: true` for the global default or `sessionId` for one conversation. Supply the registered `external` reference and omit direct provider, endpoint and credential fields.

```json
{
  "setModel": {
    "defaultModel": true,
    "model": "actual-model-id",
    "external": {"app": "example", "ref": "chat", "version": "v1"}
  }
}
```

`discoverModels` and `diagnoseModel` accept the same external reference. Discovery can omit `ref` to list the registered app/version catalog. Diagnosis explicitly invokes the selected model through the host. `capabilities.host` reports whether the feature is enabled, its version, call kinds and limits.

External selections reuse existing configuration and session-selection storage. Stable app/model/version references and model metadata persist; connection IDs and preparation tickets do not. An unavailable external selection remains readable. Reconnect the app and use the existing selection commands to bind execution again.

To use the canvas tool, replace the sample session ID with an existing session and choose a unique request key. Omit `hostContext` for ordinary local tools, including when using an app model.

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

- When present, `hostContext` requires `app` and `revision`. The revision identifies the app selection for this request. `instructions` accepts up to 64 KiB of UTF-8 text.
- `selectionJson` carries up to 256 KiB of UTF-8 JSON before base64 encoding. MECA labels the selection as an untrusted observation and includes it in the model request. Supply only the context needed for the task.
- `toolVersion` must match the registered app catalog to enable its tools. With `externalOnly: true`, supply `toolVersion`. See [which local and team functions remain available](codemode.md#app-provided-tools).
- App instructions and selection revisions are frozen for this request and its peers. Existing skill loading retains its own source and revision rules.
- Context participates in the request digest. The same key and different context conflict. Requests without context retain their existing digest format.

## Private calls and payloads

`HostEvent` carries call ID, kind, scope, deadline and payload bytes. Payloads above 512KiB are split into ordered `part`/`parts` messages sharing one cursor. Advance the durable client cursor only after the final part. SSE publishes `id` only on the final part, so reconnect can redeliver an incomplete envelope without starting another logical call.

Payloads are UTF-8 JSON described by the exported values in `internal/host`, `internal/provider/external` and `internal/tools/external`. Field casing is significant: normalized model settings/events and tool plan values use their Go contract names; conversation message fields keep their existing JSON names.

| Kind | Input | Terminal result |
| --- | --- | --- |
| `model.prepare` | `ModelRef`, lossless `Request` | `Ref`, `Budget` (`Window`, `InputTokens`, `OutputTokens`), `InputSource` |
| `model.generate` | `Ref` | Serial model events ending with `Done=true` |
| `model.tokens` | `ModelRef`, `Model`, `Before`, `After` | `Before`, `After` token counts, without generation |
| `tool.prepare` | Frozen `Call`, `Scope`, request `Context`, `Binding` | `Ref`, echoed `Binding`, `Revision`, `Preparation` |
| `tool.execute` | Frozen `Prepared`, same `Call` | Echoed `Ref`, `Binding`, normalized `Result` |
| `cancel` | Call ID in the envelope | Cancel owned work and collect actual partial effects |
| `release` | Preparation reference in the envelope's call-ID field | Release unused preparation resources |

`tool.prepare` returns a ticket without performing the effect. Echo `Binding` exactly. Supply `Ref`, `Revision` and `Preparation.Target` as nonempty UTF-8 identifiers of at most 512 bytes without control characters. `Preparation` can include `Preview`, `Diff` and `Paths`. MECA assigns `Name` from the frozen call. The envelope identifies the workspace, session, task and peer. The payload’s `Scope` describes the native file scope.

`tool.execute` receives the ticket and the frozen call directly. Echo `Ref` and `Binding` and return valid JSON bytes in `Result.Content` encoded as base64. Report observed failures and partial effects in `Result`. [Preparation type](../internal/agent/tool/execution.go) · [External adapter](../internal/tools/external/executor.go).

Important wire values:

- `NativeCall.Arguments`, result `Content`/`Capture`, image data and opaque `ReasoningState` are base64 bytes. Preserve their originals without decoding JSON numbers through JavaScript `Number`.
- Native provenance `Sequence`, usage `Input`/`Output`, request `IdleTimeout`, event `DecodeDuration` (nanoseconds) and `InputBytes` are decimal strings. Absent usage differs from a reported zero. Cost remains optional.
- Only tokenizer measurements populate `InputTokens`; an estimate or unknown count uses zero and the existing engine estimation path. Token comparison is optional and failure retains the original JSON representation.
- Stream events preserve `Delta`, displayable `Thinking`, `Retry`, `ReplaceOutput`, usage and completion. Send calls and continuation state only with completion. An `event` response cannot contain `Done=true`; a `done` response must contain it for model generation.
- Private continuation is forwarded only to the matching source/model. It is not included in ordinary task SSE.
- For a `failed` response use `Code` with `permission_denied`, `invalid_argument`, `resource_exhausted`, `stale_target`, `context_limit`, `image_input`, `output_limit` or `unavailable`. Only `context_limit` uses `Capacity`, `Input`, `RequestedOutput` and `Tokenized`. Keep raw exceptions, credentials, tickets and continuation state out of failures.

## Effects and cleanup

- Preparation must perform no effects and must remain valid after its preparation context ends. MECA releases unused tickets at the next preparation, run cleanup or rejection, including recognizable references in rejected response bodies.
- MECA binds the plan to frozen arguments, request context and connection generation. Prepared effects execute directly without a user-decision exchange.
- The app must atomically recheck the target revision at execution. If it changed, stop before applying the effect. To report a confirmed non-start, send `done` with the bound `Ref` and `Binding`, `Result.Started=false`, `Result.Failed=true`, a `file_changed` failure and valid JSON content. A call-level `failed` response with `Code=stale_target` carries no observed `Started` flag.
- External effects have conservative shared admission across peers and tasks because arbitrary app conflict scopes are not locally observable. Existing local file and command ownership remains unchanged.
- Cancellation prevents new calls. For an already-started tool MECA allows up to five seconds to collect the actual result, changed versions, failure or partial effects. An explicitly supplied `Started=false` records an observed non-start; omitted `Started` retains the engine’s conservative uncertainty handling. Unknown outcomes are recorded conservatively and are not replayed.
- Return long-lived app services as ordinary JSON handles in `Content`. The app owns their lifetime. Do not return them as MECA local process records; releasing a preparation must not stop an app-owned service.

## Ordering, reconnect and limits

- Response sequences start at 1 and are contiguous per logical call. Identical call/sequence/kind/payload-byte retries are accepted; absent and empty byte payloads have the same identity. Changed retries, gaps and new output after completion are rejected.
- The reference client retries the same response after a lost ACK and retains bounded call identities across stream reconnects. It never retries the actual handler to discover whether an effect happened.
- ACK confirms acceptance into the adapter. Existing result commit and task `persistence=confirmed` establish durable MECA history separately.
- Calls and duplicate records are in memory. MECA retains at most 128 completed call identities with at most 16,384 sequence fingerprints each. There is no cross-process exactly-once execution guarantee.
- Replay stores fingerprints without response bodies or live call objects. Catalog reads own their nested schemas; model lookups copy only the selected descriptor. Shutdown releases event, response and effect-admission waiters.
- Limits are 16 active calls, 64MiB input payload per call, 8MiB per response payload, eight queued responses per call and 128MiB shared retained payload. Oversized work fails explicitly. Existing image, Code Mode, context and task budgets still apply independently.
- The retained-payload budget excludes replay fingerprints and transport/runtime buffers; it is not a process RSS limit. Released or evicted event slots no longer retain their input payloads.
- Host response input and request slots are reserved separately from ordinary task traffic. Slow consumers receive bounded backpressure; heartbeats do not extend the engine's generation or task deadline.
- MECA shutdown joins active engine work before closing the shared host registry. Ordinary task-observer disconnection does not cancel a task; detaching an established execution host stops new calls and follows the existing model error or bounded tool-result collection path. Reconnecting the stream does not restart those calls.

## Development references

[Host contract checks](development.md#external-host-verification) cover the production HTTP/RPC composition, Code Mode, effect ordering and SQLite. [Generated bindings](server.md#development-and-generation) define the transport messages.
