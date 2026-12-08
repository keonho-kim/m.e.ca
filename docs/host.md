# External execution hosts

MECA can use a trusted external app for normalized model calls and tool implementations while retaining its agent loop, Code Mode, approvals, context compaction and durable history. Enable the private host channel explicitly in a `server` or `full` server process.

```sh
meca /path/to/project --server --external-host
MECA_TOKEN='private-server-token' bun run --cwd examples/host mock
```

The TypeScript reference client accepts an injected `fetch` implementation for an app-owned transport. The MECA process runs as an unprivileged account and uses its own state directory for persistent conversations. [Client source](../examples/host/client.ts) · [Server startup](server.md#startup).

## Ownership and authentication

- One process owns one registered app connection. Each call carries its workspace, session, task and optional peer identity. Discovery and diagnostics can run without a task.
- All host HTTP and RPC endpoints require the existing server Bearer token, including in `full`. WebUI cookies do not authorize execution-host access. Existing Host, Origin, CORS and input rules remain active.
- Give the token only to the trusted integration app. The app owns provider credentials, browser permissions, generated-app isolation and service handles.
- Model and tool choices are independent. Direct-provider/local-tool, external-model/local-tool, direct-provider/external-tool and external-model/external-tool requests share the existing engine.
- External tool names are routed explicitly. Unknown, disconnected or unavailable external handlers never fall back to local shell or filesystem effects.
- File APIs still address the MECA workspace. App documents, canvases and memory use external tools; they are not implicitly mounted as files.
- MECA's saved-session memory tools remain available to the agent even with `externalOnly`. They address only MECA's own committed conversation and execution records; app-owned memory still requires an external tool.

## Registration and protocol

The protocol identifier is `meca.host.v1`. HTTP bodies and RPC messages use the generated `api/meca/v1/host.proto` contract and standard Protobuf JSON rules: bytes are base64 and 64-bit integers are decimal strings.

| HTTP | RPC | Purpose |
| --- | --- | --- |
| `POST /v1/host` | `HostService.RegisterHost` | Register a protocol, app identity, catalog version, model descriptors and tool definitions |
| `GET /v1/host/events?connection_id=…&after=…` | `HostService.WatchHost` | Receive private execution calls and cancellation/release notices |
| `POST /v1/host/calls/{callId}/events` | `HostService.RespondHost` | Return ordered normalized responses |

`HostRegistration.registration_json` contains UTF-8 JSON with this shape:

```json
{
  "protocol": "meca.host.v1",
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

Tool definitions use existing MECA `Parameter` values. Effects are Read=0, Change=1, Command=2 and ProcessControl=3. Full arbitrary JSON Schema is not accepted. `codemode`, Team tools and [saved-memory tools](tools.md#tool-catalog) are reserved; external functions appear inside the `tools.*` catalog. Collisions with reserved names or enabled local tools fail during routing setup.

An optional registration `key` makes an identical registration retry idempotent after a lost acknowledgement; changed content with that key conflicts. Registration returns a temporary connection ID and protocol limits. A second registration requires `replace` equal to the current connection ID and no in-flight calls. An app/version catalog is immutable; changing it requires a new version. Replacement invalidates old connection responses. Re-register after an app restart instead of treating uncertain old deliveries as new execution requests.

## Model selection and request context

Use the existing model commands with an `external` reference and no direct provider, endpoint or credential fields:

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

`start.hostContext` is optional request data:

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

- `selectionJson` optionally carries base64-encoded JSON observations. Selection observations are labeled as untrusted data and grant no permissions.
- `toolVersion` selects external tool routing. Without it, ordinary local tools remain selected. `externalOnly` retains local skill readers and external tools; it excludes ordinary local effect tools.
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
| `tool.prepare` | Frozen `Call`, `Settings`, request `Context`, `Binding` | `Ref`, echoed `Binding`, `Revision`, `Approval` |
| `tool.execute` | Frozen `Prepared`, same `Call`, `Approved` | Echoed `Ref`, `Binding`, normalized `Result` |
| `cancel` | Call ID in the envelope | Cancel owned work and collect actual partial effects |
| `release` | Preparation reference in the envelope's call-ID field | Release unused preparation resources |

Important wire values:

- `NativeCall.Arguments`, result `Content`/`Capture`, image data and opaque `ReasoningState` are base64 bytes. Preserve their originals without decoding JSON numbers through JavaScript `Number`.
- Native provenance `Sequence`, usage `Input`/`Output`, request `IdleTimeout`, event `DecodeDuration` (nanoseconds) and `InputBytes` are decimal strings. Absent usage differs from a reported zero. Cost remains optional.
- Only tokenizer measurements populate `InputTokens`; an estimate or unknown count uses zero and the existing engine estimation path. Token comparison is optional and failure retains the original JSON representation.
- Stream events preserve `Delta`, displayable `Thinking`, `Retry`, `ReplaceOutput`, usage and completion. Send calls and continuation state only with completion. An `event` response cannot contain `Done=true`; a `done` response must contain it for model generation.
- Private continuation is forwarded only to the matching source/model. It is not included in ordinary task SSE.
- `failed` carries a normalized failure code, with context-capacity fields for `context_limit`, `image_input` or `output_limit`. Raw app/provider exception messages are not accepted or forwarded. Return only normalized codes and bounded capacity facts; keep credentials, tickets and continuation out of public failures.

## Approvals, effects and cleanup

- Preparation must perform no effects and must remain valid after its preparation context ends. MECA releases unused tickets at the next preparation, run cleanup or rejection, including recognizable references in rejected response bodies.
- MECA binds the plan to frozen arguments, request context and connection generation. Mutating external effects require the existing approval flow; `all_mighty` keeps its existing automatic-approval meaning.
- The app must atomically recheck the current target and revision at execution. Return `stale_target` without starting an effect when the approved plan is stale. App/browser permission denial remains authoritative even after MECA approval.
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

[Host contract checks](development.md#external-host-verification) cover the production HTTP/RPC composition, Code Mode, approvals and SQLite. [Generated bindings](server.md#development-and-generation) define the transport messages.
