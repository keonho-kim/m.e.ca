# Project work, Kanban and task tracking
<!-- uses: planning boards tasks workflow -->

- Use this when a team creates work, assigns responsibility, changes stage and checks what remains. Trace one record from intake through delivery or reopening.

## Main flow

1. Open a board or list in the correct project and view. Expose actual filters, active stage and the work item's status.
2. Create or edit a task with stable identity, meaningful owner and applicable due date or dependency.
3. Reorder within a list or request a stage change when moving between lists. Save the stage and intended ordering together when the board contract requires both. Drag, the context menu and the visible Move action send the same request for equivalent moves.
4. On refresh or conflict, reconcile the confirmed stage and sort position. Preserve unsaved fields and show who can reopen or finish the work.

## Implementation boundaries

- Define which status transitions, assignments and cross-project moves the user may perform. Verify source and destination access and what moves with the record.
- Keep stage, completion, priority and display rank distinct. Only include dependency or approval rules that affect a real workflow.
- Store move intent with a task ID and the intended destination or neighbors. Resolve concurrent moves from current board state instead of relying on displayed array indexes.
- Keep a drag preview separate from a saved stage. Recheck the actual destination's eligibility when the request arrives. On rejection, reconcile the confirmed column and order and explain why the move failed.
- Keep completion evidence and history scoped. A linked discussion or attachment can have its own access rules and lifecycle.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Transition | Define allowed source and target states and who can change them. | Let an arbitrary status string bypass an approval or completion rule. |
| Reorder | Persist the meaningful position and expose an equivalent non-drag action. | Make visual coordinates or a draggable index the durable order. |
| Concurrent edits | Check the current revision or apply a domain-specific merge. Keep the losing draft recoverable. | Overwrite newer titles, assignees or stages on every save. |
| Assignment | Resolve eligible assignees in the project and handle removed membership. | Assume displayed names are unique or always assignable. |
| Tracking | Give a discussion, task, checklist item and completion evidence their own agreed roles. | Mark a card done because someone visited or answered its discussion. |
| Filters and bulk actions | Make the actual selection scope clear and report per-item outcomes where needed. | Apply changes beyond the visible or explicitly selected scope. |

## Tradeoffs

### What is the right way to store list order?

- Use the project's existing position model when it satisfies sorting and concurrency. Small lists can save a scoped reorder transaction. Larger boards may benefit from stable rank keys and occasional rebalancing if workload warrants it. In both cases, define how the server places an item when a neighboring item just moved.

### How do optimistic moves handle failure?

- Keep the pending target and last confirmed revision. On rejection, reconcile with the current record and related list positions. Restore focus and any unrelated edits. An older failed operation can only affect the proposal that originated it.

### Should an update from a thread change the task stage?

- Link the discussion to the item and keep access scoped. Apply a stage transition only through an authorized action or a specified workflow rule. A reply can provide evidence without becoming the owner of task completion.

### How should filters interact with bulk moves?

- Describe whether selection means visible IDs, the current page or all matching records. Freeze or version the intended scope at execution and recheck each eligible item. Report what moved and what failed when permission or stage changes during the operation.

## Related workflows

- Use [Messenger](messenger.md) for threaded discussion and [Forum](forum.md) for community suggestions converted into tasks. Use [Administrative workspace](admin-workspace.md) for scoped bulk actions and permissions.

- Atlassian Support “Move cards or lists” describes moving Trello cards within and between lists.

## Acceptance cases

- Two people move the same card. The board converges to a valid stage and ordering and surfaces any conflicts the person can resolve.
- Move a card through drag and through the visible Move action. Both follow the same transition and permissions. A forbidden move leaves the task in its confirmed stage.
- A moved item disappears under the current filter. Preserve the operation result and move focus to a useful remaining control.
- A user tries to assign or move work into a project they cannot edit. The current state remains intact.
