# Keyset pagination, ranked merges and fan-out
<!-- keywords: cursor pagination keyset ranking fanout materialized view timeline top K scatter gather -->
<!-- uses: social feed Instagram timeline search logs reporting -->

Define a total order, the snapshot contract and visibility before writing a cursor. Choose an index that supports the actual equality predicates and sort. Inspect representative plans, rows scanned, bytes transferred and sort spills.

## Seek from the last accepted key

For descending creation time and ID, carry both fields. The following predicate belongs inside the authorized query. Apply current visibility and any additional filters as well.

```sql
WHERE tenant_id = :tenant
  AND (created_at < :time OR (created_at = :time AND item_id < :id))
ORDER BY created_at DESC, item_id DESC
LIMIT :count
```

Use immutable, non-null keys with consistent precision, collation and comparison direction. Bind the cursor to the authorized scope, filter, sort and generation. Reject tampered or expired tokens. When a score changes during traversal, freeze its ranking generation or define explicit refresh semantics.

## Merge candidates under a budget

- For ordered partitions, use a heap of current heads and advance only the selected source. Bound concurrency, buffers and per-source deadlines. Preserve unconsumed candidates with per-source positions or a repeatable snapshot.
- Filter by eligibility, remove duplicates and apply the same comparator across sources. Fetch selected fields in batches and restore order after hydration. Recheck access before publishing. Stop at a scan or time limit and return an honest partial status.
- A page can contain zero visible rows while more candidates remain. Advance past discarded items without advancing over eligible items that have not been returned. Avoid an unbounded refill loop.
- For expensive scoring, distinguish the cost and recall of generating candidates from exact top-K within the candidate set. A chronological fallback must still respect authorization.

## Materialize when repeated reads justify it

Partition large fan-out jobs by recipient range, checkpoint each range and deduplicate by recipient, source ID and generation. Store IDs and revisions where possible. Merge hot sources on demand. Retain deletion markers across the replay window.

Test identical timestamps, a concurrent delete, a blocked recipient, a stale cursor and partial shard failure. See [query plans](performance/query-paths.md), [ranking](performance/search-and-ranking.md) and [projection rebuilds](storage/projection-rebuild.md).
