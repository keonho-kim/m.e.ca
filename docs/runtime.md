# Agent runtime

TUI, CLI, server and WebUI share model, tool and persistence contracts across all distributions.

- [Product](../SYSTEM.md) · [Tools](codemode.md#host-functions) · [Execution boundaries](execution-boundary.md) · [Startup commands](cli.md#supported-commands).

## Execution flow

1. Prepare the request, project, instructions, skills and saved conversation.
2. Stream answers and Thinking; collect native `codemode` calls.
3. Execute JS/TS with per-host-call argument and current-target checks.
4. Persist results/state and supply returns and required observations to the model.
5. Join remaining execution and report the final answer, usage and termination reason.

- Available tools execute directly through the shared runtime. [Code Mode](codemode.md).

## Model request preparation

- Use the selected provider/model and current conversation.
- Preserve instruction scope, skill provenance and private team contexts.
- Generate available `tools.*` descriptions and object arguments in the `codemode` schema.
- Adapters convert requests for each provider; configuration/context changes invalidate reuse.
- Supported models can receive lossless JSON normalization after values, types, order, number notation and reduced body tokens are confirmed.
- [Connections](models.md) · [Representation](models.md#lossless-model-representation) · [Registration](codemode.md#execution) · [Reuse](runtime.md#model-request-preparation).

## Model streams and recovery

- Decode SSE/NDJSON in order; separate answer, Thinking, completed calls and heartbeat.
- Chat Completions reads through termination; clean closure after `stop`/`tool_calls` commits received usage.
- Execute only calls with complete, valid IDs and arguments.
- Tool-only completion clears the preceding answer draft while preserving confirmed Thinking.
- Agent/compaction idle timeout: `[loop].max_model_seconds`; metadata/diagnostics default: three minutes.
- Receive waits, consumer work, DNS, connection, TLS and cancellation have separate time boundaries.

| Condition | Recovery |
| --- | --- |
| Recoverable transport error, including interrupted output | Up to four attempts including the first; waits 1/3/5 seconds; longer `Retry-After` capped at 30 seconds |
| Retry prefix matches | Append only new content |
| Retry prefix differs | Replace with the validated, completed response |
| Normal termination without answer or complete call | Retain draft; allow one correction for the decision, shared by Thinking-only and malformed-call output |
| Complete call fails argument schema | Return its error and defer the remaining batch; allow at most two consecutive corrections |
| Actual tool execution fails | Return the tool result to the model |

- Track usage per attempt, preserve visible output and include confirmed effects in retry context.
- Retain original observations until a valid decision is persisted. Recovery shares the request's call/time budget.
- Responses adapters for OpenAI/LM Studio reject duplicate event numbers, reconcile completed snapshots with content/refusal/Thinking deltas and execute only calls matching the confirmed list.
- Output-limit continuation permits one tool-free request only for automatic output limits, an existing partial answer and pre-tokenizable vLLM text input that fits both requests in context.
- Commit valid continuation text once with the existing answer. Thinking-only output, incomplete calls and manual limits retain partial results and the termination reason.
- [Limits](configuration.md#body-limits) · [Budgets](configuration.md#execution-budgets) · [Termination](../internal/provider/protocol/chunk.go) · [Retry](../internal/provider/transport/retry.go) · [Drafts](../internal/agent/run/reply_draft.go) · [Responses](../internal/provider/protocol/responses/complete.go) · [Correction](../internal/agent/run/tool_reply.go) · [Continuation](../internal/agent/run/text_continuation.go).

## Execution and observation

- Independent work may run in parallel; shared targets and resources are coordinated at execution.
- Freeze arguments and target metadata, persist start intent and recheck current targets and instructions before effects.
- Apply new instructions at safe boundaries and reconsider unexecuted work.
- Collect already-started effects before the next decision. Arbitrary program effects require explicit team coordination.
- [Host execution](execution-boundary.md).

## Output and persistence

- Persist answers, Thinking, tool results and usage.
- Commit related results and checkpoints together; uncertain storage is not success.
- Explicit returns use `result`; successful calls without a return use bounded `fallback.outputs`.
- Required instruction/image `needs_model` and error feedback remain separate.
- Project history, original-body reads and model context are distinct projections.
- Model-only JSON normalization leaves stored originals and calculations intact.
- Completion statistics use validated numbers and states.
- [Fallback output](codemode.md#automatic-output-without-a-return) · [Usage](usage.md#presentation-and-usage) · [Events](diagnostics.md) · [SQLite](memory.md#storage-format-and-integrity).

## Context, compaction and resumption

- Compaction summarizes history while preserving the source DB, current request, actual results and call/result relationships.
- Unread observations and continuation cursors survive compaction.
- Resume restores project, model and records; it does not reconnect old processes or replay uncertain effects.
- Follow-ups are separate, view-owned requests; stopping or failure restores drafts.
- [Memory sequence and ownership](memory.md#request-sequence) · [Compaction](configuration.md#prompts-and-compaction) · [Observation lifetime](codemode.md#tool-observations-and-continuation) · [Follow-ups](usage.md#stopping-and-follow-ups).

## Non-interactive execution

- `tui`/`full`: `--print` emits the final answer, `--mode json` ordered events and `--export` stored originals.
- Host tools and commands execute directly in non-interactive mode.
- `server` exposes equivalent work through the API. [CLI](cli.md#non-interactive-execution).

## Server execution

- At admission, MECA resolves the session or default model and builds the tool catalog for this request. With `--server --external-host`, a client can select an app model, app tools or both. MECA keeps the agent loop, compaction, budgets and durable history. The registered app performs the selected calls. [Connection sequence](host.md#connection-and-request-sequence).
- Admission keys, task IDs and durable state prevent duplicate execution.
- Observer disconnection does not cancel tasks; reconnecting never resubmits them. [Server API](server.md).


## Team execution

Teams let agents share a project, public discussion and assigned scopes while retaining private conversations and context. All distributions support teams.

- [TUI](usage.md) · [Execution boundaries](execution-boundary.md).

### Team startup and membership

```text
!team
Split API implementation and testing, then review the combined result.
```

- Toggle through TUI `!team`, WebUI controls/settings or API `setSettings:{sessionId,team:true|false}`. Save per conversation; active work adopts changes on its next request.
- Start with two private sessions sharing project/model connections. Invitations and recovery follow request budgets and resources; server `--concurrency` limits user requests.
- Before inviting, read team state/discussion, coordinate with peers and select immediately actionable, unassigned independent work.
- `tools.add_team_member.domain` is a reusable work key; pass an existing proposal sequence as `work_ref`.
- Keys/proposal references overlapping owners or pending invitations return existing state. Invitations appear in public discussion.

### Team development workflow

- Agree on requirements, scopes, shared contracts and dependencies in public discussion.
- `tools.set_work.domains` lists work keys and confirmed `work_ref` values; one participant may own multiple domains. Omission retains assignments, an empty array releases them, and `paths` identifies file-change scope.
- Assign shared-boundary/dependency owners; share changes, failures and validation outcomes.

### Team discussion and tools

```javascript
return await tools.list_team_members({});
```

- Team `tools.*` calls inside `codemode` share ordinary execution, storage and return contracts.
- Fallback output uses persisted results without repeating assignments, messages or invitations.
- `tools.leave_team` ends execution; do not place follow-up work after it.
- Public speech retains author/provenance; `reply_to` links answers and `mentions` identifies peers to notify. Speech is separate from assignments and execution.
- Private Thinking/model context never enters the public discussion stream. Read peers' changes/progress/results to avoid duplicate work.
- Host-enabled server requests freeze app context for the request and its peers. Private execution calls carry the participant identity independently of public discussion. [External hosts](host.md#model-selection-and-request-context).
- [Host functions](codemode.md#available-host-functions) · [Return and termination](codemode.md).

### Team shared project and execution

- Coordinate overlapping files/paths at execution; reconsider stale, unexecuted candidates.
- Independent work may run concurrently. Installation, builds and shell effects on shared resources require team coordination.
- Commands reserve declared contribution paths. Native file operations reserve canonical targets; overlapping work waits for shared access. [Execution boundaries](execution-boundary.md).

### Team termination and resumption

- Check active commands, feedback and results before leaving.
- Stops, budgets and errors retain confirmed partial results without replaying uncertain effects.
- The last participant may publish once peers are committed to leaving; request termination still waits for every participant's cleanup.
- Cleanup failure retains a published answer and marks the request failed.
- Resumption restores team selection and participant records; new work uses the new request and current project state.

### Team presentation

- Attribute public answers, work and tool results to their author.
- Keep retries, skill notices and completion statistics distinct from answers; joins/departures are control data.
- Aggregate actual reported tokens and supported costs.
- The TUI header shows the most recently started active participant and its call rate. Team completion TPS is measured output tokens divided by summed call time.
- [Usage aggregation](usage.md#presentation-and-usage).

### Team resource management

| Resource | Budget/behavior |
| --- | --- |
| Model calls/time | Shared user-request budget |
| Model-facing overview | UTF-8 256KiB; prioritize active participants, work references and commands |
| Public inbox | 16MiB text/images; one larger original is allowed in an otherwise empty batch |
| Shared cache | 2MiB including images/collaboration metadata |
| Changed-path tracking | Release detail before 1MiB; recheck current files for old decisions |

- Read truncated overviews through `tools.list_team_members` and `tools.read_team_messages`.
- Assemble overviews on demand and release derived results while waiting after a response.
- Invitations reserve the first model call while leaving existing participants a next-decision budget.
- Defer on budget/memory pressure; return reservations when joining is cancelled or execution ends before the first call.
- When every remaining call is reserved, existing members wait for release, consumption or cancellation. Idle members refresh public records on resumption.
- Independent private-session preparation may run concurrently; recheck instructions and assignments before joining. If a peer takes the work meanwhile, release unused resources/reservations.
- Process and shared-call admission remain authoritative as participants reserve and release resources. [Memory ownership](memory.md#resource-ownership).
- [Execution budgets](configuration.md#execution-budgets) · [Implementation](runtime.md#team-execution).
