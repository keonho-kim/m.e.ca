# Server API

The API runs without a TTY in `server`/`full`; embedded WebUI requires `full`. Workspaces, sessions, tasks and events share one execution contract.

- The first line of `meca --help` identifies the distribution.
- [Product](../SYSTEM.md) · [WebUI integration](server.md#browser-integration).

Clients submit tasks through `--server`. Add `--external-host` when a trusted app also handles calls from MECA using its own provider connection or tools. The normal task API remains the entry point for both configurations. [Choosing a connection](host.md#server-clients-providers-and-execution-hosts).

## Startup

- `server` still requires --server. It rejects argument-free conversation startup, resume, --print, --mode json, --export, --diagnose and --ui before configuration/storage initialization.
- Use APIs for diagnostics, history, images, files, teams and tools. Install/uninstall/upgrade/develop/help remain available.

```sh
meca --server                         # SSE, 127.0.0.1:8787
meca --server --ui                    # full only, /ui/
meca --server --concurrency 4
meca --server --external-host         # Allow a trusted app to register models and tools
meca /path/to/project --server --protocol socket
meca /path/to/project --server --protocol grpc --listen 127.0.0.1:8788
meca --server --session session_XXXXXXXXXXXXXXXXXXXXXXXXXX
```

| Option | Default/meaning |
| --- | --- |
| --server | Serve startup project and registered workspaces |
| --ui | Embedded UI/browser authentication in full server mode |
| `--external-host` | Enable the private Bearer-authenticated [Host API](host.md#registration-and-protocol). Off by default. |
| --protocol sse/socket/grpc | Default sse; choose native transport |
| --listen IP:port | 127.0.0.1:8787 |
| --session ID | Select a conversation in the current project |
| --token-file PATH | ~/.meca/server.token |
| --tls-cert / --tls-key | Both required outside loopback |
| --allow-host authority | Repeatable exact Host authority |
| --allow-origin scheme://host:port | Repeatable exact Origin |
| --concurrency N | Positive task cap, default one; no fixed product maximum |

- socket is WebSocket; grpc includes gRPC/gRPC-Web/Connect. Every transport also exposes common HTTP controls/events/attachments.
- UI is served at /ui/; interactive loopback startup opens a browser, otherwise use the printed address.
- Only one server owns a canonical startup project; session locks reject conversations opened elsewhere.
- Reopening or deleting a retiring session waits for its writer cleanup. The wait honors request cancellation; active work still blocks deletion.
- Workspaces share execution slots, attachments, events and effect gates. One active task per session.
- Full slots return 429/resource_exhausted; admitted duplicate keys return their original task.
- Concurrency limits task count, not preallocated resources. HTTP/connections/memory/storage have separate budgets. Team participants share their user's loop/budget.
- Editing/folder/mutation paths are canonicalized before and after locking. Serialize only overlapping/ancestor scopes FIFO; cancellation removes waiters.
- Unknown-scope shell/agent effects retain whole-workspace ownership while execution or live children remain; after both end, others can proceed during model waits.
- [WebUI](usage.md#webui-getting-started) · [Host boundary](execution-boundary.md).

## Authentication and network

- Server tokens are separate from provider keys.

| Token boundary | Behavior |
| --- | --- |
| Default path | ~/.meca/server.token |
| Startup | Prepare a new token; atomically replace the private file after listen succeeds |
| Existing file | Require execution-user ownership/private regular file; preserve malformed files and reject startup |
| Listen failure | Preserve previous token |
| Running | Share the memory token for auth/redaction |
| Restart | Invalidate old token/cookies |
| Ownership | One server per token path; parallel servers need separate pre-created parent/path |
| Shutdown | Release ownership; retain adjacent .lock file |

- Print `Server token: …` once to stdout after readiness. Output failure closes the server and returns error. Exclude tokens from operational logs, events and URLs.
- HTTP/SSE/RPC use Authorization: Bearer. Full UI login exchanges it for HttpOnly/SameSite=Strict cookies; cookie writes require exact Origin and X-Meca-UI:1.
- API-only server issues/accepts no UI cookies and registers no /ui/ or /v1/ui/* routes; authenticated UI requests return 404.
- Shutdown closes connections waiting for first headers; active responses finish within shutdown limits.
- External /v1/socket authenticates in its first text frame, once, within five seconds. Premature commands/timeouts close the connection.

```json
{"authenticate":"<token>"}
```

- Success: `{"reply":{"id":"authenticate","ok":{}}}`; commands/watch follow. [UI cookie authentication](server.md#browser-authentication) is separate.

| Network policy | Contract |
| --- | --- |
| Default Host | Listen address; loopback also accepts localhost, 127.0.0.1 and [::1] on that port |
| --allow-host | Exact proxy authority, including port when transmitted |
| --allow-origin | Exact scheme/host/port, repeatable, no wildcard |
| CORS | Same origin or exact allowlist match; echo allowed origin |
| Non-loopback binding | Certificate/key required; minimum TLS 1.2 |
| Loopback | Plain HTTP; grpc also supports cleartext HTTP/2 |
| HTTPS proxy | Loopback upstream allowed; certificates/CA installation are external |

```sh
meca --server --protocol grpc --listen 0.0.0.0:8787 \
  --tls-cert /private/server.crt --tls-key /private/server.key \
  --allow-host meca.example:8787 --allow-origin https://frontend.example
```

## Common commands

- [Protobuf](../api/meca/v1/service.proto) defines exactly one Command.operation and one Reply.result.

- JSON uses lowerCamelCase, string int64/uint64 and Base64 bytes. Reject unknown fields/duplicate operations.
- Omitted workspaceId selects the startup project; invalid IDs never fall back. id correlates replies; start.key prevents duplicate execution.

| Operation | Input/result |
| --- | --- |
| listWorkspaces | Empty → items/defaultId with id/path/name/activeTasks/error |
| addWorkspace | path → canonical registration/global save, list and selectedId |
| browseFolders | path/offset → folder-only directory from 200 examined entries |
| createFolder | Parent path/single name → directory path/parent; protected paths/effect gate apply |
| mutateFile | Unique key/path/list revision/sessionId plus name, folder or remove:true → receipt/status/path/confirmed references/partial error |
| lookupMutation | sessionId/key → durable result without effects |
| editorProbe | path/watchRevision → changed/content revision without body |
| sessionUsage | sessionId → persisted tokens/reported cost |
| deleteSession | sessionId → delete conversation/owned team files; reject active work/foreign locks |
| commandCatalog | Empty → browser-supported names/descriptions |
| parseInput | text → shared action/argument; reject !new/!quit/:q |
| suggestSkills | prefix → at most 32 name-prefix matches across metadata, no bodies |
| lookupRequest | sessionId/key → admission without new execution |
| diagnoseModel | Optional session plus a direct or external model selection → diagnostics without saving |
| editorRead | path → full text/revision/editable/reason, up to 2MiB |
| editorSave | path/text/revision → checked atomic replacement; new revision without body |
| listSkills | cursor/limit → items/nextCursor/diagnostics/diagnosticsTruncated; default/max 32 |
| getSkill | id → skill/revision/body; preview only |
| readSkillFile | id/relative path/offset/limit/revision → revision/text/mediaType/offset/nextOffset/totalBytes/binary; later pages require first resource revision |
| listSessions | cursor/limit → project page/nextCursor; default 50/max 100; unavailable explains unsupported DBs |
| selectSession | create:true or sessionId → state |
| closeSession | sessionId → release idle resources, idempotent when closed; retain DB |
| state | sessionId/taskId/afterTask/limit → page, default 32/max 100; defaultModel:true reads only global model |
| history | before/limit/sessionId → chronological project-session page; unopened sessions read-only; omission uses native selection |
| searchHistory | sessionId/query/cursor → redacted message/Thinking positions, UTF-8 1–256-byte query; excludes tool originals |
| detail | One source plus offset/limit/revision/sessionId/view → UTF-8 JSON/text fragments; later pages require revision |
| setModel | Session or defaultModel:true plus a direct provider/endpoint/model or external app/ref/version; optional thinking/reasoningEffort; remember also saves the global default for a session |
| setSettings | Change exactly one setting. `team` requires `sessionId`. `language` applies globally. |
| start | `sessionId`, `key`, `text` and optional `attachmentIds`, `paths` or `hostContext` → immediate task ID/state. Image-only requests are valid. |
| capabilities | API version/features/image-state-detail limits/concurrency/language/admission capacity and host enablement/limits |
| providers | IDs/names/default endpoints |
| discoverModels | Direct provider plus optional session/endpoint/credential/model, or external app/version/ref → catalog or model capabilities/context/notices; no settings/key save |
| directory | path/offset/limit → entries/next offset; default 100 |
| previewFile | path/offset/limit/revision → redacted UTF-8; default/max 64KiB; later pages need revision |
| fileSelections | sessionId → persisted paths |
| selectFile | sessionId/path/selected → persist selection |
| historyImage | sessionId/sequence/zero-based index → metadata; pixels via authenticated GET |
| draft | taskId/agent/generation/offset/limit/thinking/revision → live source page; changed generation conflicts |
| commands | taskId → synchronized active command IDs/agents/status/elapsed/last output; metadata only |
| resources | Current server RSS or error code |
| listTasks | sessionId/cursor/limit → durable tasks/sessionSummary/nextCursor; default 32/max 100; page metadata only, no bodies |
| taskStatus | taskId → task state |
| steer | taskId/text/paths → next safe decision boundary |
| cancel | taskId → cancellation request; request_finished confirms termination |

- Session models override global defaults; unselected sessions adopt the current default at admission. Omitted credentials on the same direct connection reuse saved references.
- `capabilities.host.enabled` reports whether the private channel is available. `capabilities.host.protocol` identifies its protocol. Register and subscribe an app before using its capabilities.
- `setModel.external` selects a registered model by `app`, `ref` and `version`. Omit direct provider, endpoint and credential fields. Use `start.hostContext.toolVersion` to select app tools independently for an individual task. [Request examples](host.md#model-selection-and-request-context).
- Global save uses defaultModel:true; session remember also saves globally. Global failure after session success retains the session model and reports partial completion.
- Prepare saved connections before first admission; connection failure still allows history/model reset. Reject active-session model changes; team changes apply next request.
- Team selection belongs to a conversation; interface language belongs to global configuration.
- Session/settings/admission preparation uses serial reservations; network/DB I/O runs outside state locks so state/events/cancel remain responsive.

| Common HTTP route | Contract |
| --- | --- |
| POST /v1/command | Command → Reply |
| GET /v1/events | Notification stream |
| POST /v1/attachments | Compressed image upload |
| GET /v1/tasks/{taskId} | Task Reply |
| POST /v1/tasks/{taskId}/cancel | Cancel request |

- Common APIs use bearer auth; full UI additionally supports cookies/static login.
- Skills are available before session selection; continue snapshots/cursors and restart after change/expiry. getSkill uses ID, resources use verified relative paths, #skill-name in start.text is explicit.
- [Uploads](models.md#image-user-attachments) · [Skill pages](skills.md#user-invocation-and-host-functions).
- Errors use Reply.error:{code,message}; HTTP maps to appropriate 4xx/5xx and never appends error JSON after writing a response.

| Failure | Result |
| --- | --- |
| Invalid ID/model | invalid_argument |
| Missing session/original | not_found |
| Cancelled control/read | canceled, HTTP 409 |
| Observation deadline | HTTP 504 |
| Capacity | resource_exhausted, HTTP 429 |

- RPC clients inspect both application Reply errors and transport/auth/framing/stream status.
- Persistence/capacity errors override cancellation. Cancelled reads after session changes require fresh state and only necessary rereads.

## Request state and restoration

- start.key binds one logical request to one execution.

- Keys: 8–128 bytes, scoped to session. Same key/input returns the task; different input conflicts.
- Digest includes native text, ordered attachment IDs and paths, plus supplied `hostContext`. The same key with changed app context conflicts. Expired/released attachments still permit duplicate lookup.
- Admission DB: `~/.meca/server-requests/<project-scope>/requests.db`; scope is canonical-path SHA-256. Store hash, identity and state rather than body; commit admission before effects and terminal state after execution.
- Current-process admissions are accepted/running/canceling; incomplete records from a prior process become interrupted/uncertain.
- Lost responses use lookupRequest; inspect effects before resubmitting a new key.

| Task.persistence | Meaning |
| --- | --- |
| pending | Current process owns admission/execution |
| confirmed | Terminal persistence confirmed |
| uncertain | Completion/effects cannot be confirmed |

- Failed terminal writes trigger an independent read unaffected by cancellation. Unknown completion returns completion_not_saved/uncertain and blocks new admissions in that process.
- Never automatically repeat effects/writes; unsupported storage formats preserve originals and fail.
- start.text=!compact requires idle session without images/paths; supports cancellation and persists summary/notice. [Compaction](configuration.md#prompts-and-compaction).
- Recheck current targets, revisions and instructions at execution. Started effects retain actual outcomes through cancellation and failure.
- Nested tools use parentExecutionId/executionId/batchId. Code/tool counts are JSON integer strings.
- Code result status/result/return_status/fallback/observations are tool bodies; TOOL_RESULT fetches parent/children independently. Model fallback truncation and API original limits remain distinct.
- Model-only JSON representation never rewrites history/detail. execution.statistics includes final usage/latest progress with startedAt/measuredMillis; activity is bounded progress, not authoritative originals.
- Model/skill/session/task/directory read admission: four; reject immediately when full. Long command metadata is a truncated prefix; resources reports RSS.
- [Code results](codemode.md#returns-and-execution-records) · [Browser restoration](server.md#browser-state-and-stream-restoration).

## SSE

- POST /v1/command exchanges JSON. GET /v1/events streams Notifications; Last-Event-ID precedes cursor for replay.
- workspace_id/session_id filter bodies; omission receives all. Task/generation transitions remain global. task_id narrows to one task.

```sh
curl --no-buffer -H "Authorization: Bearer $(cat ~/.meca/server.token)" \
  http://127.0.0.1:8787/v1/events
```

```json
{"id":"new-session","selectSession":{"create":true}}
```

```json
{"id":"submit","start":{"sessionId":"<returned-session-id>","key":"<stable-request-key>","text":"Review README"}}
```

- event is snapshot/event, id is the cursor and data is one JSON line. Omitted-body segments emit event:cursor with ID, never body/heartbeat content.
- Idle subscriptions remain open; [heartbeat](#streaming-and-heartbeat) keeps them observable.

## WebSocket

- Connect ws/wss /v1/socket and authenticate before commands/watches.

```json
{"command":{"id":"read-state","state":{}}}
```

```json
{"watch":{"cursor":"<last-cursor-or-empty>"}}
```

```json
{"unwatch":{}}
```

- Command IDs: 1–128 bytes; distinguish events/replies through Notification oneof and Reply.id.
- One subscription per connection; new watch joins/replaces the old. watch.taskId narrows scope.
- Unwatch/disconnect does not cancel work.

## gRPC, gRPC-Web and Connect

- grpc mode exposes three wire protocols through [Connect-Go](https://connectrpc.com/docs/go/grpc-compatibility/).
- /meca.v1.MecaService/Call: Command → Reply. /meca.v1.MecaService/WatchEvents: WatchRequest → streaming Notification.
- Native gRPC needs HTTP/2 through TLS or loopback cleartext; proxies must preserve streams/trailers.
- Browser gRPC-Web/Connect shares schemas with separate call/watch requests. Reconnect by cancelling the old watch and supplying cursor/taskId.
- Normal builds use checked-in Go bindings; generate other languages from Protobuf.

## Streaming and heartbeat

| Transport | Heartbeat |
| --- | --- |
| Schedule | After five seconds without application output, every second until output resumes |
| SSE | Flushed comment/blank line |
| External WebSocket/RPC | Notification event.kind=heartbeat |
| Embedded UI | event:heartbeat, empty payload |

- Heartbeats never enter cursor/history/replay/usage or overwrite replay position. Other tasks do not reset task-filtered idle grace.
- Flush first output/delta, controls, completion and heartbeat immediately. Continuous deltas flush at received-batch end/about 64KiB without an extra timer/queue.
- Unsubscribe/write failure ends observer waits/timers. FileChange signals change/rescan only.

## Events, reconnection and lifetimes

- Cursor combines process epoch and monotonic sequence. Restart changes epoch; selected-session changes do not.
- Events carry actual scope, run/generation, task sequence, occurredAt and available error code.
- New/expired/foreign-epoch cursors receive snapshots; retained cursors replay later events.
- Read history separately after snapshots; page backwards with before until empty.
- Default snapshot session/model/team follows native selection; active tasks/executions page with state.afterTask=nextTask. Task filters construct only their state; drafts retain task identity.
- Draft identity is task/agent/generation; assistant_delta appends, draft_reset replaces, progress/response/thinking are complete bodies.
- committed means generation persistence, but retain drafts until fresh history confirms. Read live originals through draft, later detail via historySequence/tool reference; discard pages on generation/reset/revision changes.
- Release memory drafts matching history and route reads to history. Large temporary originals remain until request end/next generation.
- Detail JSON is public presentation, independent of Go/DB internals.

| Detail kind | Body |
| --- | --- |
| tool | Full presentation event |
| message | Sequence and message id/role/content/incomplete |
| event | Sequence/full event |

- Events include available kind/agent/final/run/text/thinking/call/change preview and call/output/operation/reference/usage/statistics/team.
- Calls retain execution/parent IDs, provider ID, name and arguments; references retain session/sequence. Arguments/output preserve original JSON and numeric notation; 64-bit metadata integers are strings.
- Operations expose actual execution/status/command/result/failure/process/file observations, excluding checkpoints, provider continuation, captures and private execution candidates.
- Detail views: DOCUMENT (default JSON), TOOL_REQUEST/TOOL_RESULT (separate JSON), TEXT/THINKING (history body).
- Assemble UTF-8 text fragments through nextOffset under one revision. Server/source/redaction/view changes conflict. [Paging/search](server.md#browser-original-body-pages-and-history-search).

### Input and connection limits

| Resource | Limit |
| --- | --- |
| Control / prompt | 17MiB / 16MiB |
| Input reservations | 32MiB total, reads reserved in 32KiB units |
| Upload reservations | Separate 128MiB |
| TCP | 64 before HTTP/TLS parsing, including idle |
| Ordinary HTTP / observation / controls | 32 / 16 / 4 |
| HTTP/2 streams/connection | 37: ordinary 32, controls four, rejection spare one |
| Headers / body-frame reads / writes | 5 / 30 / 15 seconds |
| Socket authentication | Five seconds |
| JSON response encoding | 32MiB total until send completes |

- Decoded commands retain reservations through reply; compressed RPC reserves 17MiB before decompression, then adjusts.
- Clear read deadlines after complete input; return completed-command reservations before awaiting the next frame.
- Close excess connections immediately; reject capacity before admission. Namespaced task cancellation use independent control admission.
- Negotiate gzip only for large JSON; bound correlation IDs even in exhausted-resource errors.

### Read and cache limits

| Resource | Limit |
| --- | --- |
| Session page | 1–100, default 50 |
| Session snapshots | Two minutes; eight/8MiB total, 2MiB each; IDs/sort times only |
| History page | 1–100, default 32 |
| History display / original restoration | 32MiB / 512MiB; one large restoration |
| Detail page | 1–65536 bytes, default 65536 |
| Detail/file cache | Four documents, 64KiB memory each, 64MiB compressed files total |
| Independent compressed blocks | 64KiB; restore requested pages only |
| Shared payload reservations | 512MiB across originals/journal conversion |
| Weighted original admission | Eight: small history/image metadata one, editor/preview/detail two, image restore/resize five |

- Catalog cursors bind project/order/process; changes/expiry/restart require new pages. Continue by saved IDs/times; skip changed/deleted sessions and see them in a fresh list.
- Previews verify complete integrity with small scratch buffers; large original size alone does not reject display.

- Indexed narrative and tool originals, field lists and selected top-level fields stream into masked documents without full event hydration. Complete-document and unsupported representations retain admitted restoration. Aggregate reservation policy additionally applies; see [memory ownership](memory.md#resource-ownership).
- Large-read/admission/payload exhaustion returns resource_exhausted without waiting/deletion/truncation; return reservations.
- Cache/disk shortage falls back to uncached page reads. Export has separate budgets. Return image-metadata reservations before decode admission; decode/source-byte budgets still apply.
- Logical reservations differ from OS RSS.

### Event, draft and image limits

| Resource | Limit |
| --- | --- |
| Event retention | First of 2048 entries / 8MiB |
| Event body/Thinking | 16KiB each; split large deltas |
| Snapshot drafts | 4KiB each body/Thinking per source, 512KiB total; truncated/byte totals supplied |
| Draft memory | 16MiB originals/previews, 128KiB per original field |
| Draft temp files | 512MiB process-wide; release on reset/end |
| Steering queue | 16 entries / 1MiB |
| Native task error | 4KiB; check before reading |
| Temporary images | 16 / 256MiB / five minutes |
| Input images | 64MiB and 67108864 pixels each; eight/128MiB per request |
| Shared image decode | 768MiB |
| Stored thumbnails | 256px PNG; cache 32/4MiB |
| Observer-shared events/JSON | 128/1MiB only while concurrently observed |

- Temporary image bytes are immutable loans; shutdown cancels/joins expiry timers.
- Stored image routes enforce authentication/session access even when unselected. Thumbnails handle JPEG/PNG/WebP EXIF and coalesce same-source work.
- Cache hits recheck source metadata, DB/WAL and access; retain read loans through send. Originals/thumbnails are no-store.
- Redaction changes/last observer release evict shared events.

### Storage and shutdown

| Resource | Limit |
| --- | --- |
| Project conversation allocations | 4096 |
| Server admission records | 100000 |
| Session DB pages | 512MiB; preserve existing excess and block growth |
| New allocation/capture growth | Require 1GiB free space |
| Executor retrievable logs/results | 256MiB / 256 entries |

- Checkpoint WAL while allowing additional space for active readers.
- Return reservations exactly once only for confirmed pre-publication failure; retain after attempted publication/commit or uncertain outcome.
- From 90% log storage_capacity_low. At capacity reject new allocations only; keep reads/deduplication/completion.
- Never delete existing DBs/admissions or reset uncertain counters automatically. These limits are separate from OS quotas.
- Evict oldest DB-confirmed retrievable results first; preserve unconfirmed output and fail on exhaustion.
- Atomic replacement may need one extra file's space. Temp-file expiry never removes DB/export originals.
- Slow/broken observers close only their connection; admitted tasks continue in server context.
- Shutdown blocks admission, cancels/joins models/tools, then releases executors/clients/DBs/locks.
- After forced exit inspect persistence/effects without replay.

## Development and generation

| Owner | Responsibility |
| --- | --- |
| internal/commands/server | Tasks, selected/execution sessions, events, original read loans |
| internal/serverapi | Auth, transport and public projections |
| internal/serverapi/eventstream | Heartbeat/SSE |
| internal/serverapi/detail | Redaction/page cache |
| internal/storage/serverrequests | Admission/termination persistence |

- Normal builds use checked-in bindings; regeneration uses protoc and pinned generators.

```sh
go build -modfile=devtools/go.mod -o bin/devtools/ \
  google.golang.org/protobuf/cmd/protoc-gen-go \
  connectrpc.com/connect/v2/cmd/protoc-gen-connect-go
PATH="$PWD/bin/devtools:$PATH" protoc -I api \
  --go_out=internal/serverapi/gen --go_opt=module=github.com/keonho-kim/meca/internal/serverapi/gen \
  --connect-go_out=internal/serverapi/gen --connect-go_opt=module=github.com/keonho-kim/meca/internal/serverapi/gen \
  api/meca/v1/*.proto
```

- Edit api/meca/v1/*.proto and regenerate descriptors/messages/RPC bindings together. Never manually edit/split generated files; they are exempt from 350 lines.

## Concurrent reads and session ownership

- state session/task mismatch is invalid_argument. Session replies/events use actual target sessions. Single-task reads avoid sorting/copying all tasks.
- Reopening a retired writer waits for that session’s cleanup to release its lease. Cancellation stops the wait before storage or admission; ongoing tasks and observers retain their independent lifetimes.
- Explicit-session history/detail uses read loans; closing cancels/joins readers. Cleanup failure on replacement requires fresh snapshot/state.
- Rejoining peers increment generation and invalidate old pages. Draft spool failure releases its resources while preserving model work.
- Deselect exact stored paths even after move/deletion or prior deselection. Missing image sequences return 404/not_found.

## Workspace resources and file watches

- Global workspaces store canonical absolute paths and open lazily. Keep four idle runtimes excluding default, active loans/executions/uploads and uncertain storage.
- Reopening waits for closing; shutdown joins every cleanup.
- GET /v1/files/events and RPC WatchFiles observe one directory under common observer limits; cancellation releases watcher/workspace loan.
- Per-workspace mutation DB: 100000 receipts, 32MiB pending bodies/reservations and 64MiB DB. Reserve result storage before effects; unknown completion after restart is uncertain.
- [Mutations](server.md#common-commands) · [UI observer](server.md#browser-observers-and-recovery).

## Public history and presentation events

| Type | Body |
| --- | --- |
| HistoryItem | sequence/truncated plus exactly one message/event/completion |
| message | User/agent text and image metadata |
| completion | COMPLETED, FAILED, INTERRUPTED or EXHAUSTED plus statistics |
| Public Event | Exactly one message/work/notice/tool/completion |
| Team speech/contribution | message or work.summary/details |
| notice | RETRYING, COMPACTION_STARTED, COMPACTION_FINISHED, SKILL_READ and skill metadata |

- Membership, task and usage transitions are controls without display prose. Notices/completion never carry arbitrary answers; termination detail uses history sequence.
- request_finished.historyThrough/Task.historyThrough confirms display history; HistoryPage.through reaching it permits retiring live completion.
- historySequence is public storage position, originalReference identifies source session/order, and network cursor is separate.
- request_finished.outcome/HistoryItem.completion is execution outcome. Admission answered means terminal persistence; omit outcome when unconfirmed.


## Browser integration

### Browser authentication

| Endpoint | Behavior |
| --- | --- |
| GET /ui/ | Static connection page |
| POST /v1/ui/login | Bearer server token exchanged for an eight-hour cookie |
| GET /v1/ui/session | authenticated/buildId; Host/Origin checked even anonymously |
| POST /v1/ui/logout | Revoke cookie/cancel its observers |
| GET /v1/ui/events | Same-origin cookie WebSocket |
| POST /v1/ui/pick-folder | Local OS folder picker |
| POST /v1/ui/thumbnail | Temporary upload preview |

- Cookies are HttpOnly, SameSite=Strict, Secure under TLS, scoped to /v1, with address-specific names. Retain at most 64 hashes/expiry/cancellation records.
- Logout/replacement/expiry/shutdown cancels that cookie's observers, preserving accepted engine work and independent bearer clients.
- Cookie POST/DELETE requires exact same Origin and X-Meca-UI:1 plus Host/TLS checks.
- Never store tokens in URLs, localStorage or HTML; reauthenticate after restart/expiry.
- Folder picker requires cookie plus loopback Host/peer. One at a time; competing requests return 409.
- Picker success returns an absolute path; cancellation an empty path. Unsupported desktops return 503 and use server browsing, also used remotely.
- Execution failure returns 500; two-minute timeout returns 504. Log folder_selection_failed/classified errors without raw OS paths/details. Disconnect/logout/shutdown cancels selection.
- addWorkspace handles policy, deduplication and storage after picking; workspaces.selectedId identifies selection.
- Upload/delete/basic controls/image HTTP accept X-Meca-Workspace; namespaced URLs use their path workspace.
- File watch URL: /v1/files/events?workspace_id=...&path=...; refresh means reread that directory.

### Browser observers and recovery

- /v1/ui/events is available independently of --protocol in full UI mode. One page shares one connection for at most two task/file subscriptions.

| Frame | Effect |
| --- | --- |
| id + /v1/events?workspace_id=...&session_id=...&cursor=... URL | Task subscription |
| id + /v1/files/events?workspace_id=...&path=... URL | File subscription |
| Existing id/new URL | Cancel/join old subscription, then replace |
| id without URL | Unsubscribe |
| id:ack, ack:true | Acknowledge processed/discarded frames |

- Server envelope: id and messages[{event,payload}], where event is event/snapshot/heartbeat/error; payload is native Notification/FileChange or Error.
- At most four unacknowledged frames. Batch deltas up to 128/about 256KiB; controls send immediately. Oversized single messages remain intact.
- Unsubscribe/logout/disconnect cancels and joins reads/writes.
- Page exit/offline closes observation; pageshow/online reauthenticates and gets a fresh snapshot.
- Reconnect delay: 1–5 seconds ±25%; ordinary reads 15 seconds; authentication/handshake ten seconds.
- Separate query-network and auth state; never resubmit admitted commands.
- Recovery must not import the failed module. Compare server/bundle build IDs and offer explicit reload.
- Warn on exit only for input/unsaved files. Retain one unsaved document in memory for download or explicit discard.
- Auth expiry clears API key fields, protected queries, observers and pending reads while preserving unsent input/edit drafts.

### Browser state and stream restoration

- Validate body types, statistics and identities before applying HTTP, stream or snapshot data.

1. Read the first snapshot cursor; page nextTask through state.afterTask and merge intervening events by task ID.
2. Scope task views with state.taskId/subscription taskId; exclude other tasks' drafts and models.
3. Order by cursor/task sequence; identify drafts by task/agent/generation. Heartbeat does not advance cursor.
4. Fetch truncated draft pages at default/maximum 64KiB using revision/nextOffset.
5. Discard pages on generation/reset. At termination use taskStatus/history/detail.
6. Release live drafts/activity only after history.through reaches historyThrough; verify the read-start revision before retiring newer state.

- State pages reflect their individual read times, not one atomic task-list snapshot.
- Draft byte totals describe received originals; continue with source-byte nextOffset, never redacted string length.
- committed confirms generation persistence; wait for fresh history/historySequence before release. progress, team_progress and tool_started are handoff boundaries too.
- Deduplicate team historySequence and skill originalReference. Preserve completed bodies until history confirms; released-memory snapshots may use a matching task/agent/presentation/historySequence public preview.
- Same-epoch/conversation reconnect preserves unconfirmed completed output within display bounds; different epochs/conversations do not inherit it.
- Missing selected team members return to all-members view.
- Reject processed cursors and late old-epoch frames before deltas, caches or queues; new snapshots replace the receive cursor.
- Retain compact final usage/statistics after live cleanup.
- tool.batchId groups parallel waves in one run/agent; do not merge serial work by time/name. Identify calls by run/agent/executionId, independently of reused provider callId.
- Tool phase: UNSPECIFIED, PENDING, RUNNING, SUCCEEDED, FAILED, INTERRUPTED, SKIPPED with TOOL_PHASE_ prefix. A returned but active background command stays RUNNING.
- Compare source-reference sequences; stale/unknown-order observations cannot overwrite confirmed state.
- presentation combines an opaque request ID and 20-digit decimal ordinal with a dot. Teams share the issuer; storage/completion/reconnect retain it.
- Within-request display uses presentation; cross-request display uses history. Missing IDs retain history order. Cursors/history sequences are delivery/confirmation positions, not display ordinals.
- Draft startSequence/activity sequence preserve publication order; completion updates its starting tool row.
- Narrow activityTruncated reads by task. Use execution.statistics; missing cost differs from zero.
- SSE body scope uses workspace_id/session_id; empty session means no body subscription. Control, usage, settings, deletion, generation and reference transitions remain global. event:cursor advances only replay position for omitted bodies. UI reconnect always reads a fresh snapshot.
- [History](server.md#public-history-and-presentation-events) · [State](server.md#request-state-and-restoration).

### Browser file and image pages

- Directories continue nextOffset/more under the first revision. Changed lists conflict/restart; cache hits still recheck policy/path/entries.
- Start listing after the watch's initial refresh to avoid duplicate reads.
- File previews reuse the offset-zero revision for the same path; immutable caches may retain originals. Missing cache, changed source or redaction conflicts; access policy always rechecks.
- Release references with stored fileSelections paths and selected:false, even after file deletion.
- Queues keep original File/Blob and upload just before submission. Temporary expires_at/lifetime_seconds differs from execution borrowing/durable image lifetime.
- GET /v1/attachments/{id} returns metadata only.
- Stored originals use authenticated /v1/workspaces/{workspaceId}/sessions/{sessionId}/images/{sequence}/{index} with actual MIME bytes.
- ?thumbnail=1 returns a no-store PNG capped at 256px under the same policy; omission returns originals.
- Metadata excludes pixels; unknown bytes is zero. promptBytes/commandBytes are body/wire limits, separate from total draft retention.

### Browser original-body pages and history search

- Detail uses UTF-8 byte pages. Carry the offset-zero revision forward and discard prior pages on server/source/redaction changes.

| View | Requirement/result |
| --- | --- |
| DOCUMENT or omitted | Structured JSON |
| TOOL_REQUEST / TOOL_RESULT | Tool reference; arguments/result separately |
| TEXT / THINKING | historySequence; text/plain |

- Return text/offset/nextOffset/totalBytes; nextOffset ends at a complete UTF-8 character. No progress within limit is invalid_argument. Never compute offsets from string length.
- View belongs to revision/cache identity; never merge views/revisions.
- Request views skip result hydration and vice versa. JSON pages are fragments, not standalone documents.
- UI pages are 32KiB; collapse/modal close cancels reads and releases caches. Conflicts restart. API pages max 64KiB plus restoration budget.
- listFields:true lists top-level TOOL_REQUEST/TOOL_RESULT fields; field selects one returned name. Strings decode to text, other values remain JSON text, Content-Type text/plain.
- field/listFields are mutually exclusive; field belongs to revision. Limits: 64 fields, 4096 total name bytes, 512 bytes/name. Duplicate/redaction-changed/unrepresentable keys return an empty list; use the whole document.
- UI large results allow at most four simultaneously open fields.
- searchHistory performs case-insensitive substring search over saved messages/Thinking, excluding tool originals. Query: UTF-8 1–256 bytes; scan 16 history entries/512KiB per request.
- Continue empty-result pages with cursors bound to workspace/conversation/query/source revision. Search after redaction without a second index DB/source copy.
- Use sequence/thinking/offset/revision with detail to navigate unmounted history.

### Browser operational state

- Original-resource shortage returns resource_exhausted immediately. Prioritize current reads and cancel obsolete view requests.
- Controls have separate admission through namespaced task cancellation routes.
- requestRecords/requestCapacity are conservative allocations. Log from 90%; at capacity reject only new allocations, preserving reads, deduplication and completion.
- Backups include sessions, admission DBs and recovery resources. Do not arbitrarily delete counters/deduplication records.

### Browser completion, queues and editing

- Render completion state/statistics from HistoryItem.completion; termination details use that sequence's detail.
- Submit queued work only after successful request_finished/restored outcome. Unknown outcomes stop the queue.
- Group Code Mode by run/agent/parent execution; update each child by its executionId. Provider issues parent call IDs, executor issues inner IDs; started/completed/background updates retain execution identity.
- Parent fallback.outputs and original child results are separate. Validate single result/request/workspace identity before applying HTTP replies.
- editorRead returns full text/revision/editable/reason. editorSave rechecks actual source and atomically replaces complete text; identical text skips writing and replies with revision only.
- Accept regular UTF-8 files up to 2MiB; reject redacted, binary or invalid UTF-8 saves. Browser checks capabilities.editorBytes before input/paste. Never save preview pages as originals.
- FileChange.changedNames/rescan are hints; editorProbe confirms path/watchRevision. Equal watch revisions avoid body reads; changed revisions compare content; save finally checks actual bytes.
- [Completion](server.md#public-history-and-presentation-events) · [Execution IDs](server.md#request-state-and-restoration).

### Browser attachment previews and static assets

- Capabilities: imageTypes, imagePixels (64Mi pixels), previewDecodePixels (8Mi pixels), thumbnailEdge (256px).
- Inspect headers first; decode/resize small images serially. Large/unsupported inputs use authenticated POST /v1/ui/thumbnail, receive at most 256px PNG and never enter the attachment DB.
- Apply server pixel/memory admission. Animation previews use representative frames; retain original Files for model input and revoke display URLs on card removal.
- Only hashed /ui/assets/ files are immutable. Revalidate index, favicon and build metadata.
- Security headers block object-src, set same-origin CORP and feature-specific Permissions-Policy; Trusted Types is report-only.
- No external report endpoints or prompt/key/file forwarding. Cookie/Origin/CSP and external bearer contracts remain independent.
