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

- `--external-host` enables a private Bearer-authenticated channel in `server`/`full`. Direct-provider and app-owned model/tool choices can be combined explicitly.
- Stable app/model/catalog references support discovery, diagnostics, saved selections and WebUI configuration. Request context carries app instructions, selection revision and tool routing.
- Code Mode, approvals, compaction and durable history retain the engine's shared contracts. The app owns provider credentials, permissions, target-revision checks and service lifetimes.
- Ordered responses, reconnect cursors, duplicate detection and bounded queues support private execution traffic. Unavailable handlers never fall back to local effects; uncertain effects are not replayed.

[External execution hosts](https://github.com/keonho-kim/m.e.ca/blob/main/docs/host.md) · [Server API](https://github.com/keonho-kim/m.e.ca/blob/main/docs/server.md).

## Models and context

- Direct connections support Ollama, vLLM, SGLang, LM Studio, LiteLLM, OpenRouter, OpenAI, Claude and Gemini.
- Catalog and named-model discovery expose capabilities, context limits, Thinking controls, reasoning effort and vision support.
- Model context, stored originals and displayed output use separate budgets. Qualified Code Mode JSON representation preserves values and is adopted only after equivalence and token-reduction checks.
- Saved-memory tools retrieve earlier decisions and observations, expose current resource usage and durably release eligible completed results from later model input. Source originals and native call/result relationships remain available.

[Model connections](https://github.com/keonho-kim/m.e.ca/blob/main/docs/model-connections.md) · [Memory and working context](https://github.com/keonho-kim/m.e.ca/blob/main/docs/memory.md) · [Context and persistence](https://github.com/keonho-kim/m.e.ca/blob/main/docs/runtime.md).

## Conversations and tools

- Project conversations retain messages, Thinking, tool results, usage and restoration state locally.
- Code Mode executes JavaScript/TypeScript through embedded runtimes and checks each host call's arguments, approval and current target.
- Tools cover commands, files, images, skills, browser interaction and locally extracted web documents. Large originals remain available through bounded pages.
- Teams coordinate public work and assigned scopes while preserving private context. Steering and queued follow-ups use the same engine across interfaces.

[Runtime](https://github.com/keonho-kim/m.e.ca/blob/main/docs/runtime.md) · [Tools](https://github.com/keonho-kim/m.e.ca/blob/main/docs/tools.md) · [Teams](https://github.com/keonho-kim/m.e.ca/blob/main/docs/team.md).

## Presentation and language

- TUI and WebUI support English, Korean, Simplified Chinese, Japanese, French, German, Spanish and Brazilian Portuguese, with a shared saved language preference.
- The WebUI provides project/conversation navigation, saved-message search, revision-bound editing, references, image attachments, model settings and approvals.
- Live and saved conversations separate answers, Thinking, tools and completion statistics. Paged history, virtualized output and explicit scroll following support long sessions.
- The TUI can fold Thinking during streaming. Large Thinking and tool output prepare as needed while typing, scrolling and folding remain available.
- Drafts and unsaved edits survive supported connection recovery. Reconnect does not resubmit accepted work.

[WebUI guide](https://github.com/keonho-kim/m.e.ca/blob/main/docs/webui-design.md) · [TUI guide](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md).

## State and execution boundaries

- API keys use local encrypted storage. Approvals, protected-path checks and credential redaction apply at their owning execution boundaries.
- Accepted server work continues independently of task observers. Completion confirms durable history separately from delivery acknowledgements.
- Commands use host-user permissions. App services and browser permissions retain their separate owners.
- `meca upgrade` applies supported session migrations and pending schema revisions through the newly installed executable, including private Team databases and retries of a stopped batch.

[Configuration and recovery](https://github.com/keonho-kim/m.e.ca/blob/main/docs/configuration.md) · [Execution boundaries](https://github.com/keonho-kim/m.e.ca/blob/main/docs/execution-boundary.md) · [Documentation](https://github.com/keonho-kim/m.e.ca/blob/main/docs/README.md).
