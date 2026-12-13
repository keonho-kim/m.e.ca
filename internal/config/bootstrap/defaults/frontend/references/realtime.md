# Real-time messaging and connection recovery
<!-- keywords: realtime messaging chat WebSocket SSE EventSource polling reconnect replay heartbeat subscriptions -->
<!-- uses: chat messaging notifications collaboration monitoring live updates streaming -->

Choose by direction, freshness, event rate, recovery contract and platform support. A connection transports bytes. Durable delivery, ordering and recovery require application state.

| Need | Candidate | Tradeoff |
| --- | --- | --- |
| Occasional freshness | Conditional polling | Avoid overlapping requests and slow down in inactive views |
| Continuous server-to-client events | [Server-sent events](https://developer.mozilla.org/en-US/docs/Web/API/Server-sent_events/Using_server-sent_events) | Confirm authentication, proxy buffering, replay IDs and reconnect behavior |
| Duplex interaction | [WebSocket](https://developer.mozilla.org/en-US/docs/Web/API/WebSocket) | Own reconnect, subscriptions, message limits and flow control |
| One long response to one request | [Streaming fetch](stream-consumption.md) | Frame partial records and handle cancellation |

## Reconnect without losing changes

1. Scope a subscription by account, resource, filter and generation. Validate the endpoint and credentials. Avoid leaking reusable tokens into URLs or logs. Close and clear old subscriptions on account change.
2. Establish a snapshot with a consistent watermark and consume changes after it. Deduplicate by stable ID. Advance the resume cursor only after applying the change. For opaque cursors use the server's gap signal. Never assume IDs are contiguous without a protocol guarantee.
3. On disconnect, retry with capped jitter and a single reconnect owner. Avoid a second retry loop around automatic EventSource reconnection. Reauthorize and resume from the last accepted position. If retention has expired, fetch a fresh snapshot while preserving unsent input.
4. Link pending commands to authoritative echoes by operation ID. Distinguish sent, accepted, delivered and read when the protocol exposes those states. A successful send cannot prove remote completion.

## Bound the queue

Classic WebSocket lacks automatic incoming backpressure. Bound queued bytes and work per frame. Coalesce replaceable presence or progress values. For ordered changes use application credits, pause or disconnect and resynchronize. Monitor outgoing buffered bytes separately. Release listeners, timers and subscriptions on teardown.

Exercise a duplicated event, missing sequence, stale callback from an old connection, denied resume and a hidden tab returning to a burst. Verify one visible result per effect and a usable refresh path. See `meca:backend` and `references/api/streams.md` for transport guarantees.
