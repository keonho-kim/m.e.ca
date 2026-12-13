# Windowing, infinite scroll and scroll restoration
<!-- keywords: virtualization virtual list infinite scroll anchor pagination windowing incremental rendering -->
<!-- uses: social feed Instagram timeline chat logs search tables -->

Budget network pages, retained records and visible DOM independently. A paginated API can still grow an unbounded client cache. A virtualized list can still retain all decoded images and subscriptions.

## Fetch and reconcile

- Key each request by scope, filters, order, revision and cursor. Keep one pending load per cursor. Abort superseded reads and reject late results. A filter change starts a new generation.
- Merge ordered IDs separately from row state. Deduplicate by stable identity. Do not assume an empty page means completion when a next cursor is present. Stop repeated cursors and bound automatic refill.
- Keep a keyboard-accessible Load more action or explicit paging. An intersection observer may trigger earlier loading. Preserve retry after failure. For a continuous stream, pause automatic following when the reader leaves the end and offer a return action.

## Keep the visible position stable

Record the first visible item and its offset before prepending or resizing. Restore against that item after layout. If removed, choose a surviving neighbor. Preserve selection and keyboard focus when evicting rows. Coordinate with native scroll anchoring and history restoration to avoid double adjustments.

For moderate sections, pair `content-visibility: auto` with a representative `contain-intrinsic-size`. Retain normal rendering where unsupported. For a larger collection use a bounded visible window and measured overscan. Invalidate variable-height measurements when width, font or content changes. Evict inactive pages with enough cursor information to restore them.

Reserve image dimensions, use responsive sources and lazy-load offscreen images. Keep a likely LCP image eager with high fetch priority. Pause offscreen playback and release unused previews. See [stream consumption](stream-consumption.md).

Check a live log with prepended history, a long ranked list after a filter change and keyboard return from a detail view. Measure retained bytes, number of rendered rows and interaction latency after sustained scrolling.
