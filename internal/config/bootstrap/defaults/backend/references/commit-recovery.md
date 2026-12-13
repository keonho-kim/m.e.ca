# Recover a write after a lost response
<!-- uses: order processing bulk imports retries -->

A client timeout cannot tell the caller whether a write committed. Start by identifying the durable operation, the caller's scope and the evidence available after reconnect.

## Trace a retried import

- Validate the required fields and reject bad records before publishing any effect when the import is atomic. With large inputs, stream into isolated staging and give staging an owner and expiry.
- Choose identity from the business rule. A file identity can reject a repeated upload while preserving legitimate identical rows. A uniqueness constraint on row values alone may discard real events.
- Store the operation key, input digest and committed result in the same transaction as the domain change when possible. Scope keys to their caller. Reusing a key with different input must fail clearly.
- If the reply is lost, look up the committed result by key. Resume or retry only when the current state permits it. Keep interrupted, rejected and committed operations distinguishable.
- If the write triggers external delivery, commit an outbox entry and deduplicate consumption. Define recovery for an acknowledged external effect whose local receipt was lost.

## Verify the invariant

Use a disposable store. Interrupt after commit and before the reply, repeat the same request and check the durable effect occurs once. For an atomic import, reject a malformed final row and confirm no earlier rows became visible. Select the case matching the actual contract.

See [transactions](storage/transactions.md) for isolation and [commands](api/commands-and-idempotency.md) for caller-visible outcomes.
