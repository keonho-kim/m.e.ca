# Security reporting

Report vulnerabilities privately. Keep reproduction details, credentials and private data out of public issues.

## Private reports

Use **Report a vulnerability** in the repository's [Security Advisories](https://github.com/keonho-kim/m.e.ca/security/advisories) when available. Otherwise, request a private contact through [Issues](https://github.com/keonho-kim/m.e.ca/issues) without disclosing the vulnerability.

Include the MECA version, distribution, operating system, affected interface and minimal steps to reproduce the issue. Replace real keys, tokens, conversations and project data with sanitized examples. Use the [contribution policy](CONTRIBUTING.md) for ordinary bugs.

## Security boundaries

MECA runs tools without a per-operation approval prompt. The project directory does not sandbox local commands. Give access only to trusted users and applications.

| Access | What to review |
| --- | --- |
| Local tools, Team and Swarm | [Command permissions, shared files and partial effects](docs/codemode.md#execution-boundaries) |
| Model and MCP traffic | [Provider settings](docs/configuration.md#model-connections) and [MCP credentials, Roots and Sampling](docs/configuration.md#mcp-servers) |
| API and embedded WebUI | [Server token, TLS and allowed origins](docs/server.md#authentication-and-network) |
| App-provided models and tools | [Host registration and private calls](docs/host.md#ownership-and-authentication) |
| Local state and exports | [Key storage and backup](docs/configuration.md#api-key-encryption-and-recovery) and [conversation export](docs/cli.md#conversation-export) |
