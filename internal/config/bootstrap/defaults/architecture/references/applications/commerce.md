# Commerce and marketplace orders
<!-- uses: checkout payments orders workflow -->

- Use this when a purchaser chooses goods or services and needs a reliable order, fulfillment and recovery path. Trace the accepted commitment through order lines, stock or availability, payment and delivery where they apply.

## Main flow

1. Build a cart or quote under the correct buyer and seller scope. Show amounts, currency, availability and supported delivery terms.
2. Recheck the quote, stock and authority at checkout. Save the agreed order snapshot and show an acknowledged or still-resolving outcome.
3. Update payment and fulfillment from their respective evidence. Expose line-level results for split delivery, cancellation or return if supported.
4. Reconcile unknown writes and duplicate or out-of-order events. Give eligible buyers and operators a way to inspect the accepted result and supported recovery.

## Implementation boundaries

- Preserve the purchased description, amount, quantity and relevant terms at acceptance. Link current catalog details where useful.
- Identify each order, payment operation, shipment and return in its own scope. Choose how the parent status reflects partial results.
- Where stock or capacity is constrained, enforce its allocation at the actual write boundary and define reservation expiry or release.
- In a marketplace, enforce buyer and seller access at order and line level. Keep fulfillment, cancellation and settlement with their actual owners.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Accepted price | Record the agreed price, currency, quantity and terms with the order. | Recalculate old purchases from the latest catalog. |
| Capacity | Validate available quantity where it is claimed and model release if held. | Guarantee inventory from a cached product page. |
| Duplicate events | Reconcile provider and application identities before another side effect. | Charge, fulfill or refund again because an acknowledgement went missing. |
| Partial outcomes | Track line quantities and derive a meaningful summary from real results. | Mark an entire order fulfilled or refunded from one successful line. |
| Marketplace access | Enforce scope when a buyer, seller or operator reads or changes each record. | Expose another seller's items or private details in a shared order view. |
| Recovery | Give the buyer a durable status path for uncertain results. | Ask for another purchase before the first commitment is resolved. |

## Tradeoffs

### Which information should be frozen when accepting an order?

- Identify what the buyer agreed to, such as quantity, price, currency, taxes or adjustments and relevant delivery terms. Store enough to explain the purchase and later recovery. Record a new proposal when the quote changes before acceptance and require any necessary confirmation.

### What if payment and order creation report different outcomes?

- Keep both operations correlated by stable identity. Verify authoritative outcomes and recover the accepted order or apply the product's defined compensation. Show a resolving state while uncertain. A provider timeout leaves the actual side effect uncertain until reconciled.

### How should partial cancellation or return affect the whole order?

- Track eligible line quantities, associated delivery and financial effects. Derive the parent summary from accepted line results. Preserve fulfilled or intentionally retained items, and report unresolved quantities or a pending provider action separately.

### When does a cart reserve stock?

- Choose a hold when the flow needs a bounded reservation during an intermediate step. Otherwise claim stock during the accepting operation. For a hold, define its duration, owner, release on abandonment or failure, and behavior when checkout races with expiration.

## Related workflows

- Use [Booking](booking.md) for constrained allocations, [Customer support](customer-support.md) for follow-up and [Reporting](reporting.md) for scoped order or fulfillment views.

- Shopify Help Center “Fulfilling orders individually” describes fulfilling selected items from an order.

## Acceptance cases

- A buyer retries checkout after the response is lost. The order and payment operations are recovered without duplicating commitments.
- The product changes after acceptance. Order history still describes the agreed purchase.
- Fulfill or return one line and verify quantities, summaries and seller-specific visibility.
