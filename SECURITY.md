# Security reporting

Report vulnerabilities privately. Keep exploit details, credentials and private data out of public issues.

## Private reports

- Use **Report a vulnerability** in the repository's [Security Advisories](https://github.com/keonho-kim/m.e.ca/security/advisories), when available.
- Otherwise, request a private contact method through [Issues](https://github.com/keonho-kim/m.e.ca/issues) without disclosing details. See [GitHub's private reporting guide](https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/report-privately).
- Include version, distribution (`tui`, `server` or `full`), operating system, affected feature and minimal reproduction steps. Use sanitized examples instead of real keys, tokens, conversations or projects.
- Follow the [contribution policy](CONTRIBUTING.md) for ordinary bugs and feature requests.

## Security boundaries

- MECA executes available commands directly with the host user's permissions. There is no human approval queue or command-policy filter. Project folders and server authentication do not sandbox execution. See [execution boundaries](docs/execution-boundary.md) and [server authentication](docs/server.md#authentication-and-network).
- Each `tools.*` call inside `codemode` checks arguments, current instructions/targets and resource admission. Successful execution returning `undefined` can automatically forward bounded, redacted tool output to the model; select an explicit return value to control that output. See [Code Mode](docs/codemode.md).
- External execution hosts are trusted Bearer-authenticated apps that provide model or tool execution to MECA. The app owns provider credentials and target access; MECA binds prepared calls to frozen arguments, request context and connection identity, then records observed effects. Preparation does not request user consent. [Host boundary](docs/host.md#ownership-and-authentication).
- The [configuration guide](docs/configuration.md#api-key-encryption-and-recovery) owns credential storage, backup and deletion requirements. Keep secrets out of Git and public reports.
