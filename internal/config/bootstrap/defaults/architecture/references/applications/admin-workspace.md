# Administrative and multi-tenant workspaces
<!-- uses: administration enterprise permissions workflow -->

- Use this when operators manage records, members, roles or approvals within a workspace or organization. Make the actor, target and authority obvious at each consequential operation.

## Main flow

1. Open the intended workspace and a scoped list or detail. Show applied filters, the target and the actions the person can currently use.
2. Edit a record, send an invitation or propose an approval. Preserve the draft and the exact target. Explain what will change and who can complete it.
3. Execute the requested change under current workspace and record authority. Show accepted, denied, conflicted or partially applied outcomes.
4. Review the current result and, where applicable, its authorized history. For bulk work or exports, show the scope and recovery at the same boundary.

## Implementation boundaries

- Enforce workspace and object scope on reads, writes, subscriptions, files and exports. The account's session alone does not establish access to every record.
- Bind invitations to their intended organization, permitted role, valid recipient policy and lifetime. Recheck eligibility on redemption and handle repeat or revoked invitations.
- Specify important authority invariants, such as retaining an eligible owner when a workspace depends on one. Bind an approval to the revision and scope the reviewer saw.
- Freeze or define bulk selection semantics at execution. Record attribution and outcome when the workflow needs a durable administrative record.
- Identify whether a row action applies to the invoked record or an explicit selection. Use its original workspace and record identities for actions opened by right click, keyboard or buttons. Verify current authority at execution.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Workspace selection | Carry the workspace and authorized record identity across lists, routes, commands and background work. | Apply a stale result after the operator switched workspace. |
| Permission | Check current actor, role and object scope at the actual boundary. | Rely on hidden actions or a tenant name shown in the interface as the check. |
| Invitation | Bind scope, role, intended recipient policy and expiry to the invitation. | Treat possession of an expired or revoked reference as valid membership. |
| Approval | Preserve the exact version, target and authority reviewed. | Apply an old approval after its material inputs changed. |
| Bulk action | Show scope and return identifiable results for accepted, rejected or unresolved records. | Infer that all selected items succeeded from one successful request. |
| History | Record the actor, target and material outcome where history is required. | Expose secrets or full private payloads merely to populate audit entries. |

## Tradeoffs

### What happens when an operator changes workspaces during a request?

- Bind the proposal and fetch to their original workspace and target. Apply a result only to the matching view or show that earlier operation's result in scoped history. Never direct an earlier approval or bulk action at the newly opened workspace.

### How should invitations behave after permissions change?

- Check current invitation state, expiration, recipient eligibility and allowed role at redemption. If the inviter's current authority is part of the product rule, verify it then too. Accept the same intended membership once and route expired or revoked offers to the approved recovery path.

### Which records belong to a bulk operation?

- Define visible IDs, an explicit selection or all matches as a user-facing choice when those actions exist. Bind the accepted scope and independently check each record at execution. A partial outcome includes the items that can be checked or retried safely.

### What does approving an edit authorize?

- Approve a specific proposed revision and actor or method when relevant. Changes to material data or target cause re-review according to the workflow. Name what the accepted approval can trigger and keep a durable link from approval to outcome.

## Related workflows

- Use [Forms](forms.md) for editable details, [Project work](project-management.md) for review stages and [Reporting](reporting.md) for scoped preview and export.

- GitHub Docs “Roles in an organization” describes organization and repository access roles.

## Acceptance cases

- A user changes workspace or loses a role after opening an editor. The next read, save and export apply current authorization.
- Redeem a canceled or already accepted invitation. It never creates a new or broader membership.
- Bulk approval targets a mixed set after a scope change. Each record and outcome remains identifiable.
