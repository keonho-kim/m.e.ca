# WebUI integration

The embedded WebUI uses same-origin HTTP JSON and cookie-authenticated WebSocket in `full --server --ui`. The server owns accepted work; the browser owns unsent drafts, queues, selection and presentation.

- API-only `server` omits assets, cookie authentication and `/v1/ui/*`. Shared transports follow the [server API](server.md).
- [WebUI usage](webui-design.md).

## UI and API mapping

| Feature | Contract |
| --- | --- |
| Workspaces/folders | listWorkspaces, browseFolders, createFolder, addWorkspace |
| Commands | commandCatalog exposes fixed names and English description defaults; clients localize descriptions. parseInput rejects !new/!quit in the browser. |
| Startup/limits | capabilities |
| Global model | state/defaultModel, providers, discoverModels, diagnoseModel, setModel/defaultModel; external selections use external:{app,ref,version} |
| Conversations | listSessions, selectSession/create |
| Saved search | searchHistory: sessionId/query/cursor; message/Thinking positions |
| Reading | state, history, detail with sessionId |
| Deletion | deleteSession; reject active work, delete only conversation DB/owned team data |
| Resource close | closeSession; does not delete history |
| Approval/team/language | setSettings, one field per call |
| Files/watch | directory, previewFile, file-events observer subscription |
| Mutations/receipts | mutateFile, lookupMutation |
| Editing | editorRead, editorSave; complete UTF-8 and revision-bound atomic replacement |
| References | fileSelections, selectFile, start.paths, steer.paths |
| Attachments | /v1/attachments, start.attachmentIds |
| Stored images | history message images, historyImage, authenticated GET |
| Execution | start, steer, cancel |
| Approval | snapshot/event approval, detail/approvalId, approve |
| Streaming | Task subscription on /v1/ui/events |
| Composer metrics | resources RSS, sessionUsage and execution state |
| Completion | taskStatus |
| Reconnection/body | snapshot/state pages, draft |
| Metrics | execution.startedAt/statistics, usage, completion.statistics |
| Skills | listSkills (32 max), suggestSkills, getSkill, readSkillFile |

- Tabs, selection, folding, scroll, clipboard and queue editing are client state. Admit work with start if it must outlive the page; observer disconnect is not cancellation.
- Stream public team replies/tools/approvals; private Thinking stays in private history. Explicit skills use #skill-name in start.text.
- Read editable files once through editorRead; previewFile pages are for non-editable files. Preview/Raw selects draft presentation; save checks revision.
- mutateFile uses a unique 8–128-byte key, parent directory revision and current sessionId; persist admission before effects.
- Equal key/intent reuses results; different intent conflicts. Recover lost responses with lookupMutation, never blind replay.
- States: pending, applied, rejected, partial, uncertain. Inspect filesystem state for unknown completion.
- Update affected references in each DB transaction; file_references_changed.mutationKey triggers draft-reference rereads.
- Response path is the move result; paths are confirmed references for the current conversation. Use them only when referencesReady, and inspect errorCode/errorMessage even on partial completion.
- Filesystem/multiple DBs are not one transaction; unresolved references block send. Never overwrite another same-named target; cancelled folder deletion may be partial.
- sessionUsage totals persisted provider usage, excluding body-token comparisons. Refresh on usage/completion/snapshot and remove on deletion. Global model forms read only defaults and save changed values.

## Targets and concurrency

- Workspace: listWorkspaces.id / top-level workspaceId; omission selects the startup project, invalid IDs fail.
- Conversation: creation response session.id; specify sessionId for reads, models, teams, closing and execution. state taskId/sessionId must agree.
- defaultModel:true targets global model; approval/language are global.
- `capabilities.host` identifies enabled app execution and its limits. External model settings reuse model commands; registering or responding to execution hosts requires Bearer authentication on the [private host channel](host.md#ownership-and-authentication).
- Reopening or deleting a retiring conversation waits for writer cleanup and honors request cancellation. Deletion rejects active work and foreign ownership.
- Tab switching needs no global selectSession; unselected conversations remain addressable by ID.
- --concurrency is a process-wide cap across workspaces.

```json
{"id":"models","discoverModels":{"provider":"ollama"}}
```

```json
{"id":"model-save","setModel":{"defaultModel":true,"provider":"ollama","model":"model-id"}}
```

```json
{"id":"start","start":{"sessionId":"session_XXXXXXXXXXXXXXXXXXXXXXXXXX","key":"client-generated-stable-key","text":"Review the selected file","paths":["src/main.go"]}}
```

- Lost responses use lookupRequest/sessionId/key. Retries retain key/input; new uploaded IDs change input and require a new key.
- Expired/released attachments still identify an already admitted duplicate. Never repeat model/file effects unconditionally with new keys.

## Embedded browser authentication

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

## Embedded observer and recovery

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

## State and stream restoration

- Validate body types, statistics and identities before applying HTTP, stream or snapshot data.

1. Read the first snapshot cursor; page nextTask through state.afterTask and merge intervening events by task ID.
2. Scope task views with state.taskId/subscription taskId; exclude other tasks' drafts, approvals and models.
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
- SSE body scope uses workspace_id/session_id; empty session means no body subscription. Control, approval, usage, settings, deletion, generation and reference transitions remain global. event:cursor advances only replay position for omitted bodies. UI reconnect always reads a fresh snapshot.
- [History](server.md#public-history-and-presentation-events) · [State](server.md#request-state-and-restoration).

## File and image pages

- Directories continue nextOffset/more under the first revision. Changed lists conflict/restart; cache hits still recheck policy/path/entries.
- Start listing after the watch's initial refresh to avoid duplicate reads.
- File previews reuse the offset-zero revision for the same path; immutable caches may retain originals. Missing cache, changed source or redaction conflicts; access policy always rechecks.
- Release references with stored fileSelections paths and selected:false, even after file deletion.
- Queues keep original File/Blob and upload just before submission. Temporary expires_at/lifetime_seconds differs from execution borrowing/durable image lifetime.
- GET /v1/attachments/{id} returns metadata only.
- Stored originals use authenticated /v1/workspaces/{workspaceId}/sessions/{sessionId}/images/{sequence}/{index} with actual MIME bytes.
- ?thumbnail=1 returns a no-store PNG capped at 256px under the same policy; omission returns originals.
- Metadata excludes pixels; unknown bytes is zero. promptBytes/commandBytes are body/wire limits, separate from total draft retention.

## Original-body pages and history search

- Detail uses UTF-8 byte pages. Carry the offset-zero revision forward and discard prior pages on server/source/redaction changes.

| View | Requirement/result |
| --- | --- |
| DOCUMENT or omitted | Structured JSON; the only approval view |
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
- Agent [saved-memory tools](memory.md) execute inside Code Mode with a separate index and scope. `searchHistory` is the UI/API message-and-Thinking projection; it does not expose the agent's tool-result search index.

## Approval and operational state

- Default approval shows operation, target and reasons, at most 16/512 bytes each. detail.approvalId provides command/diff; expiresAt identifies expiry.
- approve binds task/approval IDs; decided/expired requests conflict. approval_closed statuses: approved, denied, expired, canceled, failed. Approval is separate from effect completion.
- Original-resource shortage returns resource_exhausted immediately. Prioritize current reads and cancel obsolete view requests.
- Controls have separate admission through namespaced task cancel/approval routes.
- requestRecords/requestCapacity are conservative allocations. Log from 90%; at capacity reject only new allocations, preserving reads, deduplication and completion.
- Backups include sessions, admission DBs and recovery resources. Do not arbitrarily delete counters/deduplication records.

## Completion, queues and editing

- Render completion state/statistics from HistoryItem.completion; termination details use that sequence's detail.
- Submit queued work only after successful request_finished/restored outcome. Unknown outcomes stop the queue.
- Group Code Mode by run/agent/parent execution; update each child by its executionId. Provider issues parent call IDs, executor issues inner IDs; started/completed/background updates retain execution identity.
- Parent fallback.outputs and original child results are separate. Validate single result/request/workspace identity before applying HTTP replies.
- editorRead returns full text/revision/editable/reason. editorSave rechecks actual source and atomically replaces complete text; identical text skips writing and replies with revision only.
- Accept regular UTF-8 files up to 2MiB; reject redacted, binary or invalid UTF-8 saves. Browser checks capabilities.editorBytes before input/paste. Never save preview pages as originals.
- FileChange.changedNames/rescan are hints; editorProbe confirms path/watchRevision. Equal watch revisions avoid body reads; changed revisions compare content; save finally checks actual bytes.
- [Completion](server.md#public-history-and-presentation-events) · [Execution IDs](server.md#request-state-and-restoration).

## Attachment previews and static assets

- Capabilities: imageTypes, imagePixels (64Mi pixels), previewDecodePixels (8Mi pixels), thumbnailEdge (256px).
- Inspect headers first; decode/resize small images serially. Large/unsupported inputs use authenticated POST /v1/ui/thumbnail, receive at most 256px PNG and never enter the attachment DB.
- Apply server pixel/memory admission. Animation previews use representative frames; retain original Files for model input and revoke display URLs on card removal.
- Only hashed /ui/assets/ files are immutable. Revalidate index, favicon and build metadata.
- Security headers block object-src, set same-origin CORP and feature-specific Permissions-Policy; Trusted Types is report-only.
- No external report endpoints or prompt/key/file forwarding. Cookie/Origin/CSP and external bearer contracts remain independent.
