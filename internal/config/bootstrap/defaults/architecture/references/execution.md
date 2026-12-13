# Execution models and backpressure
<!-- keywords: actor pipeline workers event loop concurrency memory -->
<!-- uses: batch processing ingestion job queues concurrency -->

Choose how work advances from the ordering requirement. Identify the owner of every queue, mutable state transition and shutdown signal.

| Requirement | Start with | Failure to exercise |
| --- | --- | --- |
| Ordered state changes per session | Event loop or actor with a bounded mailbox | Slow I/O blocks other events or a hot key starves peers |
| Independent CPU jobs | Fixed worker pool with admission by job size | One oversized job consumes all available memory |
| Distinct read, transform and write rates | Pipeline with bounded channels between stages | A stopped downstream reader leaves upstream producers blocked |
| One short operation | Direct call with a deadline | Cancellation after an external effect |

For durable consumer offsets, acknowledgments, checkpoints and rebalancing, use `meca:backend` with `references/message-processing.md`. For queue and subscription semantics, see [messaging](messaging.md).

## Budget a pipeline

Estimate live bytes from queued payloads, active inputs and outputs, reorder buffers and retained shared storage. With 8 queued documents and 4 workers each holding one input and one output at 2 MiB each, payloads alone can reach 32 MiB. Count expanded sizes and buffers separately. A count limit cannot bound variable-sized jobs.

- Reserve capacity before decoding. For unknown size, stream bounded chunks or reject early. Return capacity on cancellation, failure and delivery.
- Slow the producer or reject work when full. Coalesce replaceable progress updates. Preserve commits and errors. If ordered output is required, bound how far faster jobs can run ahead of a stalled first job.
- Stop admission, signal producers and workers, unblock both sends and receives, then drain or record unfinished work. Join workers before closing shared resources.

Test a slow consumer followed by cancellation. Check that queue depth stabilizes, retained buffers fall after release and no worker can publish to a closed owner. Use [algorithm choices](algorithms.md) for the local data structures.
