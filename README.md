<div align="center">

<img src="webui/public/favicon.svg" alt="MECA logo" width="96" height="96">

# M.E.CA

**Minimal Essentials Coding Agent**

Work on a project from the terminal, a browser or a script with a local or hosted model.

</div>

MECA can trace code, edit files, run commands and review the results. You can steer a running task, queue follow-ups and resume saved conversations. Work with one agent, let a team coordinate changes, or use Swarm to delegate work across private sessions.

**Tools can change files and run commands without asking for approval.** Start in a trusted project under an account with appropriate permissions. Conversations and original tool results stay on the MECA host. The selected model and connected services can receive project data as part of a request. [Execution boundaries](docs/codemode.md#execution-boundaries)

## Quick start

### Installation

Choose a [release archive](https://github.com/keonho-kim/m.e.ca/releases/latest) for macOS, Linux or WSL on amd64 or arm64. [Verify the archive](docs/releases.md#release-archives), extract it and run `./meca install`. The installer places `meca` in `~/.local/bin` and stores local state under `~/.meca`. Release binaries run without Go, Bun or Node.

| Distribution | Choose it for | Start a project |
| --- | --- | --- |
| `tui` | Interactive terminal and one-shot CLI | `meca /path/to/project` |
| `server` | Authenticated API and external applications | `meca /path/to/project --server` |
| `full` | All interfaces, including the embedded WebUI | `meca /path/to/project --server --ui` |

### Start a conversation

1. Open your project. With `full` and `--ui`, visit the printed URL and sign in with the server token.
2. Use `!model` to connect a model that supports native tool calls. API clients use [`setModel`](docs/server.md#common-commands).
3. Ask for a change and describe how to check it. Use `!dir` to include a path or `#` to select a skill.

> Trace how this project validates incoming requests. Find a malformed input that causes a server error, fix the handler and add a regression test. Run the relevant tests and summarize what changed.

## Models

Connect to Ollama, LM Studio, Unsloth Studio, vLLM, SGLang or LiteLLM, or use OpenRouter, OpenAI, Claude or Gemini. Start self-hosted endpoints before connecting. Image input, reasoning controls, usage and cost reporting depend on the provider and model.

[Connection settings and diagnostics](docs/configuration.md#model-connections)

## Working in a project

| Goal | Where to start |
| --- | --- |
| Review tasks and usage | [`!config` and conversation controls](docs/usage.md#session-information) |
| Split work across agents | [Single, Team and Swarm](docs/usage.md#execution-modes) |
| Resume, search or branch a conversation | [`meca resume`](docs/usage.md#find-and-manage-saved-conversations) |
| Guide the agent | Project `AGENTS.md` and [skills](docs/skills.md) |
| Connect services | [`!mcp` and server setup](docs/configuration.md#mcp-servers) |
| Read rendered pages or interact with a browser | [Browser tools](docs/codemode.md#browser-tools) |
| Edit files and inspect long responses | [WebUI](docs/usage.md#web-interface) |

MECA compacts long conversations as needed. Use `!compact` to summarize an idle conversation. You can still inspect saved messages and tool results.

## Automation

Run with the saved model. Use `--print` for the final answer or `--mode json` for ordered JSON Lines events.

```sh
git diff | meca --print "Review this diff for regressions"
meca --mode json "Run the tests and explain any failures"
```

[CLI options, session selection and export](docs/cli.md)

## Server

Run `meca /path/to/project --server` for the [API](docs/server.md). Add `--ui` on `full` for the [WebUI](docs/usage.md#web-interface). Closing the browser leaves accepted tasks running.

Add `--external-host` when a trusted application supplies its own models or tools. The application handles its credentials and assigned calls. MECA manages scheduling, context and history. [External host integration](docs/host.md)

## Upgrade

Stop MECA, [back up your state](docs/configuration.md#api-key-encryption-and-recovery) and run `meca upgrade`. The command migrates supported session databases and refreshes bundled prompts and skills. Keep personal instructions in project `AGENTS.md` files or separate skills.

[Switch distributions or uninstall](docs/cli.md#installation-upgrade-and-removal) · [Release notes](docs/release-notes.md)

## Documentation

[All guides](docs/README.md) · [Architecture](SYSTEM.md) · [Build and verify](docs/development.md) · [Releases](docs/releases.md)

All distributions include TypeScript 7 and QuickJS for [Code Mode](docs/codemode.md). Source builds require Go 1.27.5 or later and the [compiler generation step](docs/development.md#source-builds). Building the embedded UI also requires Bun 1.4.4 or later.

[Contributing](CONTRIBUTING.md) · [Security](SECURITY.md) · [Apache License 2.0](LICENSE) · [Copyright notice](NOTICE) · [Third-party notices](THIRD_PARTY_NOTICES.md)
