# Messaging patterns and delivery guarantees
<!-- keywords: messaging message queue chat pub sub broker consumer group partition ordering at least once exactly once delivery guarantees -->
<!-- uses: chat messaging notifications order processing background jobs telemetry -->

Describe who owns a message from creation to its last required effect. Name the sender, durable handoff, intended receivers, allowed delay, ordering key and recovery source. Use a direct call when one owner can complete the operation now.

| Need | Mechanism | Decision to make |
| --- | --- | --- |
| One worker should handle a unit of work | Competing consumers on a durable queue | Lease, retry limit and repeatable effect |
| Independent recipients each need a copy | Publish/subscribe with separate subscriptions | Retention and slow-consumer behavior per subscription |
| Rebuild or replay from a position | Partitioned append-only log with consumer checkpoints | Order within a key, replay horizon and snapshot recovery |
| A reply must arrive later | Request/reply with a correlation ID and expiry | Late responses, duplicate replies and cancellation |
| Only the latest value matters | Coalesced state update or an ephemeral channel | Which updates may be lost and how to refresh state |

## Choose the guarantee at the business boundary

- At-most-once delivery accepts loss to avoid redelivery. It may fit disposable presence updates.
- At-least-once delivery permits repeats. Give each logical operation a stable identity, and commit deduplication with the effect. A payment timeout still needs reconciliation with the external authority.
- State exactly which writes an exactly-once claim covers. A broker transaction cannot by itself make a separate database mutation or external API call atomic. Identify the commit boundary and demonstrate recovery at every gap.

A [publisher confirm and a consumer acknowledgment](https://www.rabbitmq.com/docs/confirms) cover different boundaries. For a user-visible message, distinguish local pending, accepted by the service, delivered to a device and read by a person. A transport acknowledgment alone cannot prove the later states.

## Preserve order without serializing everything

Partition by the smallest key that needs serialization, such as device, account or document. Include a sequence or source revision when gaps matter. A single hot key can limit throughput. Split it only if independent subkeys can preserve the invariant or the consumer can reorder within a bound.

Trace a failure after publish, a crash after commit, a new consumer taking ownership and a replay beyond retention. Specify how to recover missing records and how long duplicate detection survives. See [fan-out](fan-out.md), [event-driven design](event-driven.md) and [flow control](streaming.md). For implementation read `meca:backend` with `references/message-processing.md`.
