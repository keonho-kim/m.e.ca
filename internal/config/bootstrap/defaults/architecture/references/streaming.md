# Streaming, segmentation and flow control
<!-- keywords: data streaming chunks segmentation throughput backpressure CDN adaptive bitrate HLS DASH -->
<!-- uses: large files file transfer video audio Netflix YouTube live streaming exports telemetry -->

Classify the unit of work before choosing a protocol. A byte stream, a sequence of records and a sequence of independent jobs have different boundaries. Decide how much may be buffered, how quickly the first result is needed and what a consumer can safely repeat.

| Constraint | Start with | Cost to check |
| --- | --- | --- |
| Small finite immutable value | One bounded transfer with a validator | Peak decoded size per concurrent request |
| Large sequential input or output | Pull-based chunks with incremental decoding | The largest unfinished record and transformation state |
| Random access or interrupted downloads | Byte ranges over a stable revision | Validator changes, compression and range support |
| Independent transformations or adaptive quality | Immutable segments and a versioned manifest | Scheduling overhead, alignment, indexing and publication |
| Continuous changes with multiple consumers | Ordered records and a retained cursor or snapshot | Lag, replay window and per-subscriber buffers |

## Separate control from transfer

Keep authorization, revision selection, lifecycle and cancellation with the control plane. Let the data plane transfer the selected representation with a bounded buffer. A transfer completing, a transformation succeeding and a result becoming visible are separate events. Publish a new pointer only after the referenced data is available.

A multi-gigabyte export can be produced row by row, transformed in batches and written to object storage. An interactive stream may deliver records directly. For a large model artifact or map tiles, immutable pieces enable partial retrieval and shared edge caching. For timed media, align switchable representations at decodable boundaries. Use [HLS](https://developer.apple.com/streaming/) or DASH where adaptive delivery is justified.

## Check capacity and failure

- Bound each stage by bytes and item count. With 200 transfers and four 256 KiB buffers per transfer, payload buffers alone can occupy 200 MiB. Add parser state, expanded output, transport buffers and queued retries. Reserve before decoding.
- Estimate edge egress as active clients times average delivered bitrate. At 10,000 clients and 3 Mbit/s, that is 30 Gbit/s before overhead. A 95% byte hit ratio implies about 1.5 Gbit/s from origin in steady state. Test a cold cache and synchronized reconnects.
- Slow the producer when downstream buffers fill. Coalesce replaceable snapshots. For durable changes, pause or disconnect and resume from a known checkpoint. Bound reordering when parallel chunks finish out of order.
- For continuous ingestion, define clock and ordering rules, live retention, failover and discontinuity recovery. Check a stalled reader, interrupted producer and expired cursor. Measure first useful result, throughput, peak memory and cancellation latency.

See [execution](execution.md) and [message delivery](messaging.md). Use `meca:backend` with `references/object-transfer.md` or `meca:frontend` with `references/stream-consumption.md`.
