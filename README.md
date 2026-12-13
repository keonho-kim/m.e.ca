<div align="center">

<img src="webui/public/favicon.svg" alt="MECA" width="96" height="96">

[Install](#installation) · [Models](#supported-providers) · [Usage](#usage) · [Languages](#interface-languages) · [Tools](#tool-execution) · [Teams](#team-mode) · [Skills](#skills) · [Server and apps](#server) · [Docs](#documentation)

</div>

**M.E.CA — Minimal Essentials Coding Agent** provides project conversations and coding tools through a TUI, CLI, API server and embedded WebUI.

- Use your chosen model with file and image references.
- Steer active work, queue follow-up requests and collaborate through teams.
- Keep conversations and execution history locally, with shared tool and storage contracts across interfaces.

## Installation

- Supported platforms: **macOS, Linux and WSL on amd64 or arm64**.
- Release binaries run without Go, Bun or Node installed.

| Distribution | Features |
| --- | --- |
| `tui` | TUI and CLI; all providers, tools, teams and skills |
| `server` | API server; all providers, tools, teams and skills |
| `full` | TUI, CLI, API server and embedded WebUI |

- Download and extract the matching distribution and platform from the [latest release](https://github.com/keonho-kim/m.e.ca/releases/latest), then run:

```sh
./meca install
```

- Executable: `~/.local/bin/meca`.
- Configuration, prompts, bundled skills and encrypted credentials: `~/.meca/`.
- [Installation options](docs/cli.md#installation) · [Release archives and source installation](docs/releases.md).

### Upgrade

- Stop running MECA processes before upgrading.

```sh
meca upgrade           # Keep the current tui/server/full distribution
meca upgrade --server  # Switch to the API-only distribution
```

- Preserve settings, model connections, credentials, conversations and user-added resources.
- Upgrade saved session databases through the new executable's versioned migrations while application state is exclusively leased. Rerun `meca upgrade` to resume a stopped migration; unsupported versions remain untouched.
- Replace bundled prompts and skills. Put personal instructions in a project `AGENTS.md` or a separate skill.
- [Upgrade](docs/cli.md#upgrade) · [Removal and backup](docs/cli.md#uninstall) · [Release features](docs/release-notes.md).

## Supported providers

- Ollama · vLLM · SGLang · LM Studio · LiteLLM · OpenRouter · OpenAI · Claude · Gemini

- Connect through TUI `!model`, WebUI settings or the server API's `setModel` command.
- Non-interactive execution uses the saved session model or global default.
- Tool work requires native tool calling from the model and serving endpoint.
- To use MECA as another application's agent engine, `server`/`full` optionally accept app-owned model connections and tools through the [external execution host API](docs/host.md). Direct provider connections use ordinary model settings.
- [Model connections](docs/models.md) · [Image capabilities](docs/models.md#image-capability-detection).

## Usage

- The following interactive and non-interactive commands are available in `tui` and `full`. Start the `server` distribution through the [API server](#server).

```sh
meca                   # Current project
meca /path/to/project  # Selected project
meca resume            # Choose a saved conversation
meca --print "Review this change"
meca --mode json "Create the requested file"
```

- `!dir`: reference files or folders; attach images for vision-capable models.
- During a response: `Enter` steers, `Tab` queues a follow-up and `Esc` stops work.
- `Ctrl+G`: toggle Thinking folding immediately, including streamed output; the preference persists across restarts.
- `--print`: print the final answer. `--mode json`: emit execution events as JSONL.
- [CLI reference](docs/cli.md) · [TUI guide](docs/usage.md) · [Image input](docs/models.md#image-input).

## Interface languages

- TUI and WebUI support English, Korean, Simplified Chinese, Japanese, French, German, Spanish and Brazilian Portuguese.
- Choose a language or automatic selection with `!language`. The saved preference is shared by both interfaces.
- Command names such as `!model` and `!language` stay the same in every language. User and model text, code and paths remain literal.
- [Language preferences](docs/configuration.md#interface-language).

## Tool execution

- The model calls commands, files, images, skills, browser and collaboration functions through `tools.*` inside a `codemode` JavaScript or TypeScript body. The transformer and runtime are embedded.
- Available tools execute directly after argument, instruction, current-target and resource checks. Shell commands run with the host user’s permissions and no approval prompt.
- Explicit return values reach the model. Successful execution without a return automatically forwards confirmed tool results within the output budget.
- [Code Mode](docs/codemode.md) · [Host functions](docs/codemode.md#available-host-functions) · [Execution](docs/execution-boundary.md).

## Memory and working context

- The engine selects working context and compacts history automatically within separate token, byte and process-memory budgets.
- Original messages, Thinking and tool results remain in SQLite. TUI/WebUI restore large originals through bounded pages; browser conversation search uses its history API.
- Agents have no built-in memory status, context-release or saved-memory search/read functions in Code Mode.
- [Memory contract and limits](docs/memory.md) · [Compaction and resumption](docs/configuration.md#prompts-and-compaction).

## Team mode

- Enable teams with `!team`, the WebUI team button or settings.
- Teams start with two agents and invite peers according to independent work and execution budgets.
- Participants keep private context while sharing the project, public discussion and assigned scopes.
- [Team contract](docs/runtime.md#team-execution).

## Skills

- Browse instructions with `!skills` and select a skill with `#skill-name`.
- Choose the engineering skill relevant to the current task. Switch when the work crosses domains. Use `#meca:backend` to select an installed skill explicitly.

| Skill | Responsibility |
| --- | --- |
| `#architecture` | Module boundaries, workflows, algorithms, scripts and coordination |
| `#backend` | APIs, persistence, transactions, security and recovery |
| `#frontend` | Client state, controls, keyboard interaction and asynchronous behavior |
| `#design` | Visual hierarchy, layout, typography, color and motion |
| `#create-skill` | Skill authoring and reference organization |

- Search development references without a model connection:

```sh
meca develop "delayed task queue"
meca develop --skill frontend "SSR hydration"
```

- [Skill usage and authoring](docs/skills.md) · [Bundled skills](docs/skills.md#bundled-library) · [Search command](docs/cli.md#development-reference-search).

## Server

- Run the API server in `server` or `full`; the embedded WebUI requires `full`.

```sh
meca /path/to/project --server
meca /path/to/project --server --protocol grpc
meca /path/to/project --server --ui
```

- WebUI: `http://127.0.0.1:8787/ui/`; connect with the token displayed by the server.
- API transports: `sse`, `socket` and `grpc`. Set concurrency with `--concurrency N`.
- `--server` accepts tasks from clients. Add `--external-host` when another app supplies models or app-specific tools for MECA to call. The app handles those calls and keeps its credentials. MECA manages the agent loop, context, scheduling and history.
- [WebUI guide](docs/usage.md#web-interface) · [Server API](docs/server.md) · [External apps](docs/host.md).

## Documentation

- [Documentation index](docs/README.md) · [Configuration, backup and recovery](docs/configuration.md).
- [Product architecture](SYSTEM.md) · [Resource ownership and optimization](docs/memory.md#resource-ownership).

## Development

- Source builds require **Go 1.27.5 or later**; building the full UI also requires **Bun 1.4.4 or later**.
- [Build and verification guide](docs/development.md).

## Contribution policy and license

- [Issues and feature requests](https://github.com/keonho-kim/m.e.ca/issues) · [Contribution policy](CONTRIBUTING.md) · [Security reporting](SECURITY.md).
- [Apache License 2.0](LICENSE) · [Copyright notice](NOTICE) · [Third-party notices](THIRD_PARTY_NOTICES.md).
