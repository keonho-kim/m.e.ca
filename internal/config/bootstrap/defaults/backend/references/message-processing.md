# Message processing, acknowledgment and redelivery
<!-- keywords: checkpoint concurrency parallel consumption messaging message queue broker ordering delivery consumer group ACK offset partition rebalance dead letter DLQ retry lease -->
<!-- uses: messaging email notifications order processing background jobs telemetry -->

Start with the failure after a successful effect and before an acknowledgment. The retry must either recover that effect or decline to repeat it. For choosing a queue, subscription or retained log, use `meca:architecture` and `references/messaging.md`.

## Publish and consume

1. Record a stable message ID, tenant, ordering key, schema version and correlation ID. Keep the operation ID stable across retries. Store a reference and checksum for oversized bodies. Minimize private metadata.
2. If a database change produces a message, commit the [outbox](event-delivery.md) with the change. Publish from a bounded batch. Handle rejection, unroutable messages and uncertain confirms under the broker's actual contract.
3. Validate scope and schema before processing. Insert a consumer-scoped deduplication record and apply the local effect in one transaction. Acknowledge only after commit. For external effects, store intent and reconcile by operation key.
4. Bound the in-flight count and bytes, including decoded bodies and pending retries. For a leased queue, size or renew the [visibility timeout](https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html) within a total deadline. Fence an expired worker at the durable write boundary.

## Handle parallel completion and partition rebalancing

Assume a partition has pending offsets 40, 41 and 42. If 42 finishes first, advancing the checkpoint beyond 40 can lose work after restart. Track completed positions until the earlier work commits. For a next-offset convention, committing 40 and 42 allows a checkpoint of 41. Once 41 finishes, advance to 43. Track the actual delivered order where source offsets can be sparse.

On reassignment stop taking work for revoked partitions, drain or cancel owned tasks, and prevent a stale owner from committing a newer checkpoint. For strict per-key effects, serialize those effects even if checkpoint tracking supports parallel completion.

## Bound failure and recovery

Retry transient failures with capped backoff and jitter. Quarantine invalid payloads with the original identity, safe diagnostics and a replay owner. For strict ordering, pause dependent work for the affected key until the gap is repaired. A dead-letter queue cannot restore order by itself.

Measure lag in time and records, oldest unacknowledged age, redelivery rate, processing latency, dead-letter growth and retained bytes. Exercise a crash after commit, duplicate delivery, a slow consumer and a rebalance during processing. See [streams](api/streams.md) for connection lifetime and [change capture](change-data.md) for snapshots.
