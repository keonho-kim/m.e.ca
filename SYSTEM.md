# MECA product specification

MECA uses one coding engine across the TUI, non-interactive CLI, API server and embedded WebUI.

- [Documentation](docs/README.md) · [Development](docs/development.md) · [Server API](docs/server.md).

## Product and execution

- In `tui` and `full`, `meca` opens the current project and `meca <path>` opens a selected project. Saved conversations restore their project. Start the API in `server` or `full` with `meca [path] --server`.
- `meca develop` searches installed development references. The [CLI contract](docs/cli.md) owns local commands, non-interactive execution and installation management.
- `tui` includes TUI and conversation CLI; `server` includes the API; `full` includes all interfaces. Providers, tools, teams, skills and storage formats are shared.
- The `server` build excludes TUI, clipboard input, desktop folder selection, WebUI assets, cookie authentication and UI-only routes. Shared API authentication, image handling and browser tools remain available. All distributions provide installation, removal, upgrades, help and development search.
- Target platforms are macOS and Linux; WSL uses Linux archives. See [source builds](docs/development.md#source-builds).
- Conversations and settings stay local. Model requests use a direct provider adapter or an explicitly selected external execution host; host programs have their own network execution boundary.

## Conversation and tool execution

- System instructions derive intent, scope, evidence, response depth and completion criteria from the current request and conversation. Topics and phrases do not select fixed modes. Suggestions, skill reads and tool errors do not expand authorization.
- Execution follows these steps:
  1. Prepare system instructions, project instructions and retained history. Code Mode describes available functions and arguments.
  2. The model answers or selects necessary computation, observation and changes. Its single execution tool is `codemode`; the embedded runner validates and executes JS/TS bodies and their `tools.*` calls. Ordinary response text is never executed as commands.
  3. Every host call checks policy, approval, current target and revision at execution. The script itself has no separate approval.
  4. Persist results, partial effects and usage; return explicit values, bounded fallback output, required instructions and images to the model.
- Each code call owns an isolated execution context and cleanup. Independent results reach JavaScript after persistence; follow-up calls still undergo conflict checks against active work.
- TypeScript transformation and JavaScript execution are embedded. Interrupted code is not replayed automatically. See [Code Mode](docs/codemode.md).
- `undefined` differs from explicit `null`. Successful calls without a return forward confirmed, redacted results from the same call in `fallback.outputs`, up to 512KiB of encoded JSON. Oversized results receive UTF-8 excerpts and truncation markers. No operation is repeated, local values are not reconstructed, and explicit returns receive no fallback additions.
- File and shell tools share approval policy. Confirmed calls remain linked to actual results. Cancellation preserves observed effects; uncertain outcomes require inspection before another action. See [runtime](docs/runtime.md) and [tools](docs/tools.md).
- `internal/tools/browser` owns browser observation, manipulation and web retrieval. Registration follows host availability; dedicated sessions collect observations within the request. See [browser integration](docs/tools.md#browser-integration).

## Request state and context

- Request execution owns context, compaction, encoding and tool lifetimes. Compaction preserves source history, current instructions and native call/result relationships. Answer delivery and implementation correctness remain distinct.
- Saved memory, active model context, compaction summaries and presentation are separate projections with distinct owners and budgets. The model can retrieve historical evidence and release eligible completed results; the engine preserves originals, native call/result pairs and durable release ordering. [Memory contract](docs/memory.md).
- Saved session databases use explicit versioned migrations and recorded schema-29 revisions. `meca upgrade` runs supported steps from the newly installed executable under exclusive state ownership and resumes incomplete batches when rerun. Ordinary session open rejects unsupported or incomplete versions without changing originals.
- Completed Code Mode JSON may receive lossless whitespace/escape normalization after redaction. An independent JSON comparison verifies values, types, order and numeric notation; a qualified model adopts the candidate only when its measured body-token reduction meets the selection threshold. Storage, JavaScript and approval use originals. Unsupported input, insufficient budgets and measurement failures pass originals through. See [selection](docs/model-connections.md#lossless-model-representation) and [ownership](docs/optimization-strategies.md#lossless-model-representation).
- Steering applies at safe boundaries. Queued follow-ups become separate requests. Inspect already-started effects before deciding the next operation; resume interrupted conversations from persisted state.
- Team participants share projects, public discussion and assigned scopes while retaining private context and Thinking. Preserve user instructions, approvals and shared-work ordering. See [teams](docs/team.md).
- Final-answer publication and request termination are separate boundaries. The last participant may publish while a departing peer is still cleaning up. Termination joins all participants; cleanup failures retain the published answer and report failure.
- Skills preserve source identity and revision. `!skills`, `#skill-name` and host reads expose instructions; the bundled development skill owns references and validation guidance for the requested scope. See [skills](docs/skills.md) and [bundled content](docs/builtin-skills.md).

## Presentation and input

- The TUI event loop owns input, focus and terminal state. The browser owns drafts, queued requests, selection and presentation. Neither replaces execution state or durable history.
- Responses, Thinking, tools, persistent notices and completion statistics remain distinct. Statistics contain observed tokens, cost and TPS; durable completion must be confirmed before live output becomes history.
- Input acceptance, model context and presentation use separate budgets. Page or virtualize large bodies while preserving access to originals.
- TUI and WebUI share eight interface languages. Localize presentation copy and measurements while keeping command syntax, identifiers and stored originals unchanged. [Language preferences](docs/configuration.md#interface-language).
- Preserve keyboard and IME input, focus, wrapping, reduced motion and unsaved edits. [TUI](docs/usage.md) and [WebUI](docs/webui-design.md) have separate interaction contracts.

## Providers and images

- Direct-provider adapters own discovery, connection, request conversion and stream decoding. Capabilities come from metadata, diagnostics and actual errors rather than model names. See [connections](docs/model-connections.md).
- Images are immutable snapshots distinct from text. Send them only to confirmed vision-capable models; keep thumbnail and model-source lifetimes separate. TUI clipboard and browser attachment input are separate adapters. See [formats and limits](docs/images.md).

## Execution, storage and security

- A project is a default working location, not an OS sandbox. Commands run as the host user. Approval, protected paths, source checks and cancellation do not replace isolation. See [execution boundaries](docs/execution-boundary.md).
- Storage owners commit related results and checkpoints consistently. Uncertain persistence is not success. Unsupported formats are rejected with source data preserved.
- API keys are encrypted with AES-256-GCM in `~/.meca/credentials.db`; immutable versioned keys reside in `credential-keys/keys.db`.
- Installation verifies atomic key creation, persistence and lookup through the real adapter. Directories use 0700 and the key database uses 0600. Full access to the state directory permits decryption.
- Secrets are excluded from logs, model context and public events. The [configuration guide](docs/configuration.md) owns backup, recovery, upgrade and removal contracts.

### Network use and data transfer

- Allow connections required to read requested public URLs. Send only the information each destination needs.
- WebFetch extracts and pages source content locally. Exclude retrieval proxies, telemetry and unrelated cookies, credentials, local files or conversations.
- Send the selected model only the body and context needed for its decision. See [WebFetch](docs/tools.md#web-document-retrieval).

## Server and WebUI

- In `server`/`full`, `--external-host` enables a private app execution channel. The app owns provider credentials, model protocol conversion, external tools, browser permissions and service handles. MECA owns agent decisions, Code Mode, approvals, compaction and durable history.
- External model and tool routing are independent. Stable app/model/version references persist; calls and preparation tickets use bounded process memory. Private host traffic is independent of task observers. [Host contract](docs/host.md).
- The server owns accepted request lifetimes. Disconnecting an observer does not cancel work; cancellation is explicit. Workspace, session and task IDs define scope; admission keys prevent duplicate effects.
- One Protobuf contract supplies HTTP JSON, SSE, WebSocket and RPC APIs. The embedded UI uses same-origin cookies and a dedicated observer connection. Authentication and reconnection lifetimes remain separate from execution. See [server API](docs/server.md) and [WebUI integration](docs/webui-api.md).
- The frontend is embedded static content in `full`. Browsers own unsent input and edit drafts; the server owns files, models, conversations and execution.
- Authentication expiry, page restoration and asset failures preserve accepted work without automatic resubmission.

## Architecture

- `cmd/meca` owns composition and shutdown; feature packages own domain policy and resources. Central diagnostics own error and logging contracts.
- Caches, spools, subscriptions, timers and processes have limits and cleanup paths.
- Source, generated bindings, notices and bundled skills define the distribution inputs. Build and verification procedures belong to the [development guide](docs/development.md).
