# AI conversation and task workspace
<!-- uses: AI agents chat workflow -->

- Use this when a person exchanges messages with an assistant, follows streamed output or starts work that may use tools or run in the background. Identify the durable outcomes the user needs to inspect or recover.

## Main flow

1. Open a conversation and choose the relevant context, files and allowed actions. Give each person and workspace access to the intended records.
2. Accept the request once and start an identifiable run. Show available partial text or progress and distinguish proposed, approved and completed actions when those states exist.
3. Persist and deliver the accepted result, including available references and tool outcomes. Keep partial work inspectable according to the product's recovery policy.
4. On reconnect, cancel or retry, reconcile the durable run and actual side effects before starting another mutation.

## Implementation boundaries

- Separate conversation, request, run, generated answer and side-effect identities. A restarted presentation stream can recover the same run.
- Keep tool execution bound to current user authority and the approved target when approval is required. Treat retrieved documents and model output as input to validate at the actual execution boundary.
- Derive progress and cancellation from owned work. Distinguish a request to stop, its acknowledgement and already completed actions.
- Scope context, files, logs and result retrieval to the current requester. Give retained partial results and background work a defined lifetime.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Run identity | Give chat history, run state and tool results stable identities. Reconcile reconnects against confirmed history. | Create a new run just to recover a dropped display stream. |
| Tool authority | Verify the actor, target and permission before executing a consequential operation. | Let retrieved content, a generated message or a stale proposal grant access. |
| Streaming | Render partial output with its actual run scope and preserve useful progress. | Declare completion when a token, heartbeat or connection ends. |
| Cancel | Track the stop request and the outcome of owned work. Show already completed effects. | Promise rollback from dismissing a loading view. |
| Retry | Decide whether the user wants another answer or eligible recovery of an operation. | Replay uncertain tool effects when retrying generation. |
| History | Retain authorized sources and the minimum material needed for recovery. | Expose hidden credentials or another workspace's artifacts in logs or references. |

## Tradeoffs

### How does a disconnected viewer recover a running task?

- Read the run by stable identity and recover persisted history or a snapshot, then resume from the accepted sequence where supported. Deduplicate overlapping chunks and reject late updates from other runs. Show connection loss separately from the task's actual outcome.

### Does Stop mean the work ended?

- Record the request to stop and attempt cancellation at each owned boundary that supports it. Report which work acknowledged cancellation, what already completed and which effects remain uncertain. Keep the partial answer and eligible results associated with that run.

### What should Retry do after a tool may have acted?

- Inspect the original outcome and operation identity. Reconcile uncertain side effects before offering recovery. Starting another answer can use the existing result as context while a new external action receives the applicable scope and authorization.

### When should an AI result become an ordinary record?

- Define the point where the user or automation accepts it. Attach provenance and the chosen revision, and let the domain's existing validation and permissions decide whether it can become a task, published document or other durable result.

## Related workflows

- Use [Messenger](messenger.md) for history replay and deduplication, [File sharing](file-sharing.md) for protected artifacts, and [Project work](project-management.md) where an accepted result becomes a separately owned task.

- MECA's usage guide describes streamed responses, tool progress and cancellation of work owned by a request.

## Acceptance cases

- Lose the stream after an action commits. Reconnect shows the durable result and avoids replaying its side effect.
- Cancel while text and a background action are active. Report the actual terminal and partial outcomes.
- Reopen an earlier conversation when a referenced file's access changed. Result and attachment retrieval enforce their current scope.
