# Server state, query keys and optimistic updates
<!-- keywords: rollback reconciliation mutations invalidation normalization selectors IndexedDB draft cross tab synchronization -->
<!-- uses: optimistic editing offline drafts synchronization -->

Assign one owner to each kind of state. Keep shareable navigation in the URL, confirmed records in the server cache, unsaved fields in a form draft and temporary focus or disclosure state near the control. Derive counts and filtered views from their source.

## Define identity and freshness

Include tenant, resource, filters, sort and page cursor in query keys when they affect results. Use stable normalized IDs for entities shared across lists when repeated updates justify the coordination. Subscribe through focused selectors. Invalidate only affected detail and list queries when membership or sorting changes.

## Reconcile overlapping saves

For a rename from A to B followed by C, retain the confirmed revision and pending mutations separately. Render the latest applicable intent. When B fails, remove B's patch and recompute over the confirmed record. Restoring the whole A snapshot would erase C. Serialize dependent writes or use server revisions to resolve races. Reject stale replies even after abort.

Keep an unsent draft through navigation when recovery matters. For a durable draft in IndexedDB, include account, document, schema and base revision. Handle [quota failure or eviction](https://developer.mozilla.org/en-US/docs/Web/API/Storage_API/Storage_quotas_and_eviction_criteria) visibly. Notify other tabs of a revision change and refetch before replacing local data. Resolve dirty conflicts explicitly and clear scoped state on sign-out.

Throttle the first save, edit in a second tab and navigate back. Verify the latest intent, confirmed data and conflict path separately. See [client state](client-state.md).
