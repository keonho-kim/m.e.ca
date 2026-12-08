# Documentation

Choose a guide for using, configuring, integrating or developing MECA.

- [Project overview and quick start](../README.md).

## Distribution selection

- `tui`: TUI and non-interactive CLI. [TUI](usage.md) · [CLI](cli.md#supported-commands).
- `server`: API only; start with `meca [path] --server`. [Startup and authentication](server.md#startup).
- `full`: TUI, CLI, API and embedded WebUI. [WebUI access](webui-design.md#getting-started).
- All distributions share providers, tools, teams, skills, settings and storage formats. [Installation and archives](releases.md).

## Usage

| Guide | Scope |
| --- | --- |
| [CLI](cli.md) | Commands, automation, reference search, installation, upgrade and removal |
| [TUI](usage.md) | Keyboard input, file references, follow-ups and Thinking |
| [WebUI](webui-design.md) | Connection, conversations, editing and settings |
| [Model connections](model-connections.md) | Providers, reasoning controls, diagnostics and result representation |
| [Images](images.md) | Attachments, vision capabilities and limits |
| [Teams](team.md) | Collaboration, assigned scopes and results |
| [Skills](skills.md) · [Bundled skills](builtin-skills.md) | Discovery, invocation, authoring and development references |
| [Configuration](configuration.md) | Settings, credentials, conversation backup and recovery |

## Engine and tools

| Guide | Scope |
| --- | --- |
| [Runtime](runtime.md) | Requests, streams, context, compaction, recovery and persistence |
| [Memory and working context](memory.md) | Saved evidence, context status/release, source paging, RAM admission and Team scope |
| [Code Mode](codemode.md) | JS/TS execution, returns, fallback output, originals and budgets |
| [Tools](tools.md) | Tool catalog, registration, shell/files, browser and WebFetch |
| [Execution boundaries](execution-boundary.md) | Host permissions, protected paths and outbound transfer |
| [Product specification](../SYSTEM.md) | Product scope and architecture |

## Server integration and operations

| Guide | Scope |
| --- | --- |
| [Server API](server.md) | Startup, authentication, commands, streams and limits |
| [External execution hosts](host.md) | App-owned model calls, tools, request context and private execution traffic |
| [WebUI integration](webui-api.md) | Browser authentication, recovery and original-body pages |
| [Diagnostics](diagnostics.md) | Events, errors and operational logs |
| [Releases](releases.md) | Downloads, source installation and publication procedure |
| [Release features](release-notes.md) · [Latest release](https://github.com/keonho-kim/m.e.ca/releases/latest) | Current release features and downloads |

## Development and policy

| Guide | Scope |
| --- | --- |
| [Development](development.md) | Package ownership, builds and verification |
| [Resource ownership](optimization-strategies.md) | Context representation, reuse, resource budgets and cleanup |
| [UI design](../webui/DESIGN.md) · [Runtime patches](../webui/patches/README.md) | Frontend implementation and dependency contracts |
| [Contributions](../CONTRIBUTING.md) · [Security](../SECURITY.md) | Reporting channels and policy |
| [License](../LICENSE) · [Notice](../NOTICE) · [Third-party notices](../THIRD_PARTY_NOTICES.md) | Use and redistribution terms |

## Document responsibilities

| Document | Owns |
| --- | --- |
| [Project overview](../README.md) | Installation, interface selection and feature entry points |
| [Product specification](../SYSTEM.md) | Current capabilities, shared execution rules and architecture boundaries |
| Feature guides in this directory | User actions, API contracts, limits and operating procedures |
| [Memory contract](memory.md) | Working-context tools, source coordinates, retrieval/resource limits and index lifecycle |
| [Development guide](development.md) | Package responsibilities, builds and verification commands |
| [WebUI design contract](../webui/DESIGN.md) | Implemented presentation, state and component ownership |
| [Bundled reference library](builtin-skills.md) | Engineering guidance and examples supplied through skills |

The bundled reference library guides work on projects edited by MECA. Its application and architecture examples illustrate the shipped guidance.
