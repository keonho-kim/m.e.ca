# Release features

MECA provides project conversations and coding tools through TUI, CLI, authenticated APIs and an embedded WebUI. In `server` and `full`, trusted external apps can supply model calls and tools through the same engine. Release archives cover macOS/Linux on amd64 and arm64; WSL uses Linux archives.

## Interfaces and distribution

| Distribution | Included interfaces |
| --- | --- |
| `tui` | Interactive terminal and non-interactive conversation CLI |
| `server` | HTTP JSON, SSE, WebSocket and RPC APIs |
| `full` | TUI, CLI, APIs and embedded WebUI |

All distributions share providers, tools, teams, skills and storage formats. Release binaries run without Go, Bun or Node installed. Upgrades preserve settings, credentials and conversations while refreshing bundled prompts and skills.

[Installation and upgrades](https://github.com/keonho-kim/m.e.ca/blob/main/docs/releases.md) · [CLI](https://github.com/keonho-kim/m.e.ca/blob/main/docs/cli.md).

## External app execution

- `--server` lets clients submit tasks. Add `--external-host` to let a trusted app handle model calls or supply its own tools through the Bearer-authenticated `meca.host.v2` protocol.
- Select an app model through the API or WebUI. A client can request an app tool catalog independently for each task, including tasks that use a direct provider.
- Code Mode, compaction and durable history retain the engine's shared contracts. The app owns provider credentials, permissions, target-revision checks and service lifetimes.
- Ordered responses, reconnect cursors, duplicate detection and bounded queues support private execution traffic. Unavailable handlers never fall back to local effects; uncertain effects are not replayed.

[External execution hosts](https://github.com/keonho-kim/m.e.ca/blob/main/docs/host.md) · [Server API](https://github.com/keonho-kim/m.e.ca/blob/main/docs/server.md).

## Models and context

- Direct connections support Ollama, vLLM, SGLang, LM Studio, LiteLLM, OpenRouter, OpenAI, Claude and Gemini.
- Catalog and named-model discovery expose capabilities, context limits, Thinking controls, reasoning effort and vision support.
- Model context, stored originals and displayed output use separate budgets. Qualified Code Mode JSON representation preserves values and is adopted only after equivalence and token-reduction checks.

[Model connections](https://github.com/keonho-kim/m.e.ca/blob/main/docs/models.md) · [Memory and working context](https://github.com/keonho-kim/m.e.ca/blob/main/docs/memory.md) · [Context and persistence](https://github.com/keonho-kim/m.e.ca/blob/main/docs/runtime.md).

## Conversations and tools

- Project conversations retain messages, Thinking, tool results, usage and restoration state locally.
- Code Mode executes JavaScript/TypeScript through embedded runtimes and checks each host call's arguments and current target.
- Tools cover commands, files, images, skills, browser interaction and locally extracted web documents. Large originals remain available through bounded pages.
- Teams coordinate public work and assigned scopes while preserving private context. Steering and queued follow-ups use the same engine across interfaces.

[Runtime](https://github.com/keonho-kim/m.e.ca/blob/main/docs/runtime.md) · [Tools](https://github.com/keonho-kim/m.e.ca/blob/main/docs/codemode.md#host-functions) · [Teams](https://github.com/keonho-kim/m.e.ca/blob/main/docs/runtime.md#team-execution).

## Presentation and language

- TUI and WebUI support English, Korean, Simplified Chinese, Japanese, French, German, Spanish and Brazilian Portuguese, with a shared saved language preference.
- The WebUI provides project/conversation navigation, saved-message search, revision-bound editing, references, image attachments, model and team settings.
- Type `!` for command suggestions or `#` for skills. Open **Commands and skills** from the attachment menu or with Ctrl/Cmd+K. Commands run through the shared parser; skill selections preserve the current draft.
- Folder navigation and file moves share a keyboard-accessible tree with up to 50 visible child folders. Fresh directory pages are shared with the file list, and revision checks protect navigation and mutations.
- Image removal controls support hover, keyboard focus and touch. Successful file saves show a brief confirmation; tool execution details use labeled metadata.
- Live and saved conversations separate answers, Thinking, tools and completion statistics. Paged history, virtualized output and explicit scroll following support long sessions.
- The TUI can fold Thinking during streaming. Large Thinking and tool output prepare as needed while typing, scrolling and folding remain available.
- Drafts and unsaved edits survive supported connection recovery. Reconnect does not resubmit accepted work.
- Authenticated startup prepares workspace code and capabilities concurrently. React, Astryx and TanStack use separate startup chunks, while optional views and rich readers load on demand. Streaming reuses stable row positions, and large-document input uses verified incremental UTF-8 accounting.
- The WebUI uses Astryx Core, Neutral and CLI 0.7.23 with refreshed pinned browser dependencies. An optional bundle analysis command checks minified JavaScript chunks and compressed delivery sizes.

[WebUI guide](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md#web-interface) · [TUI guide](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md).

## State and execution boundaries

- API keys use local encrypted storage. Credential redaction, input validation and current-target checks apply at their owning execution boundaries.
- Accepted server work continues independently of task observers. Completion confirms durable history separately from delivery acknowledgements.
- Tools execute without a human approval step. Shell commands run with the host user’s permissions. App services and browser access retain their own controls.
- `meca upgrade` applies supported session migrations and pending schema revisions through the newly installed executable, including private Team databases and retries of a stopped batch.

[Configuration and recovery](https://github.com/keonho-kim/m.e.ca/blob/main/docs/configuration.md) · [Execution boundaries](https://github.com/keonho-kim/m.e.ca/blob/main/docs/execution-boundary.md) · [Documentation](https://github.com/keonho-kim/m.e.ca/blob/main/docs/README.md).

## Development and verification

- Go and browser tests focus on observable behavior, data integrity, cancellation, ordering and resource ownership. Browser scenarios are grouped by access, appearance, chat, composer, files, settings, teams, tools and workspace behavior.
- `sh scripts/test/check.sh` selects shared Go checks or an individual feature. Browser fixtures install bundled skills only when the scenario requires them; every case retains its own server and private state.
- CI shares documentation and runner checks, reuses embedded UI builds for units and host replay, and checks distribution boundaries, concurrency, migrations, keyboard interaction and resource release. Required Chromium scenarios verify release behavior.
- Standalone microbenchmarks, visual styling assertions, frame sampling, global heap thresholds, DOM counts and automated accessibility scoring are removed from the test suites. The PGO engine workload remains available for profile generation.
- Ordinary TypeScript compilation checks application and browser-test types. Dedicated type-test and browser performance suites are removed. Bundle budgets remain an optional analysis command.

[Development and test commands](https://github.com/keonho-kim/m.e.ca/blob/main/docs/development.md#change-verification).
