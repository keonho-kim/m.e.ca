# Forum, bulletin board and Q&A
<!-- uses: discussion moderation workflow -->

- Use this when a durable topic or question anchors a conversation people can revisit. Choose the board, category or workspace where posting and reading occur.

## Main flow

1. List accessible topics with a defined sort, category and pagination. Keep pinned items and normal results consistent across pages.
2. Create a draft or post a topic. Give posted, awaiting review and rejected content a status the author can understand.
3. Open a topic, follow its replies and link to an eligible reply. Check current thread state and audience when accepting a posting or edit.
4. When moderation, deletion or an accepted answer changes the topic, reconcile the topic page, listings, search, counts and notifications.

## Implementation boundaries

- Give topics and replies stable IDs. Decide allowed nesting and how a reply retains its context after an ancestor is removed.
- Define reader, author and moderator authority for publishing, editing, locking, pinning, approving and hiding. Scope searches and reply links consistently with the current category policy.
- Model the accepted answer as a relationship to an eligible reply. Clear or re-evaluate it when that reply is hidden or removed.
- Decide whether public timestamps, revision history, moderator evidence and content retention follow different rules. Expose each only to eligible readers.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Topic and reply references | Preserve stable identities across edits, moves and permalink navigation. | Store display positions as the identity of replies. |
| Moderation | Apply current permissions to create, edit, view, search and export. Record the authorized decision where moderation history is needed. | Rely on hidden buttons or CSS to protect unpublished text. |
| Lock and review | Check the current state again when accepting a reply. Explain the outcome and preserve unsent text when posting becomes unavailable. | Let a stale composer bypass a lock or consume the user's draft. |
| Deletion | Decide the fate of replies, quotes, accepted-answer pointers and generated previews. | Leave removed text visible through quoted snippets, caches or indexes in the scope the app controls. |
| Listing | Define the pin range, sort order and tie breaker. Show the current filter and category on return. | Place the same pinned topic in every page of ordinary results. |
| Q&A | Allow the permitted actor to choose and replace an eligible answer. | Infer an accepted answer from vote count unless the product defines that rule. |

## Tradeoffs

### What happens to children when a parent is deleted?

- If replies stay useful and visible, keep an authorized placeholder and the reply structure while removing the parent's content. If the product removes the subtree, apply that decision to direct links, search, notifications and counters. Test both a removed reply and a hidden whole thread.

### How should unapproved drafts look?

- Give the author and reviewer their respective views and actions. Keep pending posts outside public results, counters and notification fan-out. Use a specific review result and preserve a recoverable draft if the author can correct it.

### How do pinned and sorted pages fit together?

- Choose whether pins form a separate bounded group or occupy a defined part of the same ordering. When paging by a cursor, keep the same sort and scope and exclude IDs already shown in an independent pin group. Refresh deliberately when a category change invalidates the cursor.

### What should a link to a moderated reply do?

- Resolve the reply under the current viewer's permissions. For an inaccessible reply, show the parent topic or a consistent unavailable state where allowed. Keep the response from disclosing text or existence that the viewer cannot learn.

## Related workflows

- Use [File sharing](file-sharing.md) for attachments under the post's access policy. Use [Project management](project-management.md) for turning an idea into tracked work, [Content publishing](content-publishing.md) for promoting an answer into a draft, and [Social feed](social-feed.md) for follow, mute and audience changes.

- GitHub Docs “About discussions” describes Q&A categories and marking replies as answers. “Managing discussions” describes creating an issue from a discussion.

## Acceptance cases

- The author removes a reply with children. The chosen policy preserves necessary navigation and hides removed content.
- A moderator hides an accepted answer. The answer marker, direct link and search result follow the new visibility.
- While paging, a topic is pinned or moved. The visible set follows a clear ordering and scope.
