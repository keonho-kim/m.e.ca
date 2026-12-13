# Collaborative documents and wikis
<!-- uses: editing synchronization collaboration workflow -->

- Use this when people edit a shared document, discuss changes and recover prior content. Choose the ownership and revision model before adding autosave or simultaneous editing.

## Main flow

1. Open a document under the current view or edit permission. Identify the revision and any local draft. Give the document a stable route.
2. Apply edits using the expected editor model. Show unsaved, saving, saved and conflict states as applicable. Retain recoverable work if the write fails.
3. Add comments or suggestions where required. Bind them to the document and an applicable position or revision. Explain when changed content makes an anchor obsolete.
4. Open authorized history and compare or restore a revision. Record a new current revision when the product preserves history.

## Implementation boundaries

- Select whole-document writes with a base revision, structured patches or a concurrent editing model from the actual collaboration requirement.
- Treat document revisions as authoritative. Keep presence, selection indicators and draft previews ephemeral or scoped as appropriate.
- Verify current permissions for editing, history, comments, preview and export. Decide how a disconnected editor handles local drafts after access is revoked.
- Keep revision and comment lifetimes explicit. Preserve recoverability while honoring the product's deletion and visibility policy.
- In a canvas-style editor, store shared object size and position in document coordinates and bind edits to the relevant revision. Apply the same edit contract to drag, placement controls and precise position fields.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Save | Carry a base revision or equivalent edit identity and track acknowledgements. | Claim saved because a local buffer or autosave timer updated. |
| Conflicts | Preserve the person's unsaved edits and give a useful comparison or retry. | Resolve conflict by silently overwriting the other revision. |
| Restore | Specify what restoring changes, including comments and published or shared output if present. | Apply a historical draft to every destination by default. |
| Comment anchors | Keep enough revision or content context to resolve and reattach a comment. | Attach feedback to an unrelated paragraph after an edit changes positions. |
| Permissions | Recheck at the write, history and export boundaries. | Assume a viewer's initially loaded permissions are still valid. |
| Offline state | Keep a scoped recoverable draft where the product supports local storage. | Present a local draft as the latest shared version. |

## Tradeoffs

### Does autosave require a collaboration engine?

- A queued save against a base revision can serve independent editors when a detectable conflict is acceptable. Choose merging or concurrent operations when the task needs multiple active editors to preserve compatible changes. State how the product handles an unmergeable edit and verify simultaneous saves.

### What should restore do to history?

- If history is a product feature, restore content as a new current revision and record which source revision it came from. Decide separately how comment anchors, permissions and any published selection are affected. Show the outcome after the actual write is accepted.

### How should an editor handle a removed comment anchor?

- Keep the comment linked to its document and available to the permitted audience. If the product supports anchored history, show its original context or mark it as detached and let an editor reattach it. Avoid retargeting by positional coincidence.

### What does saved mean with concurrent edits?

- It means the relevant edit was durably accepted under the editing contract. Display the accepted revision or equivalent acknowledgement. A transport reconnect can fetch the current state and reconcile local pending edits without turning another user's successful save into an acknowledgement of this one.

## Related workflows

- Use [Content publishing](content-publishing.md) for public release and draft preview. Use [File sharing](file-sharing.md) for linked files and capability expiry. Use [Offline fieldwork](offline-fieldwork.md) if disconnection must preserve editable work.

- Google Docs Editors Help “Find out what’s changed in a file” describes version history and restoration.

## Acceptance cases

- Two editors save from the same base. The product merges, accepts or flags the conflict according to the chosen contract without silently losing either person's recoverable work.
- Restore an older revision and verify history and comments according to the restore policy.
- A user's access is removed while their editor is open. A later save and export follow current permissions.
