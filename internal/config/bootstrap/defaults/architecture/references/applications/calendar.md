# Calendars and events
<!-- uses: recurrence scheduling workflow -->

- Use this when people create, find or attend events and need their time, location or attendance state to stay understandable across changes.

## Main flow

1. Open the relevant calendar or event list and resolve the intended time range in its display zone. Keep all-day events identifiable.
2. Create a single event or a recurring series. Show the organizer, the event's intended time basis and those invited where appropriate.
3. Open an occurrence to change attendance, time or cancellation. Dragging or resizing an occurrence can propose a new time. Use the same change operation as the editor and confirm occurrence or series scope when it applies. Notify affected people from the accepted change.
4. Reconcile displayed events, invitations and calendar integrations by identity and revision after a change, retry or reconnect.

## Implementation boundaries

- Represent date-only events, fixed instants and recurring local times according to their meaning. Preserve the organizer's time zone when a series follows local civil time.
- Identify an occurrence by its series and original occurrence key. A moved instance can retain identity when its displayed start changes.
- Give organizer changes, per-person attendance and external invitation delivery their respective outcomes. Bound expansion of open-ended series to the requested range.
- Set rules for edit scope, conflicts, reminders and event visibility. Restrict calendar data at read, export and invitation boundaries.

## Decision checks

| Decision | Do | Don’t |
| --- | --- | --- |
| Time meaning | Preserve date-only, event zone and exact instant according to the event's model. | Convert every all-day entry into a midnight instant. |
| Recurrence | Keep the series rule and occurrence identity when creating exceptions. | Rewrite the whole series whenever one event moves. |
| Edit scope | Let the person choose this occurrence or a relevant series scope before applying the change. | Hide the impact on attendees behind an ambiguous Save action. |
| Attendance | Bind each reply to the intended event and revision policy. | Carry an obsolete RSVP to a replacement occurrence without a rule. |
| Delivery | Report an accepted event change and track pending or failed notices separately. | Resend every invitation after a lost response. |
| Expansion | Materialize or query only the needed time window with stable ordering. | Generate every future occurrence of an open-ended recurrence. |

## Tradeoffs

### Which time values need to be stored?

- Store a date for all-day semantics, an instant for an absolute event, and a local recurrence rule plus time zone when a series follows a wall clock. Display the relevant time zone and choose an explicit policy for skipped or repeated local times around clock changes.

### What is the identity of a moved occurrence?

- Keep a key based on its series and original occurrence. Save new display times as an exception. That identity keeps cancellation, RSVP, direct routes and integrations attached to the same occurrence after a move.

### Should a calendar forbid overlap?

- Allow overlap where the calendar is for planning or recording events. When accepting a reservation claims limited availability, enforce the invariant at the booking authority. Define what tentative calendar entries and confirmed allocations promise.

### How should synchronization handle a late update?

- Apply a source's changes within its ownership boundary. Compare revisions or reconcile with authoritative state before applying ambiguous updates or deletes. Preserve a useful visible state if an external source has delayed or stopped syncing.

## Related workflows

- Use [Booking](booking.md) when a slot or resource must be allocated exclusively. Use [Forum](forum.md) for an event discussion and [Messenger](messenger.md) for notification delivery and retries.

- Google Calendar Help “Create a recurring event” describes changing one occurrence in a repeating event.

## Acceptance cases

- Move one occurrence and verify the series, direct links and attendance follow the chosen scope.
- View an all-day event in different zones and a recurring local-time event across a clock change.
- Cancel an occurrence while invitation delivery is delayed. The current event and later notices reflect the accepted cancellation.
- Propose a move into an unavailable time. Keep the confirmed occurrence and explain the conflict without sending an update.
