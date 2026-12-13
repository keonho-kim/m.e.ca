# Event-driven architecture
<!-- keywords: event driven systems publish subscribe pub sub choreography orchestration CQRS event sourcing -->
<!-- uses: order processing notifications workflow integration -->

Choose a direct call when the requester needs an immediate decision from one owner. Publish a past-tense fact when independent consumers can act later. Mark which result is final before returning to the user.

- A command such as ReserveStock has one responsible handler and a defined success or failure. A fact such as OrderAccepted can have independent subscribers. Avoid encoding a required workflow as a chain of undocumented expectations.
- Use a work queue for competing workers handling a job. Use publish/subscribe for independent consumers. Use a retained log when ordered replay and independent checkpoints are required. Specify retention, partition ownership and lag recovery.
- Choreography fits independent reactions such as analytics and notification. An orchestrator fits deadlines, compensation or a visible multistep status. Persist the current step and the identity of each external effect.

For delivery guarantees, partitioning and retention, see [messaging](messaging.md).

## Trace publication to recovery

A video upload commits the asset revision and processing intent. A worker produces a rendition, then emits RenditionReady with event ID, asset revision, correlation ID and schema version. The publisher verifies the current revision and required assets before making the video playable. Search and recommendation consumers update independently. A stale completion cannot republish a removed video.

Define the ordering key, tolerated delay, duplicate behavior and who can replay each subscription. Isolate slow consumers. On recovery, rebuild projections into a separate generation and compare with the authority. Suppress irreversible effects during historical replay.

## Distinguish state ownership

CQRS separates read and write models when query shapes or consistency requirements justify the extra projection. Event sourcing makes retained events the authority. It requires versioned reconstruction, deletion and privacy rules, and a tested replay path. Ordinary event delivery can keep current records authoritative.

Review [event-driven tradeoffs](https://learn.microsoft.com/en-us/azure/architecture/guide/architecture-styles/event-driven). For durable publishing, inbox deduplication, gaps and compensation read `meca:backend` and `references/event-delivery.md`.
