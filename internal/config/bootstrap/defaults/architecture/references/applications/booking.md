# Booking, appointments and capacity
<!-- uses: reservations scheduling workflow -->

- Use this when a person selects a service, time or shared resource and expects a confirmed allocation. Define capacity and the exact operation that can award it.

## Main flow

1. Choose the service or occurrence and show eligible options in the relevant time zone. Expose terms, available quantity and any eligibility constraints the person must know.
2. Select a slot and collect needed details. If a hold is part of the flow, show its scope and actual expiry.
3. Confirm under current capacity, eligibility and terms. Give a receipt or resolving state for a known or uncertain result and preserve valid details when a slot becomes unavailable.
4. Cancel or reschedule through a supported path. Show what happens to the old allocation, the new one and notifications.

## Implementation boundaries

- Derive availability from the defined schedule and existing allocations. Recheck and claim the actual capacity at acceptance. Use the appropriate atomic constraint or equivalent race-safe operation.
- Give an availability quote, hold and confirmed reservation their own meanings. Model hold expiry and release when a multi-step flow needs a hold.
- Reconcile the same booking attempt after a lost response. If an external side effect matters, track it and correlate its outcome with the booking.
- Define who can view, book, cancel and reschedule. Keep participant details scoped and specify what calendar or notification subscribers can see.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Availability | Treat the displayed window as a view of eligibility and current allocations. | Guarantee a selection from an old display snapshot. |
| Confirmation | Enforce capacity and accepted terms at the authoritative operation. | Add a confirm step that can double-book under simultaneous requests. |
| Holds | Add a hold when a step needs reserved capacity. Specify owner, expiry and release. | Leave inventory unavailable indefinitely after abandonment or failure. |
| Reschedule | Define whether old and new allocations trade together or need visible reconciliation. | Release the old booking accidentally if the new one fails. |
| Cancellation | Release capacity according to the accepted outcome and protect already completed effects. | Increase capacity again whenever a cancel request is replayed. |
| Privacy | Expose eligible slots and scoped receipts with the intended audience. | Disclose other people's details through the availability calendar. |

## Tradeoffs

### When is a selected time actually reserved?

- A selection is an intent. Accept a reservation only after the capacity check and claim succeed. A separately modeled hold may reserve capacity before final commitment. Give it a bounded lifetime and let the confirmation operate on the same intended allocation.

### Do all booking flows need temporary holds?

- A short atomic confirm can serve a flow that needs only a small form. Add holds when a payment, review or long checkout needs a bounded reservation. Define clock authority and what happens when confirmation and expiry race.

### What if payment succeeds after a hold expired?

- Reconcile the admission and provider results separately. The acknowledged payment alone cannot create capacity that is gone. Apply the product's supported recovery, including an eligible replacement or compensation where justified, and keep the person informed of both outcomes.

### How should reschedule deal with the previous reservation?

- If the product promises to keep the current booking until a new one succeeds, enforce that invariant at the accepting operation or implement equivalent recovery across the relevant authority. Report which allocation is current and when notifications follow.

## Related workflows

- Use [Calendar](calendar.md) for recurrence and time-zone display. Use [Forms](forms.md) for participant details and [Commerce](commerce.md) when accepted terms and payment need separate states.

- Google Calendar Help “Learn about appointment schedules in Google Calendar” describes sharing a booking page based on availability.

## Acceptance cases

- Two people request the last unit of capacity. At most one eligible reservation is accepted for that unit.
- The response disappears after confirmation. Retrying recovers the same reservation and outcome.
- A hold expires or a reschedule loses the new slot. Protect the old or new allocation according to the configured policy and give a recovery path.
