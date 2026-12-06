# Events and operational logs

- Events represent execution history; operational logs diagnose failures. Correlate them by task identity without copying conversation/tool bodies into logs.

- [CLI](cli.md) · [Server API](server.md) · [Runtime](runtime.md).

## Events

- Cursors define order. `occurredAt` is presentation time; missing time stays unknown.
- Scope uses `sessionId`, `taskId`, `agent`, `runId`, `generation` and `callId` as appropriate; errors include `errorCode` when available.
- Durable events publish after commit; token deltas and heartbeat belong to connection lifetime.
- Explicit skills use `notice.code=SKILL_READ` and `notice.skill`; successful `load_skill` carries `tool.skill` and a tool reference.
- Team speech/contributions contain authored text. Retries, summaries and skill reads use fixed notices; control and completion statistics have separate formats.
- `tool.parentExecutionId` links host calls to their Code Mode parent. Count code and host executions separately.
- `return_status:undefined` means no explicit return; inspect bounded `fallback.outputs` and truncation markers after normal completion. Failure uses `status:error`.
- [Cursors](server.md#events-reconnection-and-lifetimes) · [WebUI observer](webui-api.md#embedded-observer-and-recovery) · [Public history](server.md#public-history-and-presentation-events) · [Code Mode results](codemode.md#returns-and-execution-records).

## Operational logs

| Item | Contract |
| --- | --- |
| Server/CLI output | stderr JSONL |
| TUI output | `~/.meca/logs/run-<id>/current.jsonl` |
| Level | `MECA_LOG_LEVEL=debug\|info\|warn\|error`; default info |
| Common fields | `time`, `level`, `msg`, `component`, `operation` |
| Correlation | `request_id`, `session_id`, `task_id`, `run_id`, `agent`, `call_id` |
| Model/error fields | `generation`, `attempt`, `duration_ms`, `error_code` |

- Non-interactive `tui`/`full` reserves stdout for final answers, events or exports. Server startup prints the token once after readiness; task results use API connections.
- `server_listening` records listen/protocol; it never logs the token.
- Debug covers tool, persistence, control, stream completion, tasks, skills, approvals, slow calls, failures and retries.
- Exclude auth headers, keys, request/response bodies, Thinking, shell output and skill bodies. Allowlist/redact/bound metadata; retain bodies in session storage.
- `error_code` is classification, not raw provider/OS/SQL errors, HTTP TLS text or panic values.

| Event | Meaning |
| --- | --- |
| `team_invitation_phase` | Invitation `operation`/`duration_ms`, correlated by run/invitation ID |
| `invite_reserve` / `invite_prepare` / `invite_activate` | Reservation, private-session preparation and final activation |
| `invite_first_model` | Invitation start to first model call |
| `browser_launch_failed` | Full UI auto-open failed; server remains accessible |
| `access_rejected` | Protected API authentication/Host/Origin rejection; excludes public status |
| `browser_runtime_cleanup_failed` | Managed Chrome cleanup failure; chosen version remains usable |
| `storage_capacity_low` | At least 90% of storage allocation; count/limit and near-limit/full state; no automatic source/backup deletion |
| `context_represented` | Debug comparison result, adopted/original status and preparation time; no original body |

- For adopted `context_represented`, `input_tokens` is candidate body tokens, `input_source` is `tokenizer`, `count` is saved body tokens and `bytes` is candidate size. These are separate from request usage/cost and never added to UI totals.
- Skipped transformations/measurements emit no comparison event. [Conditions](model-connections.md#lossless-model-representation).

| `usage` / `generation_finished` field | Meaning |
| --- | --- |
| `duration_ms` / `first_output_ms` | Attempt duration / time to first output |
| `input_tokens`, `input_source` | Input count and provenance |
| `context_window`, `output_budget` | Applied token budgets |
| `before_compact_tokens`, `before_compact_source` | Pre-compaction input and provenance |
| `rate_source`, `timed_tokens`, `timed_ns` | TPS source, tokens and time |

- `input_source`: `usage` (provider), `tokenizer` (preflight), `estimate` (bytes), `provider` (capacity rejection), `watermark` (stored occupancy), `watermark_estimate` (occupancy with estimates).
- `rate_source`: `provider` (server generation time), `received` (token growth and receive interval after first output).
- Per-call values also appear in exported `generation`. [UI aggregation](usage.md#presentation-and-usage).

## Central ownership and errors

| Owner | Responsibility |
| --- | --- |
| `internal/diagnostics/catalog` | Codes, messages, recovery guidance, events, levels and external status mapping |
| `diagnostics/fault` | Cause chains and classification |
| `diagnostics.Log` | Product events; private slog implementation |
| `diagnostics/logfile` | Private files, rotation and retention |
| `cmd/meca` | Distribution validation and output setup before bootstrap/maintenance |

- Integrity, final persistence, capacity and permission errors take precedence over cancellation in joined errors.
- Classify SQLite busy/read-only/full/corrupt/I/O consistently across HTTP, WebSocket, RPC and logs.
- Unregistered failures use fixed public messages. Distinguish transport failures and cancellation before admission/during execution.
- Owning boundaries convert panics into internal errors without exposing values.
- Untrustworthy execution state blocks new server admissions; uncertain effects are never replayed automatically.
- Development checks reject bypasses of central errors/loggers and arbitrary fields.

## Lifetime and retention

| Resource | Limit/behavior |
| --- | --- |
| Writer | One per process |
| Queue | 256 entries, 4KiB each; separate WARN/ERROR slots |
| Repeated warnings | 64 keys, one-second window; aggregate before encoding |
| Fairness | Serve waiting lower-level work after eight high-level entries |
| Summary | `diagnostics_summary` each minute/at shutdown when entries were dropped/aggregated |
| TUI rotation | Private per-process directory; three 4MiB files |
| Historical retention | Eight completed run directories at startup |

- Slow logging does not block execution; saturation increments dropped counts.
- Output failure reaches health state. File failure/missing reporter attempts one fixed event on prepared stderr; failed stderr is not retried.
- Shutdown drains and joins the writer. After two seconds, interrupt the owned sink and join; propagate failure to termination.
- Preserve inherited stderr file properties through a MECA-owned nonblocking pipe.
- Start a dedicated relay on the first write; TUI file logs and silent runs do not start it. Pass only the stream and parent ID; drain up to two seconds, then terminate/join if required. Detect parent death.
- Custom writers must unblock via their own shutdown or `Interrupt`. Never replay uncertain partial writes.
- Priority draining may reorder logs; correlate by time/task ID. Execution-event order remains intact.
- Retention removes only completed MECA-only directories. Preserve active/unknown files and check available space.
- Logs are separate from durable execution/admission records; logging failure never reruns tasks.
- [Queue/writer ownership](optimization-strategies.md#operational-logs).
