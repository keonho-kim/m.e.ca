# MECA guides

Start with [installation and your first request](../README.md#quick-start). Run `meca --help` to see what your installed distribution supports.

## Use MECA

| Task | Guide |
| --- | --- |
| Send, steer or queue a request | [Terminal controls](usage.md#during-a-task) · [WebUI](usage.md#web-interface) |
| Delegate work or check usage | [Execution modes](usage.md#execution-modes) · [Session information](usage.md#session-information) |
| Find prior work | [Resume and branch](usage.md#find-and-manage-saved-conversations) · [Export](cli.md#conversation-export) |
| Connect a provider or service | [Models](configuration.md#model-connections) · [MCP](configuration.md#mcp-servers) |
| Supply project instructions | [Skills](skills.md) · [Local reference search](cli.md#development-reference-search) |
| Automate a request | [CLI and JSON Lines](cli.md#non-interactive-execution) |
| Manage local state | [Resource limits](configuration.md#resource-limits) · [Backup](configuration.md#api-key-encryption-and-recovery) · [Upgrade and removal](cli.md#installation-upgrade-and-removal) |

## Integrate

- [Code Mode](codemode.md) covers tool discovery, file and command execution, browser automation and data sharing.
- [Server API](server.md) covers authenticated commands, task status, streaming and reconnect.
- [External hosts](host.md) explains how an application provides models and tools.

## Develop and distribute

[Architecture](../SYSTEM.md) · [Development](development.md) · [WebUI design](../webui/DESIGN.md) · [Runtime patches](../webui/patches/README.md) · [Releases](releases.md) · [Release notes](release-notes.md)

[Contributing](../CONTRIBUTING.md) · [Security](../SECURITY.md) · [License](../LICENSE) · [Notices](../THIRD_PARTY_NOTICES.md)
