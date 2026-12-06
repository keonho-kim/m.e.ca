# Security reporting

Report vulnerabilities privately. Keep exploit details, credentials and private data out of public issues.

## Private reports

- Use **Report a vulnerability** in the repository's [Security Advisories](https://github.com/keonho-kim/m.e.ca/security/advisories), when available.
- Otherwise, request a private contact method through [Issues](https://github.com/keonho-kim/m.e.ca/issues) without disclosing details. See [GitHub's private reporting guide](https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/report-privately).
- Include version, distribution (`tui`, `server` or `full`), operating system, affected feature and minimal reproduction steps. Use sanitized examples instead of real keys, tokens, conversations or projects.
- Follow the [contribution policy](CONTRIBUTING.md) for ordinary bugs and feature requests.

## Security boundaries

- MECA runs commands with the host user's permissions. Project folders and server authentication do not sandbox execution. See [execution and approval](docs/execution-boundary.md) and [server authentication](docs/server.md#authentication-and-network).
- Each `tools.*` call inside `codemode` checks policy and the current target. Successful execution returning `undefined` can automatically forward bounded, redacted tool output to the model; select an explicit return value to control that output. See [Code Mode](docs/codemode.md).
- External execution hosts are trusted Bearer-authenticated integrations. The app owns provider credentials and target permissions; MECA binds calls to the approved arguments and records observed effects. [Host boundary](docs/host.md#ownership-and-authentication).
- The [configuration guide](docs/configuration.md#api-key-encryption-and-recovery) owns credential storage, backup and deletion requirements. Keep secrets out of Git and public reports.
