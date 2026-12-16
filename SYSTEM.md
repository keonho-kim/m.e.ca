# MECA architecture

The terminal, one-shot CLI and server share an execution engine. A project defines the working directory and instructions. A session owns the conversation, execution mode and model selection. A request owns one run, including its model calls, tool effects and cancellation.

[Using MECA](docs/usage.md) · [Server API](docs/server.md) · [Development](docs/development.md)

## Execution sequence

1. Admit the request and select its project, instructions, skills, model and available tools.
2. Reserve context and catalog work, then restore the committed compaction boundary and selected history.
3. Build the model request and receive ordered text, Thinking and complete Code Mode calls.
4. Prepare native effects and recheck current targets/instructions before execution.
5. Commit related outcomes and checkpoints before resolving host-call Promises or acknowledging completion.
6. Deliver selected results, compact when required and continue within the request's budgets.
7. Settle started effects, join owned workers and release resources before the final outcome.

## Team execution

A Team request starts two agents with private contexts. Participants can invite more agents, publish work assignments and exchange messages. File reservations coordinate overlapping changes. Commands with unknown effects can require exclusive workspace access. Members share the request budget.

## Swarm execution

The parent uses skill readers and [delegation](docs/codemode.md#swarm-delegation) to coordinate private Single and Team sessions. Each child has its own journal, generation identity and workspace lease. Team children also coordinate file reservations among their members.

- The parent and children share the model-call allowance and cancellation lifetime. A single server task owns the request. The batch scheduler controls [child concurrency](docs/usage.md#swarm-mode).
- A dependent assignment receives the completed prerequisite's report. The parent receives bounded, redacted reports in input order.
- The same parent can continue a child in its original mode. Accounting replaces that child's recorded totals on completion to avoid counting earlier work twice.

## Resource ownership

MECA selects history for each model call and compacts it when space is needed. SQLite preserves original messages and tool results. When input pressure triggers compaction, the engine can replace earlier identical large tool observations with a notice while preserving the latest full result. Views can fold content and read large originals in pages without changing the conversation.

The context window includes input and output. A separate budget limits simultaneous memory reservations. It does not cap operating-system RSS or the memory used by a model server or Chromium. [Configuration](docs/configuration.md#resource-limits)

The process owns the browser engine. Read-only HTML rendering uses fresh browser contexts. Interactive sessions keep separate profiles. Each workspace owns its MCP connections and checks registration revisions before execution.

## Persistent and external state

Conversation data and credentials live under `~/.meca`. Stop running processes before backup or upgrade. [Storage and recovery](docs/configuration.md#api-key-encryption-and-recovery)

The [conversation picker](docs/usage.md#find-and-manage-saved-conversations) searches local session metadata. It uses a temporary SQLite FTS5 trigram index for eligible queries and literal matching for shorter queries or lists outside the index bounds. Message search within a conversation uses the server's `searchHistory` operation.

Server tasks continue when an observer disconnects. An external host can provide a model, tools or both. MECA manages scheduling, context and history. [Server](docs/server.md) · [Host integration](docs/host.md)

## Responsibility boundaries

| Owner | Responsibility |
| --- | --- |
| `cmd/meca` | Executable composition, distribution routing and process lifetime |
| `internal/agent/run` | Serial request orchestration, decisions and committed tool outcomes |
| `internal/agent/context`, `internal/agent/compact` | Working-context selection, projections and automatic compaction |
| `internal/agent/team` | Cooperative membership, public work and joined peer lifetimes |
| `internal/commands` | User commands, request admission and conversation ownership |
| `internal/commands/teamrequest` | Team runtime, Swarm scheduling, child sessions and reports |
| `internal/tools/workspacegate` | Workspace leases and conflict coordination |
| `internal/provider` | Model discovery, selected connections, protocols and HTTP lifetime |
| `internal/tools`, `internal/policy` | Native contracts, preparation, effects and execution metadata |
| `internal/storage/content` | Payload/block codecs, integrity and bounded document storage |
| `internal/storage/sqlite` | Database identity, atomic commits, selected reads, indexes and migrations |
| `internal/processmemory` | Aggregate/category reservations and process-memory observations |
| `internal/mcp` | Workspace-scoped MCP client, registration, credential references, interaction and connection lifetime |
| `internal/host` | Versioned external catalogs, private calls and replay identities |
| `internal/serverapi` | Authentication, transports and allowlisted public projections |
| `internal/tui`, `webui` | Terminal/browser presentation, input and view-owned resources |
| `internal/config`, `internal/skills`, `internal/diagnostics` | Configuration/bootstrap, instruction resources and bounded diagnostics |

[Development](docs/development.md) · [Tool execution](docs/codemode.md#execution-boundaries)
