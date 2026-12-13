# Interaction patterns by state and failure mode
<!-- keywords: search filtering forms bulk selection aggregation optimistic concurrency live updates collaboration -->
<!-- uses: commerce order processing checkout booking search forms dashboards realtime charts collaboration -->

Choose the implementation from the user's operation, the authoritative state and what a stale result could damage. A single screen may combine several of these patterns.

| Operation | State and implementation | Failure check |
| --- | --- | --- |
| Search, filter and sort | Keep submitted criteria in the URL. Debounce suggestions, respect IME composition and reject superseded reads. | Clear input mid-request and navigate back. |
| Edit and submit | Keep a draft, base revision and stable operation ID. Separate validation from uncertain completion. | A lost reply must not erase later edits or repeat a charge. |
| Select across pages | Distinguish visible IDs, explicit selection and all matching records with exclusions. Bind selection to the filter generation. | Change the filter before submitting a bulk operation. |
| Compare aggregates | Request scoped summaries and fetch details on demand. Downsample by visible resolution while retaining material extrema. | Distinguish missing samples from zero after changing range. |
| Navigate large results | Use [windowed collections](windowed-collections.md) and retain an anchor. | Return from details after an item was removed. |
| Receive asynchronous changes | Separate confirmed records, pending commands and transient presence. Reconcile [subscriptions](realtime.md) with a snapshot and cursor. | Duplicate a local echo and reconnect beyond retention. |
| Process a large response | [Decode incrementally](stream-consumption.md), bound retained chunks and publish useful partial results. | Switch resources while the previous reader is still active. |

## Compose independently owned decisions

A view with a large table and a side editor may keep page filters in history, selection in the table owner and unsaved input in a revisioned draft. Refresh confirmed data without discarding the draft. Revalidate the current selection before a destructive bulk operation. If a remote edit conflicts, preserve the user's work and provide a comparison.

See [rendering](rendering.md), [interaction contracts](ui/interaction-contracts.md), [client state](client-state.md) and [cache reconciliation](cache.md).
