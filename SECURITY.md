# Security reporting

Report vulnerabilities privately. Keep exploit details, credentials and private data out of public issues.

## Private reports

- Use **Report a vulnerability** in the repository's [Security Advisories](https://github.com/keonho-kim/m.e.ca/security/advisories), when available.
- Otherwise, request a private contact method through [Issues](https://github.com/keonho-kim/m.e.ca/issues) without disclosing details. See [GitHub's private reporting guide](https://docs.github.com/en/code-security/how-tos/report-and-fix-vulnerabilities/report-privately).
- Include version, distribution (`tui`, `server` or `full`), operating system, affected feature and minimal reproduction steps. Use sanitized examples instead of real keys, tokens, conversations or projects.
- Follow the [contribution policy](CONTRIBUTING.md) for ordinary bugs and feature requests.

## Security boundaries

Commands run with the host user's permissions without an approval prompt. A project directory and an authenticated connection do not sandbox execution. Only grant access to trusted clients, servers and applications.

- [Tool execution and data sharing](docs/codemode.md#execution-boundaries)
- [Server authentication](docs/server.md#authentication-and-network)
- [External host access](docs/host.md#ownership-and-authentication)
- [Credential storage and recovery](docs/configuration.md#api-key-encryption-and-recovery)
