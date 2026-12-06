# Contribution policy

M.E.CA is developed and maintained by one person. External code contributions are not accepted; bug reports and feature requests are welcome.
- Report issues through [GitHub Issues](https://github.com/keonho-kim/m.e.ca/issues). Follow [security reporting](SECURITY.md) for vulnerabilities.

## Bug reports

Include the minimum information needed to reproduce the problem:

- MECA version, distribution (`tui`, `server` or `full`), operating system and terminal. The first line of `meca --help` identifies the distribution.
- Reproduction steps, expected behavior, actual behavior and relevant error messages.
- Provider, interface, server transport (`sse`, `socket` or `grpc`) and relevant options such as `--ui`.
- Team or skill issues: team state, skill source/name and TUI `!skills` or API `listSkills` diagnostics. Replace private instructions with a minimal example.
- Tool issues: the failing `codemode` or host-call stage, sanitized code, whether effects occurred and the returned status.
- Model-input issues: serving model ID, quantization, loaded context, output settings and whether the number represents provider usage or body-token comparison. See [selection conditions](docs/model-connections.md#lossless-model-representation) and [diagnostic fields](docs/diagnostics.md#operational-logs).

- App-integration issues: protocol, app/catalog version, failing call kind/sequence and whether an effect started. Exclude private host payloads and preparation tickets.
- Remove API keys, bearer tokens, passwords, private conversations and project code from reports. Redact secrets and personal information in headers, environment variables, paths and logs.
- Consult [model connections](docs/model-connections.md) and the [server API](docs/server.md) for supported contracts.
- The maintainer decides implementation, scheduling, design, merging and publication. A report does not guarantee a change.

## Code proposals

- External pull requests, patches and source submissions are not accepted. Describe the desired behavior or reproduction case instead.
- This policy does not restrict the rights to use, modify or redistribute under the [Apache License 2.0](LICENSE), and does not oblige the maintainer to merge changes.
