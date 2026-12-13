<div align="center">

<img src="webui/public/favicon.svg" alt="MECA logo" width="96" height="96">

# M.E.CA

**Minimal Essentials Coding Agent**

Work on a codebase from your terminal, a script or a browser with a local or hosted model.

</div>

MECA gives a model access to a project so it can trace code, edit files, run tests and check the result. You can steer the agent while it works, queue a follow-up or resume the conversation later.

Conversations and tool results are stored on the machine running MECA. The selected model receives the context needed for the task. MECA compacts long conversations automatically and keeps the original records available for inspection.

## Quick start

### Installation

Download the [latest release](https://github.com/keonho-kim/m.e.ca/releases/latest) for macOS, Linux or WSL on amd64 or arm64. Choose `full` if you want to try both the terminal and the browser.

| Distribution | Terminal and CLI | Server API | Embedded WebUI |
| --- | :---: | :---: | :---: |
| `tui` | Yes | — | — |
| `server` | — | Yes | — |
| `full` | Yes | Yes | Yes |

Extract the archive and run `./meca install`. The installer puts the executable in `~/.local/bin` and stores settings in `~/.meca`. Release binaries run without Go, Bun or Node installed.

### Start a conversation

With `tui` or `full`, run `meca` in your repository or pass the project path.

```sh
meca /path/to/project
```

1. Enter `!model` to choose a provider and a model that supports native tool calls.
2. Ask a question about the project. Use `!dir` to point the agent at a file or folder.
3. Give the agent a concrete change and a way to verify it.

> Trace how this project validates incoming requests. Find a case where malformed input causes a server error, add a regression test and fix the handler. Run the relevant tests and summarize the changes.

**Tools can edit files and run commands without an approval prompt.** Use a trusted project and an account with appropriate permissions. The working directory does not isolate commands from the rest of the machine. [Execution boundaries](docs/codemode.md#execution-boundaries)

## Models

| Connection | Providers |
| --- | --- |
| Local or self-hosted endpoints | Ollama, LM Studio, vLLM, SGLang, LiteLLM |
| Hosted APIs | OpenRouter, OpenAI, Claude, Gemini |

For local inference, start the model server first. For a hosted API, enter the provider key in model settings. Save a default or choose a model for a specific conversation. Image input and reasoning controls depend on the model and endpoint.

[Connection settings and diagnostics](docs/configuration.md#model-connections)

## Working in a project

| Goal | How to do it |
| --- | --- |
| Steer a running task | Send new instructions with Enter, queue the next request with Tab or stop with Esc. |
| Resume work | Run `meca resume` to browse saved conversations across projects. |
| Apply project conventions | Keep shared instructions in `AGENTS.md`. Browse reusable [skills](docs/skills.md) with `!skills` or select one with `#`. |
| Divide work among agents | Turn on `!team`. Agents share the project and coordinate edits while keeping separate working contexts. |
| Connect another service | Open `!mcp` to add a trusted local process or HTTP server and inspect its tools. |
| Check a web page | Install [browser tools](docs/codemode.md#browser-tools) to read rendered documents, interact with pages or capture screenshots. |

MECA includes engineering skills for architecture, backend, frontend and design. You can also search their references locally without sending a model request.

```sh
meca develop "circuit breaker"
meca develop --skill frontend "무한스크롤"
```

## Automation

Use the saved model from a script or pipeline. `--print` writes the final answer to stdout. `--mode json` streams ordered execution events as JSON Lines.

```sh
git diff | meca --print "Review this diff for regressions"
meca --mode json "Run the tests and explain any failures"
```

[CLI options, session selection and export](docs/cli.md)

## Server

Run `meca /path/to/project --server` to accept tasks from API clients. With `full`, start the embedded WebUI as well.

```sh
meca /path/to/project --server --ui
```

Open [the local WebUI](http://127.0.0.1:8787/ui/) and sign in with the server token printed at startup. Use Settings to choose a model. Accepted tasks continue when you close the browser.

Add `--external-host` when another application supplies models or tools, such as an editor that can update its active document. MECA manages the agent loop and conversation history. The application keeps its own credentials and executes the calls assigned to it.

[Server API](docs/server.md) · [External host integration](docs/host.md)

## Upgrade

Stop MECA and run `meca upgrade`. It migrates supported session databases and refreshes bundled prompts and skills. Keep personal instructions in project `AGENTS.md` files or separate skills.

[Backup and recovery](docs/configuration.md#api-key-encryption-and-recovery) · [Switch distributions or uninstall](docs/cli.md#installation-upgrade-and-removal) · [Release notes](docs/release-notes.md)

## Documentation

[All guides](docs/README.md) · [Terminal and WebUI](docs/usage.md) · [Architecture](SYSTEM.md) · [Build and test](docs/development.md)

Source builds require Go 1.27.5 or later. Building the embedded UI also requires Bun 1.4.4 or later.

[Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [Apache License 2.0](LICENSE) · [Copyright notice](NOTICE) · [Third-party notices](THIRD_PARTY_NOTICES.md)
