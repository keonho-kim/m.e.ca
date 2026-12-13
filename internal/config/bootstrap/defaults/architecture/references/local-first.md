# Local-first sync and offline conflicts
<!-- keywords: offline synchronization merge CRDT tombstones -->
<!-- uses: collaboration offline editing replication -->

For an optimistic client update or an out-of-order save response, use `meca:frontend` and `references/cache.md`.

Decide what a user can complete offline and what still needs an authority. A saved local edit, an accepted server mutation and a change seen on another device are distinct outcomes.

1. Commit the local change and pending operation together. Include the account, object ID, stable operation ID and base revision. Partition pending changes by identity.
2. Reconnect from the last durable checkpoint. Apply remote updates and advance the cursor atomically. Deduplicate an acknowledged operation if its reply was lost.
3. Rebase pending edits on the confirmed version. Keep unresolved input available and explain which action will publish it. Recheck permissions at the destination.
4. Retain deletion markers until peers have caught up or require a fresh snapshot. Preserve unsent edits during a reset. Avoid silently resurrecting deleted records.

## Pick the merge by meaning

- Combine edits to independent fields using the common base. When two devices change the same delivery address, present both versions. A wall clock cannot decide which address was intended. Use last-write-wins only for values where losing an edit is acceptable.
- For collaborative text, consider a CRDT when concurrent edits must converge without central sequencing. Budget metadata, compaction and recovery of a long-offline replica. For infrequent collisions, an explicit comparison may suffice.
- Stock allocation requires an authoritative check or a preallocated allowance. Show pending status until confirmed.

Disconnect two devices, edit both, delete on one and reconnect in reverse order. Repeat a response and restart mid-sync. Check convergence, pending work and account isolation. See the [fieldwork example](applications/offline-fieldwork.md).
