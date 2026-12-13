# MECA architecture

The terminal, CLI and server share one execution engine. A project defines the working directory and project instructions. A session holds the conversation, model selection and saved results.

## Execution sequence

1. Admit the request and select its project, instructions, skills, model and available tools.
2. Reserve context and catalog work, then restore the committed compaction boundary and selected history.
3. Build the model request and receive ordered text, Thinking and complete Code Mode calls.
4. Prepare native effects and recheck current targets/instructions before execution.
5. Commit related outcomes and checkpoints before resolving host-call Promises or acknowledging completion.
6. Deliver selected results, compact when required and continue within the request's budgets.
7. Settle started effects, join owned workers and release resources before the final outcome.

## Team execution

Team mode starts with two agents. Each has private context and shares project files, public discussion and work assignments. Participants coordinate overlapping edits. Commands with unknown effects can require exclusive access to the workspace. Team members share the request budget.

## Resource ownership

MECA selects history for each model call and compacts it when space is needed. SQLite preserves original messages and tool results. Views can fold content and read large originals in pages without changing the conversation.

The context window includes input and output. A separate budget limits simultaneous memory reservations. It does not cap operating-system RSS or the memory used by a model server or Chromium. [Configuration](docs/configuration.md#resource-limits)

The process owns the browser engine. Read-only HTML rendering uses fresh browser contexts. Interactive sessions keep separate profiles. Each workspace owns its MCP connections and checks registration revisions before execution.

## Persistent and external state

Conversation data and credentials live under `~/.meca`. Stop running processes before backup or upgrade. [Storage and recovery](docs/configuration.md#api-key-encryption-and-recovery)

Server tasks continue when an observer disconnects. An external host can provide a model, tools or both. MECA manages scheduling, context and history. [Server](docs/server.md) · [Host integration](docs/host.md)

## Responsibility boundaries

| Owner | Responsibility |
| --- | --- |
| `cmd/meca` | Executable composition, distribution routing and process lifetime |
| `internal/agent/run` | Serial request orchestration, decisions and committed tool outcomes |
| `internal/agent/context`, `internal/agent/compact` | Working-context selection, projections and automatic compaction |
| `internal/agent/team` | Cooperative membership, public work and joined peer lifetimes |
| `internal/commands` | User commands, request admission and conversation ownership |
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
