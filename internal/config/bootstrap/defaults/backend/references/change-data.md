# Incremental data pipelines and CDC
<!-- keywords: ETL backfill change data capture streaming checkpoint watermark -->
<!-- uses: ETL incremental analytics replication -->

Choose a repeatable source boundary and a durable destination checkpoint. A nightly ETL job can rescan a small snapshot. Use change data capture (CDC) where deletes, high volume or latency make a full scan impractical.

1. Pair the initial snapshot with a log position under the source's consistency rules. Retain changes during backfill. Check log retention against worst-case copy time.
2. Transform bounded batches. Track source position per partition and source version per entity. Use versioned upserts and deletion markers so an older replay cannot resurrect a row.
3. Commit the destination effects and checkpoint together where possible. Otherwise commit effects first and make replay safe. For parallel work, advance only through consecutive completed positions.
4. Track lag, oldest pending change, rejected records and bytes in flight. Apply backpressure before buffers grow. If retention overtakes the reader, rebuild a fresh generation and reconcile before switching.

## Check a late event

For hourly sales, a watermark expresses progress in event time. Decide how long to accept late corrections and whether to revise an already published total. A log offset tracks consumption and cannot settle that business rule.

Replay a batch after the sink commits, include a delete during the snapshot and change the event schema mid-run. Compare totals and missing keys against a consistent source view. See [projection rebuild](storage/projection-rebuild.md) for snapshot boundaries.
