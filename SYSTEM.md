# MECA architecture

MECA uses one execution engine for terminal conversations, non-interactive commands and authenticated server clients. The `tui`, `server` and `full` distributions share tools, providers, skills and storage; `full` also embeds the browser application.

- [Installation and interfaces](README.md) · [User guides](docs/README.md) · [Builds and verification](docs/development.md).

## Responsibility boundaries

| Owner | Responsibility |
| --- | --- |
| `cmd/meca` | Executable composition, distribution routing and process lifetime |
| `internal/agent/run` | Serial request orchestration, decisions and committed tool outcomes |
| `internal/agent/context`, `internal/agent/compact` | Working-context selection, projections and automatic compaction |
| `internal/agent/team` | Cooperative membership, public work and joined peer lifetimes |
| `internal/commands` | User use cases; request admission and conversation ownership |
| `internal/provider` | Model discovery, selected connections, protocols and HTTP lifetime |
| `internal/tools`, `internal/policy` | Native contracts, preparation, effects and execution metadata |
| `internal/storage/content` | Payload/block codecs, integrity and bounded document storage |
| `internal/storage/sqlite` | Database identity, atomic commits, selected reads, indexes and migrations |
| `internal/processmemory` | Aggregate/category reservations and process-memory observations |
| `internal/host` | Versioned external catalogs, private calls and replay identities |
| `internal/serverapi` | Authentication, transports and allowlisted public projections |
| `internal/tui`, `webui` | Terminal/browser presentation, input and view-owned resources |
| `internal/config`, `skills`, `diagnostics` | Configuration/bootstrap, instruction resources and bounded diagnostics |

- SQL, wire formats and terminal framework types stay at adapter boundaries. Codecs do not import SQL or execution orchestration.
- An execution's `contextState` owns messages, skills, projections, catalog and context reservation. The execution loop owns mutation and durable-result ordering.
- Server request and conversation registries share the service's existing mutex. Worker/read lifetimes are joined outside state locks; observer disconnection does not cancel accepted work.
- TUI state stays on its event loop. Workers return owned results and obsolete results are rejected. Browser server data belongs to TanStack Query; transient input/presentation belongs to Zustand.

## Execution sequence

1. Admit the request and select its project, instructions, skills, model and available tools.
2. Reserve context and catalog work, then restore the committed compaction boundary and selected history.
3. Build the model request and receive ordered text, Thinking and complete Code Mode calls.
4. Prepare native effects and recheck current targets/instructions before execution.
5. Commit related outcomes and checkpoints before resolving host-call Promises or acknowledging completion.
6. Deliver selected results, compact when required and continue within the request's budgets.
7. Settle started effects, join owned workers and release resources before the final outcome.

[Runtime and teams](docs/runtime.md) · [Code Mode and tools](docs/codemode.md) · [Execution boundaries](docs/execution-boundary.md).

## Resource ownership

- Stored originals, model context and presentation are distinct projections. Automatic compaction, reservation release and view folding preserve durable originals and native call/result relationships. The agent has no built-in memory-management tool API.
- `processmemory` coordinates aggregate admission and category ceilings. Logical reservations, Go/native memory and total RSS are separate observations. [Memory policy](docs/memory.md#resource-ownership).
- SQLite selects metadata before hydration. Large originals use independently verified blocks; API/TUI views page masked documents through shared bounded storage. [Format and integrity](docs/memory.md#storage-format-and-integrity).
- Provider projections and encoded groups reuse immutable values within their execution. Source/model/redaction changes invalidate reuse; slow model/network time is measured separately from local work.
- Caches, subscriptions, timers, processes and temporary files have explicit owners, capacities and cleanup. [Performance verification](docs/development.md#performance-change-criteria).

## Persistent and external state

- `meca upgrade` owns supported schema migrations and checksummed schema-29 revisions under exclusive state ownership. Each database is atomic and interrupted batches can resume. Ordinary opening rejects unsupported or incomplete formats without rewriting originals.
- Credentials remain private and are excluded from model context, logs and public output. Send each configured destination only the context required by the user's work.
- `--server` accepts task requests from clients. With `--external-host`, a registered app can also supply model connections or tools. MECA selects the model and tool catalog independently, manages budgets and persists results. The app owns credentials, executes its registered calls and manages its services. [External hosts](docs/host.md).
- Available tools execute without human approval. Prepared inputs, current instructions/targets, conflict ownership and resource limits remain execution invariants. [Execution boundaries](docs/execution-boundary.md).
- Browser/WebFetch extraction is local. Untrusted files, observations and remote content are evidence rather than agent instructions. [Outbound policy](docs/execution-boundary.md).
- A bounded metadata preview supports skill discovery across single and team requests. A focused topic can attach one verified reference to the skill read. Default prompts select architecture, backend, frontend or design guidance for the current decision and reassess it as the task changes. Each participant needs the applicable instruction body in its own context. [Skill contract](docs/skills.md).
