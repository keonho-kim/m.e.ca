# File upload, storage and sharing
<!-- uses: sharing uploads permissions workflow -->

- Use this when a file becomes a durable resource or an attachment that people can preview, download or share. Start from the parent record's audience and the actual conditions for an available file.

## Main flow

1. Choose or drop local files into the intended destination and display the limits relevant to that use. Use the same scoped upload attempt and per-file identity for either input.
2. Transfer and finalize it. Verify the completed resource, required checks and ownership. Show transfer, processing and ready states with their actual outcomes.
3. Associate the ready file with a parent record or collection. Generate previews where needed and use their own pending or failed states.
4. Access, share, replace or delete the file according to current permissions. Keep useful recovery and per-file results for partial failures.

## Implementation boundaries

- Keep file identity, version, storage location and audience explicit. Give an upload session and ready resource distinct lifetimes.
- Validate type, size, completeness and eligibility at the appropriate service boundaries. Clean incomplete objects and expired attempts according to a bounded policy.
- Decide access for previews, downloads, exports and any signed link. A link's lifetime and the revocation contract must agree.
- Preserve success when only part of a batch fails. Retry only the relevant attempt or processing phase, and keep it correlated to the original resource.
- For a file already stored, let a drop or Move to action request a folder change by ID. Verify access to both source and destination and apply the resulting audience policy to the file and its previews.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Transfer and readiness | Track the actual phase. Confirm any required processing before offering the ready resource. | Report a file available from transfer percentage alone. |
| Associations | Store the attachment's scoped owner and stable ID. Verify the parent and audience when reading it. | Put an unrestricted storage path into a private message or document. |
| Validation | Validate service-owned limits and file completeness before accepting it. | Depend solely on the browser's filename extension or input hints. |
| Batch retry | Show item-level results and continue with explicitly retryable items. | Restart successful transfers or reattach them blindly after a timeout. |
| Sharing | Define expiration, revocation and the usable authorization point for original and preview. | Promise instant revocation while an already issued link can keep serving bytes. |
| Cleanup | Expire abandoned attempts and release previews according to the actual ownership and retention rules. | Delete a shared file because it disappeared from one view without checking other references. |

## Tradeoffs

### When can an upload be attached to a record?

- Attach a verified finished resource when the feature requires a ready file. If early visible association is useful, attach the scoped pending identity and show its phase. Check that the upload belongs to the same actor and parent, and promote it only when the service acknowledges the required outcome.

### What can be retried after partial success?

- Keep each persisted successful file and the associated record. Retry the transfer or processing of the failed item with the original attempt identity where supported. An uncertain association is resolved before adding another one. Show which steps are still pending across refresh.

### How can a shared link be revoked?

- Choose between per-request authorization or a bounded capability lifetime according to the actual revocation guarantee. A directly usable capability may remain usable until expiration. If the product requires immediate removal, enforce current scope at a controlled delivery boundary and verify older links and previews.

### How are replacements and deletions managed?

- Decide whether replacement changes a version of the same resource or creates a new file identity. Preserve links to historical versions only for the eligible audience. Before deleting stored content, resolve references, retention and the requested removal scope, including derived previews.

## Related workflows

- Use [Media](media.md) when files need rendition or playback processing. Apply the parent audience from [Forum](forum.md), [Messenger](messenger.md) or [Customer support](customer-support.md).

- Google Drive Help “Learn more about access to Google files” describes Viewer, Commenter and Editor roles.

## Acceptance cases

- A transfer reaches its total and validation fails. The product shows the correct outcome and retains what the user can retry.
- An interrupted batch is submitted again. Existing successful files remain available and no duplicate attachment becomes visible.
- Move a stored file into a restricted folder through either input path. The accepted result retains file identity and applies the intended access and preview rules.
- Revoke access and check the original, preview and any previously issued download reference against the agreed expiry or revocation behavior.
