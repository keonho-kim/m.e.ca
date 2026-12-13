# Social feed and community discovery
<!-- uses: social feed discovery workflow -->

- Use this when people follow accounts, publish to an audience and discover updates across a changing set of authors.

## Main flow

1. Choose the relevant feed, such as Following, a group or a public topic. Load a bounded, ordered slice and keep its scope visible.
2. Publish a post with a clear audience and attachment state. Make the result visible to eligible readers after the operation accepts it.
3. Apply reactions and follows as explicit user actions. Define what mute, unfollow, block and privacy changes mean on each affected surface.
4. When readers refresh, page or resume, add eligible entries without losing the current reading position. Show recoverable loading, empty and restricted states.

## Implementation boundaries

- Let the canonical post and current audience policy govern direct view, feed candidates, search, embeds and previews. A reshare carries a reference and follows the original's visibility policy.
- Decide where a relationship affects ranking, notifications or access. Removal from one feed and revoked access have different consequences through derived views.
- Use stable post identities and cursor semantics. If ranking can reorder items during a scroll, choose a defined snapshot or a refresh model.
- Choose fan-out, cache and invalidation boundaries from measured reader and publisher load. Define how stale content is prevented from resurfacing after a privacy change.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Audience | Show the audience before publishing and enforce it on the final read or delivery path. | Treat a list filtered by the browser as an access boundary. |
| Shares and quotes | Re-evaluate referenced content when displaying it and define what survives removal. | Widen visibility by copying restricted content into a public share. |
| Relationships | State which routes and notifications a mute, unfollow or block affects. | Make all relationship changes behave like the same hidden row. |
| Paging and updates | Keep a stable identity and sort tie breaker. Reveal new entries without resetting the current reading position. | Replace the entire feed on every reaction or late page. |
| Reactions | Scope the person's selection and its retry to the actual post. Reconcile counts with confirmed results. | Report speculative counts as settled after a failed update. |
| Derived views | Recheck canonical visibility at delivery or enforce its current revision on materialized views. | Keep a previous audience indefinitely in search, cache or previews. |

## Tradeoffs

### Does a repost inherit its audience?

- Choose a product rule for repost eligibility and the audience of the activity itself. Reading the referenced content still checks the current original audience. When the original becomes unavailable, remove the repost's preview or show eligible context under the chosen policy.

### What is the difference between mute and block?

- Specify the actions for this product. A mute commonly changes what the person sees and which notices they receive. A block can constrain who may interact or access content if the product promises that behavior. Verify each relevant route and the outcome for older notifications and shared posts.

### How can paging stay stable while ranking changes?

- Use a stable ordered slice or a ranking revision for a paging session when continuity matters. Offer a useful refresh for new items. Recheck visibility separately from ordering so a privacy change takes effect even within the old ordering context.

### When is a precomputed feed justified?

- Measure where reads or delivery become costly. A query over eligible authors can serve a bounded workload. A precomputed feed can reduce repeated reads when it has a revision and removal strategy, bounded work, and a way to reconcile lag when a publisher or reader's access changes.

## Related workflows

- Use [Forum](forum.md) for threaded replies and moderation. Use [Media](media.md) for pending processing and playback. Use [File sharing](file-sharing.md) when media retrieval must follow audience restrictions.

- Mastodon Documentation “Posting to your profile” describes choosing visibility for a post.

## Acceptance cases

- A member changes an old post's audience. Test direct access, feed cache, search and notification previews under the new policy.
- A reader follows, mutes or blocks someone. The expected surfaces update according to that relationship.
- Overlapping pages or late updates arrive during scrolling. Each visible post keeps one identity and usable reading position.
