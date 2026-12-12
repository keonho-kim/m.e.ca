# Context, persistence and process memory

The engine selects working context, compacts history and enforces resource budgets automatically. Original messages and execution records remain in SQLite; models receive the selected context and current tool results.

- [Runtime](runtime.md#context-compaction-and-resumption) · [Compaction settings](configuration.md#prompts-and-compaction) · [Storage maintenance](configuration.md#session-storage-and-restoration).

## State and ownership

| State | Owner and lifetime |
| --- | --- |
| Original messages, tool results and observations | Session SQLite database; retained after compaction and view closure |
| Working context | One execution's selected messages, required instructions and immutable projections |
| Compaction summary | Persisted summary with a committed source boundary; combined with newer original history |
| Context/reply/payload reservations | Process-owned budgets with execution/read-owned release |
| Original presentation | API/TUI view-owned masked pages and bounded temporary storage |

The engine manages context for direct providers and [app-provided models](models.md#external-app-models). The built-in [Code Mode catalog](codemode.md#available-host-functions) has no functions for querying memory budgets, releasing context or searching stored history.

Users can run `!compact` on an idle conversation. WebUI searches saved messages and Thinking through [`searchHistory`](server.md#common-commands). Both operations are separate from agent tool calls.

## Request sequence

1. Restore the committed compaction boundary and selected original messages.
2. Reserve capacity before context hydration, catalog construction and request projection.
3. Preserve required instructions and native call/result groups when selecting model input.
4. Check context/output budgets at each model boundary; compact when required.
5. Commit the new summary and its source boundary before replacing the active projection.
6. Release execution/read reservations and temporary projections on completion, failure and cancellation.

Compaction consumes model-call and time budgets. Context bytes, model tokens, logical reservations and resident memory are separate observations.

## Large records and small-RAM operation

- Keep accepted originals independent of display and model-context limits. A folded or paged view preserves the complete record.
- Select metadata and requested fields before restoring payload bodies. Preserve source identity, JSON semantics, Unicode boundaries and integrity failures.
- Large independent originals use indexed blocks. Selected ranges verify only their metadata and touched blocks; complete views stream and verify the whole source before publication.
- Composed payloads preserve same-database reference provenance and verify the complete parent and its leaves while streaming.
- Accepted writes still prepare complete journal records. Indexed reads and streaming migrations do not turn record serialization into a fully streamed write.

## Storage format and integrity

SQLite owns payload identity, references, transactions and database maintenance. `storage/content` owns codecs, checksums and block positions.

- Small originals use independent raw/compressed payloads. Independent originals of at least 1MiB use codec 6 with a checksummed index and blocks of at most 64KiB; composed JSON references same-database leaves.
- Full restoration verifies the complete source. Selective reads reserve before body allocation and verify every selected block. Temporary decoded-block reuse belongs to one read and retains at most two blocks.
- Independent verification adds rows, metadata and checksum work. First writes and complete-source views retain that work; selected passages avoid decoding unrelated blocks.
- Schema 29 has checksummed revisions. `meca upgrade` streams supported older large payloads into blocks and removes retired context-release projections. Original identities and accepted values remain unchanged; failure rolls back the database and a later upgrade resumes the batch.
- Ordinary opening requires the current schema and revisions. It never converts or recreates unsupported originals.
- API/TUI original views share masked document storage: at most 64KiB in memory per document, then independently compressed blocks in anonymous private temporary files. Compressed storage is bounded; unavailable storage retains a streaming-page fallback.
- The API retains up to four independently keyed documents. TUI owns one selected document and releases it on folding, view changes, replacement or shutdown. Redaction changes invalidate derived documents.

## Resource ownership

One process reservation budget coordinates context, replies, JavaScript, decoding and payload work. The default is **512MiB**, with one eighth excluded from ordinary working allocations so payload reads and completion writes have headroom.

```sh
MECA_MEMORY_BUDGET_MIB=1024 meca
```

- Set the variable before startup; accepted values are 128 through 1048576 MiB. Increasing it raises aggregate capacity while category ceilings remain active.
- Retained context/reply growth and aggregate exhaustion fail immediately. Category admission remains cancellable. Success, failure and cancellation return capacity exactly once.
- Generated tool catalogs are counted and reserved before construction, including capability-driven refreshes.

| Category | Additional ceiling | Owner |
| --- | ---: | --- |
| Retained/projected context | 1GiB | `processmemory.ContextLease` |
| Growing replies | 256MiB | `processmemory.ReplyLease` |
| Payload reads/transformations | 512MiB | Payload leases and admission |
| Image/decode work | 768MiB | Decode admission |
| Embedded JS heaps | 256MiB aggregate; 64MiB per execution | Code admission |

Reservations are allocated on demand and do not preallocate memory or impose a total RSS quota. Go/native allocator retention, transport buffers and external model/browser processes require separate observation. [Input and transport limits](configuration.md#body-limits) remain independent.

## Team scope

- Each participant owns private working context, compaction state and original records. Public evidence resolves through shared-room provenance.
- Participants share process reservation budgets and can contend on a shared database connection or declared workspace targets.
- [Team budgets](runtime.md#team-resource-management) · [Verification](development.md#memory-and-storage-verification).
