# Content editing, review and publishing
<!-- uses: editorial publishing revisions workflow -->

- Use this when authors prepare content and a public or shared audience sees a selected release. Trace one draft from authoring through preview, publication and later correction.

## Main flow

1. Edit the draft under current author rights. Save the revision and keep a recoverable state when validation or storage fails.
2. Preview the intended revision and audience. If review exists, bind the decision to the submitted revision and identify any change that needs another review.
3. Publish or schedule a release. Check the current authority and selected revision and make it visible when the actual publication requirements are met.
4. Restore, supersede or withdraw a release under the product's policy. Update linked surfaces and keep the relevant author history.

## Implementation boundaries

- Give draft, review, published revision and public route explicit identities. Keep draft autosave and public visibility controlled at their own boundaries.
- Validate content and needed assets before switching the active publication when a complete release is required. Reconcile projections or caches according to the supported publication contract.
- Protect draft previews and shared assets with the intended audience. Handle scheduled edits, cancellation, attribution and the product's visibility or retention rules.
- For material from a restricted source, preserve its identity and revision for eligible editors. Verify what may be released to the destination audience, including files and generated previews. Define whether a source's withdrawal triggers review or withdrawal of a published copy.
- Define update, slug change, redirects, unpublish and restore semantics for search, direct access and already shared references where relevant.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Draft and public version | Maintain an explicit active publication and identifiable draft revisions. | Expose draft saves to the public route by default. |
| Preview | Use the requested revision and current audience policy. | Provide a preview reference that grants broader or permanent access by accident. |
| Import from a restricted source | Review the selected text, attachment versions and destination audience together. | Publish private discussion links, notes or attachments just because they were visible to the editor. |
| Review | Record reviewer, scope and exact revision when approval matters. | Release edits under an approval for materially different content. |
| Publish | Validate prerequisites and confirm the outcome at the owned boundary. | Replace the visible version while a required asset or check is unready. |
| Scheduling | Specify time basis, revision selection and cancellation behavior. | Assume each scheduled request will run once or pick content according to an undocumented rule. |
| Restore and withdraw | Define effects on active release, routes, previews and history. | Treat editing history as equivalent to making a revision public. |

## Tradeoffs

### What should stay visible if publishing fails?

- Keep the last accepted public release when preparation fails and the workflow promises continuity. Preserve the candidate revision for correction or retry. If projections can lag, show the actual public state and the status of the attempted release.

### Which revision does a scheduled publication release?

- Choose whether scheduling pins a selected revision or intentionally follows edits under a defined contract. Show that choice to the editor. When review matters, bind the reviewed revision and re-evaluate any material change before the schedule fires.

### How should a draft preview be shared?

- Resolve the authorized audience when a preview opens, with a bounded capability only if the promised expiry and revocation allow it. Include media and generated previews in that scope. Make it clear which version is being reviewed and what action can publish it.

### Does restoring a revision publish it?

- Define the two operations in the product. Restoring can create a new draft for review. An explicitly authorized rollback can switch the active release to an eligible prior revision. Verify the intended effect at its own boundary and preserve useful authorship and history.

### How can an internal answer become a public article?

- Create a restricted draft sourced from the selected answer revision. Select text and attachments explicitly, and bind review to the intended public release. Check that the editor may release that material and the prepared files may reach the destination audience. Decide whether source withdrawal invalidates a draft or requires later withdrawal. Keep the original source and any private assets under their existing access policy.

## Related workflows

- Use [Collaborative documents](collaborative-docs.md) for drafts and revision conflicts, [Media](media.md) for readiness and [Social feed](social-feed.md) when an audience receives a published entry. Use [Forum](forum.md) for promoting a discussion or accepted answer into a draft, and [File sharing](file-sharing.md) for checking the audience of included attachments.

- WordPress Documentation “Revisions” describes comparing and restoring revisions of content.

## Acceptance cases

- Publishing fails during preparation. Verify the earlier public version and the author's recoverable draft.
- Edit a draft after review or scheduling. Confirm the actual selected revision and review policy on release.
- Withdraw one release and verify the page, share preview, search index and generated assets within the supported scope.
- Prepare a public draft from a private source. Changing or withdrawing the source follows the stated policy at review, release and retrieval.
