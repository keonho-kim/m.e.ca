# Transactional outbox, inbox and sagas
<!-- keywords: saga compensation distributed transactions idempotency DLQ ordering deduplication schema evolution -->
<!-- uses: messaging payments order processing notifications -->

Prefer one local transaction when one owner can commit the invariant. For a workflow spanning independent commits, persist progress and define which effects can be compensated.

## Survive a crash between publish and acknowledgment

1. Commit the domain change and an outbox row together. Include an event ID, tenant, aggregate ID, sequence and schema version. Keep the event ID stable across delivery attempts.
2. Publish from a leased batch. Mark delivery after acknowledgment. A crash after publish can produce a duplicate.
3. At the consumer, insert an inbox key scoped to consumer, tenant and event ID in the same transaction as the local effect. Acknowledge after commit. Keep deduplication records through the supported replay window.
4. For an external payment, persist intent and reuse a provider operation key. Reconcile an uncertain charge before another attempt. The inbox transaction only covers local effects.

## Decide what to do out of order

If order 42 receives sequence 9 before 8, stop that key and request the gap or reload an authoritative snapshot. Other orders can advance. Quarantine unreadable versions or poison events after bounded retries. Retain the reason and original identity for dead-letter queue (DLQ) replay. Check whether later events depend on the failed one.

## Compensate a partial workflow

For a [saga](https://learn.microsoft.com/en-us/azure/architecture/patterns/saga), record each completed step, its retry rule and recovery owner. Reserve stock, authorize payment, then confirm. A definitive decline releases the reservation once. A timeout first triggers a status lookup. If release fails, keep a visible pending compensation and resume it after restart.

Test a crash after publication and another after consumer commit. Replay the same ID and verify one business effect. See [command identity](api/commands-and-idempotency.md).
