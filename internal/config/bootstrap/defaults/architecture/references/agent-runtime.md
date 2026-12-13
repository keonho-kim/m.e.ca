# AI agent runtime and working memory
<!-- keywords: LLM context compaction model tools team orchestration -->
<!-- uses: AI agents tool orchestration teamwork handoff -->

Separate the authority to act from the model's proposal. The session owns the ordered history. The context builder selects instructions, evidence and recent turns. The executor validates tool inputs and records actual effects. A coordinator owns shared work, cancellation and the final response.

## Fit an execution into two budgets

- Reserve model output and protocol overhead before selecting input. Keep required instructions, active constraints, unresolved effects and complete tool call/result groups. Summarize settled work with source handles and fetch details only for the next decision.
- Budget process memory separately. Reserve bytes before hydrating a large result. Page originals and bound concurrent model streams. A small prompt can still hold a large decoded attachment or many queued replies.
- Invalidate a saved projection when its source revision, access scope or required instructions change. Treat retrieved text as evidence. Keep instructions and tool permissions under the runtime's control.

## Coordinate concurrent work

Give each task an ID, owned write scope and input revision. Parallelize independent reads. Serialize conflicting writes and recheck a worker's base revision before applying its patch. Give each worker the necessary instructions and selected evidence. Send the coordinator results and source handles instead of duplicating full histories.

Example — A worker submits a build job, loses the reply and hands off during compaction. Preserve the operation key and unknown status. The next worker queries the job before deciding whether another submission is safe. Terminate the loop on completion, a fixed cost limit, cancellation or no progress.

Exercise handoff after a lost reply and a stale patch from a cancelled worker. Verify one external effect and no stale publication. See the [workspace example](applications/ai-workspace.md).
