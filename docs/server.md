# Server API

The API runs without a TTY in `server`/`full`; embedded WebUI requires `full`. Workspaces, sessions, tasks, approvals and events share one execution contract.

- The first line of `meca --help` identifies the distribution.
- [Product](../SYSTEM.md) · [WebUI integration](webui-api.md).

External apps can supply model calls and tool implementations through the optional [execution host API](host.md). Enable it with `--external-host`; ordinary task and approval APIs stay shared.

## Startup

- `server` still requires --server. It rejects argument-free conversation startup, resume, --print, --mode json, --export, --diagnose and --ui before configuration/storage initialization.
- Use APIs for diagnostics, history, images, files, teams and tools. Install/uninstall/upgrade/develop/help remain available.

```sh
meca --server                         # SSE, 127.0.0.1:8787
meca --server --ui                    # full only, /ui/
meca --server --concurrency 4
meca /path/to/project --server --protocol socket
meca /path/to/project --server --protocol grpc --listen 127.0.0.1:8788
meca --server --session session_XXXXXXXXXXXXXXXXXXXXXXXXXX
```

| Option | Default/meaning |
| --- | --- |
| --server | Serve startup project and registered workspaces |
| --ui | Embedded UI/browser authentication in full server mode |
| --external-host | Enable private app-owned model and tool execution; disabled by default |
| --protocol sse/socket/grpc | Default sse; choose native transport |
| --listen IP:port | 127.0.0.1:8787 |
| --session ID | Select a conversation in the current project |
| --token-file PATH | ~/.meca/server.token |
| --tls-cert / --tls-key | Both required outside loopback |
| --allow-host authority | Repeatable exact Host authority |
| --allow-origin scheme://host:port | Repeatable exact Origin |
| --concurrency N | Positive task cap, default one; no fixed product maximum |

- socket is WebSocket; grpc includes gRPC/gRPC-Web/Connect. Every transport also exposes common HTTP controls/events/attachments/approvals.
- UI is served at /ui/; interactive loopback startup opens a browser, otherwise use the printed address.
- Only one server owns a canonical startup project; session locks reject conversations opened elsewhere.
- Reopening or deleting a retiring session waits for its writer cleanup. The wait honors request cancellation; active work still blocks deletion.
- Workspaces share execution slots, attachments, events and effect gates. One active task per session.
- Full slots return 429/resource_exhausted; admitted duplicate keys return their original task.
- Concurrency limits task count, not preallocated resources. HTTP/connections/memory/storage have separate budgets. Team participants share their user's loop/budget.
- Editing/folder/mutation paths are canonicalized before and after locking. Serialize only overlapping/ancestor scopes FIFO; cancellation removes waiters.
- Unknown-scope shell/agent effects retain whole-workspace ownership while execution or live children remain; after both end, others can proceed during model waits.
- [WebUI](webui-design.md#getting-started) · [Host boundary](execution-boundary.md).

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

- Success: `{"reply":{"id":"authenticate","ok":{}}}`; commands/watch follow. [UI cookie authentication](webui-api.md#embedded-browser-authentication) is separate.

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
| listWorkspaces | Empty → items/defaultId with id/path/name/activeTasks/pendingApprovals/error |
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
| setSettings | One permission/team/language; team requires sessionId, language is global |
| start | sessionId/key/text and optional attachmentIds/paths → immediate task ID/state; image-only valid |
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
| approve | taskId/approvalId/allow → decision result |
| steer | taskId/text/paths → next safe decision boundary |
| cancel | taskId → cancellation request; request_finished confirms termination |

- Session models override global defaults; unselected sessions adopt the current default at admission. Omitted credentials on the same direct connection reuse saved references.
- External selections use `external:{app,ref,version}` and cannot include provider, endpoint or credential fields. App-owned tools are selected separately through `start.hostContext`; see [execution hosts](host.md).
- Global save uses defaultModel:true; session remember also saves globally. Global failure after session success retains the session model and reports partial completion.
- Prepare saved connections before first admission; connection failure still allows history/model reset. Reject active-session model changes; team changes apply next request.
- Reject global permission changes while any task is active; values are default/all_mighty. Team is per session; language/permission global.
- Session/settings/admission preparation uses serial reservations; network/DB I/O runs outside state locks so state/events/cancel remain responsive.

| Common HTTP route | Contract |
| --- | --- |
| POST /v1/command | Command → Reply |
| GET /v1/events | Notification stream |
| POST /v1/attachments | Compressed image upload |
| GET /v1/tasks/{taskId} | Task Reply |
| GET /v1/tasks/{taskId}/approvals | Task-only approval state |
| POST /v1/tasks/{taskId}/approvals/{approvalId} | Explicit boolean allow; omission/wrong type rejected |
| POST /v1/tasks/{taskId}/cancel | Cancel request |

- Common APIs use bearer auth; full UI additionally supports cookies/static login.
- Skills are available before session selection; continue snapshots/cursors and restart after change/expiry. getSkill uses ID, resources use verified relative paths, #skill-name in start.text is explicit.
- [Uploads](images.md#user-attachments) · [Skill pages](skills.md#user-invocation-and-host-functions).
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
- Approval IDs bind once to server-issued task/approval identities; reused, foreign or closed approvals conflict. All Mighty omits approval_required and records its source.
- Recheck target, revision and instructions at execution. detail.approvalId supplies full evidence. Denial/cancel/deadline/five-minute wait closes approval.
- Nested tools use parentExecutionId/executionId/batchId. Code/tool counts are JSON integer strings.
- Code result status/result/return_status/fallback/observations are tool bodies; TOOL_RESULT fetches parent/children independently. Model fallback truncation and API original limits remain distinct.
- Model-only JSON representation never rewrites history/detail. execution.statistics includes final usage/latest progress with startedAt/measuredMillis; activity is bounded progress, not authoritative originals.
- Model/skill/session/task/directory read admission: four; reject immediately when full. Long command metadata is a truncated prefix; resources reports RSS.
- [Code results](codemode.md#returns-and-execution-records) · [Browser restoration](webui-api.md#state-and-stream-restoration).

## SSE

- POST /v1/command exchanges JSON. GET /v1/events streams Notifications; Last-Event-ID precedes cursor for replay.
- workspace_id/session_id filter bodies; omission receives all. Task/approval/generation transitions remain global. task_id narrows to one task.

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
- Default snapshot session/model/team follows native selection; active tasks/executions page with state.afterTask=nextTask. Task filters construct only their state; approvals/drafts retain task identity.
- Draft identity is task/agent/generation; assistant_delta appends, draft_reset replaces, progress/response/thinking are complete bodies.
- committed means generation persistence, but retain drafts until fresh history confirms. Read live originals through draft, later detail via historySequence/tool reference; discard pages on generation/reset/revision changes.
- Release memory drafts matching history and route reads to history. Large temporary originals remain until request end/next generation.
- Detail JSON is public presentation, independent of Go/DB internals.

| Detail kind | Body |
| --- | --- |
| tool | Full presentation event |
| message | Sequence and message id/role/content/incomplete |
| event | Sequence/full event |
| approval | Preview/command directory/findings with commands/reasons/targets |

- Events include available kind/agent/final/run/text/thinking/call/approval source/change preview and call/output/operation/reference/usage/statistics/team.
- Calls retain execution/parent IDs, provider ID, name and arguments; references retain session/sequence. Arguments/output preserve original JSON and numeric notation; 64-bit metadata integers are strings.
- Operations expose actual execution/status/command/result/failure/process/file observations, excluding checkpoints, provider continuation, captures and private execution candidates.
- Detail views: DOCUMENT (default JSON), TOOL_REQUEST/TOOL_RESULT (separate JSON), TEXT/THINKING (history body); approvals allow DOCUMENT only.
- Assemble UTF-8 text fragments through nextOffset under one revision. Server/source/redaction/view changes conflict. [Paging/search](webui-api.md#original-body-pages-and-history-search).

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
- Close excess connections immediately; reject capacity before admission. Namespaced task approvals/cancel use independent control admission.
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
- Shutdown blocks admission, cancels/joins models/tools/approvals, then releases executors/clients/DBs/locks.
- After forced exit inspect persistence/effects without replay.

## Development and generation

| Owner | Responsibility |
| --- | --- |
| internal/commands/server | Tasks, selected/execution sessions, approvals, events, original read loans |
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
- [Mutations](webui-api.md#ui-and-api-mapping) · [UI observer](webui-api.md#embedded-observer-and-recovery).

## Public history and presentation events

| Type | Body |
| --- | --- |
| HistoryItem | sequence/truncated plus exactly one message/event/completion |
| message | User/agent text and image metadata |
| completion | COMPLETED, FAILED, INTERRUPTED, DENIED or EXHAUSTED plus statistics |
| Public Event | Exactly one message/work/notice/tool/completion |
| Team speech/contribution | message or work.summary/details |
| notice | RETRYING, COMPACTION_STARTED, COMPACTION_FINISHED, SKILL_READ and skill metadata |

- Membership, task, usage and approval transitions are controls without display prose. Notices/completion never carry arbitrary answers; termination detail uses history sequence.
- request_finished.historyThrough/Task.historyThrough confirms display history; HistoryPage.through reaching it permits retiring live completion.
- historySequence is public storage position, originalReference identifies source session/order, and network cursor is separate.
- request_finished.outcome/HistoryItem.completion is execution outcome. Admission answered means terminal persistence; omit outcome when unconfirmed.
