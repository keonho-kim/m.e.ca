# Agent runtime

TUI, CLI, server and WebUI share model, tool, approval and persistence contracts across all distributions.

- [Product](../SYSTEM.md) · [Tools](tools.md) · [Execution boundaries](execution-boundary.md) · [Startup commands](cli.md#supported-commands).

## Execution flow

1. Prepare the request, project, instructions, skills and saved conversation.
2. Stream answers and Thinking; collect native `codemode` calls.
3. Execute JS/TS with per-host-call argument, policy and approval checks.
4. Persist results/state and supply returns and required observations to the model.
5. Join remaining execution and report the final answer, usage and termination reason.

- Scripts have no separate approval. [Code Mode](codemode.md).

## Model request preparation

- Use the selected provider/model and current conversation.
- Preserve instruction scope, skill provenance and private team contexts.
- Generate available `tools.*` descriptions and object arguments in the `codemode` schema.
- Adapters convert requests for each provider; configuration/context changes invalidate reuse.
- Supported models can receive lossless JSON normalization after values, types, order, number notation and reduced body tokens are confirmed.
- [Connections](model-connections.md) · [Representation](model-connections.md#lossless-model-representation) · [Registration](tools.md#core-registration-and-execution) · [Reuse](optimization-strategies.md#model-context-and-providers).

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
- [Limits](configuration.md#body-limits) · [Budgets](configuration.md#automatic-approval-and-execution-budgets) · [Termination](../internal/provider/protocol/chunk.go) · [Retry](../internal/provider/transport/retry.go) · [Drafts](../internal/agent/run/reply_draft.go) · [Responses](../internal/provider/protocol/responses/complete.go) · [Correction](../internal/agent/run/tool_reply.go) · [Continuation](../internal/agent/run/text_continuation.go).

## Execution, approval and observation

- Independent work may run in parallel; shared targets/resources are coordinated at execution.
- Recheck approval candidates immediately before effects.
- Apply new instructions at safe boundaries and reconsider unexecuted proposals.
- Collect already-started effects before the next decision. Do not claim complete inference of shell file effects.
- [Host execution and approval](execution-boundary.md).

## Output and persistence

- Persist answers, Thinking, tool results and usage.
- Commit related results and checkpoints together; uncertain storage is not success.
- Explicit returns use `result`; successful calls without a return use bounded `fallback.outputs`.
- Required instruction/image `needs_model` and error feedback remain separate.
- Project history, original-body reads and model context are distinct projections.
- Model-only JSON normalization leaves stored originals, calculations and approvals intact.
- Completion statistics use validated numbers and states.
- [Fallback output](codemode.md#automatic-output-without-a-return) · [Usage](usage.md#presentation-and-usage) · [Events](diagnostics.md) · [SQLite](optimization-strategies.md#conversation-storage-and-sqlite).

## Context, compaction and resumption

- Compaction summarizes history while preserving the source DB, current request, actual results and call/result relationships.
- [Memory tools](memory.md) retrieve saved evidence, report separate resource observations and release eligible results after durable success. Resumption restores release records before hydrating excluded bodies; index and source failures do not publish provisional results.
- Unread observations and continuation cursors survive compaction.
- Resume restores project, model and records; it does not reconnect old processes or replay uncertain effects.
- Follow-ups are separate, view-owned requests; stopping or failure restores drafts.
- [Memory sequence and ownership](memory.md#request-sequence) · [Compaction](configuration.md#prompts-and-compaction) · [Observation lifetime](tools.md#observations-and-continuation) · [Follow-ups](usage.md#stopping-and-follow-ups).

## Non-interactive execution

- `tui`/`full`: `--print` emits the final answer, `--mode json` ordered events and `--export` stored originals.
- Interactive approval requirements block under the saved policy.
- `server` exposes equivalent work through the API. [CLI](cli.md#non-interactive-execution).

## Server execution

- `--external-host` adds a private app channel for model generation and selected tools. The engine retains preparation budgets, approvals, compaction, committed results and task lifetimes. [External execution](host.md).
- Admission keys, task IDs and durable state prevent duplicate execution.
- Observer disconnection does not cancel tasks; reconnecting never resubmits them. [Server API](server.md).
