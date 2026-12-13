# Fan-out, aggregation and materialized views
<!-- keywords: fanout fan in scatter gather push pull hybrid materialization ranking timeline -->
<!-- uses: social feed timeline Instagram notifications recommendations search aggregation -->

A single fact may affect many readers. Identify the authoritative record, its eligible recipients and how late each projection may be. Calculate write amplification, read amplification and skew before choosing where to assemble the result.

| Method | Good fit | Bound |
| --- | --- | --- |
| Pull on read | Few sources per reader or many inactive readers | Number of parallel fetches, deadline and merge memory |
| Push on write | Frequent reads and bounded recipient sets | Work per event, queue age and derived storage |
| Hybrid | A few sources dominate fan-out | Duplicate suppression and transition between strategies |
| Hierarchical aggregation | Many producers contribute to a common total | Partial aggregate versions, correction and recomputation |

## Decide with workload numbers

At 50 source changes/s and 400 recipients per change, eager delivery creates 20,000 derived updates/s. One change with 5 million recipients can dominate a queue. Compare that burst against the cost of merging recent changes on demand for active readers. Measure percentiles by source and tenant. Avoid fixed popularity thresholds without evidence.

A notification, search index and timeline may all derive from the same fact. A notification needs an idempotent delivery key. An index can rebuild from a checkpoint. An ordered view can merge stored candidates with newly fetched ones. Keep the required delivery contract separate for each.

## Bound scatter and gather

Partition by a stable key. Limit concurrency, propagate the deadline and stop unnecessary branches. For partial results, expose missing sources and the freshness boundary. A financial total may require all partitions to succeed. Never let a partial result silently become a complete cached answer.

Use [bounded merges](algorithms/costs.md) for ordered candidates. Apply eligibility before ranking and recheck current access before delivery. Preserve the source version and tombstones during rebuilds. Test duplicate delivery, a hot partition, removal during paging and a strategy change with old jobs still active.

See [event-driven boundaries](event-driven.md). For implementation use `meca:backend` with `references/ordered-queries.md` or `meca:frontend` with `references/windowed-collections.md`.
