# CLI

`meca` provides project conversations, non-interactive work, development search and installation management.

- [Documentation](README.md) · [TUI](usage.md) · [Configuration](configuration.md) · [Releases](releases.md).
- Inspect commands with `meca --help`.

## Supported commands

| Command or option | `tui` | `server` | `full` |
| --- | --- | --- | --- |
| `meca [path]`, `resume` | TUI | Unavailable | TUI |
| `--print`, `--mode json`, `--export`, `--diagnose` | Non-interactive | Unavailable | Non-interactive |
| `meca [path] --server` | Unavailable | API | API |
| `--server --ui` | Unavailable | Unavailable | Embedded WebUI |
| `--server --external-host` | Unavailable | App-owned execution | App-owned execution |
| `--help`, `develop`, `install`, `upgrade`, `uninstall` | Available | Available | Available |

- The first help line identifies the distribution.
- `server` rejects conversation commands and `--ui` before initializing configuration or storage.
- `--session` restores conversations in `tui`/`full` and selects the startup session in `server`/`full`.
- Providers, tools, teams and skills use the same engine in every distribution.

## Projects and saved conversations

```sh
meca
meca /path/to/project
meca resume
meca /path/to/project --session SESSION_ID
```

- Omitted path: current directory. Explicit paths must resolve to real directories; symbolic links are normalized.
- Ordinary startup lists the project's saved conversations; `resume` lists all projects.
- `--session` restores a specific conversation in the selected project.
- Select models in TUI `!model` or WebUI settings. Non-interactive work uses the session selection or global default.
- [Connections](model-connections.md) · [Persistence](configuration.md#session-storage-and-restoration).

## Non-interactive execution

```sh
meca /path/to/project --print "Review this change"
meca /path/to/project --mode json "Create the requested file"
meca /path/to/project --session SESSION_ID --print "Continue the change"
git diff | meca --print "Review the supplied diff"
```

- `--print`: write one request's final answer to stdout.
- `--mode json`: write ordered execution events as JSONL to stdout.
- `--session ID`: restore conversation and model selection.
- Request input combines trailing text and piped stdin. Conversation and tool results persist in the session DB.
- Saved approval policy applies; calls requiring interactive confirmation are blocked. [Approval](execution-boundary.md#automatic-approval-and-file-tools).

### Conversation export

```sh
meca /path/to/project --session SESSION_ID --export > conversation.jsonl
```

- Export ordered source records and captured long tool output as JSONL.
- Require `--session`; reject request text or `--diagnose` in the same invocation.
- [Event format](diagnostics.md).

### Model diagnostics

```sh
meca /path/to/project --diagnose
meca /path/to/project --session SESSION_ID --diagnose
```

- Exercise the actual connection, answer, Thinking and reasoning effort.
- Reject simultaneous request text. [Connection defaults](model-connections.md#connection-and-defaults).

## Development reference search

- Search installed `development` references without a model connection.

```sh
meca develop "delayed task queue"
meca develop "incremental parsing"
meca develop --help
```

- Use 2–5 specific English keywords as one string or separate arguments.
- Match whitespace-separated terms literally and case-insensitively.
- Rank by matched terms, then heading/path matches. Return up to ten files with the best section's path, line, heading and match count.
- Edits apply to the next search.

```text
references/algorithms/scheduling-and-streams.md:5: Delayed tasks and expiring entries [3/3 terms]
```

| Item | Requirement |
| --- | --- |
| Executable | `~/.local/bin/meca` |
| References and search script | `~/.meca/skills/development/` |
| Host tools | `/bin/sh`, `awk`, `find`, `sort`; directory and file-read access |
| Missing PATH entry | `~/.local/bin/meca develop "keywords"` |
| Missing skill | `meca install` |
| Project or shared skill | `sh <skill-root>/scripts/search.sh "keywords"` |

- A shared lock prevents installation/removal during search. Cancellation joins the process group and releases the lock.
- Agent workflow: `tools.load_skill`, then `tools.execute_command` in a later code call, then `tools.read_skill_file` with the same skill ID. Commands retain current approval policy.
- [Development skill](builtin-skills.md#development-guidance-and-references) · [Shell contract](tools.md#shell-and-file-operations).

## Installation, upgrade and removal

### Installation

- Run the downloaded binary from its extracted directory:

```sh
./meca install
./meca install --no-shell
./meca install --ext browser --no-shell
```

- Install `~/.local/bin/meca`, PATH registration, default configuration, prompts, skills and the encrypted key store.
- Verify atomic key creation, persistence, lookup and permissions through the actual credential adapter.
- Preserve settings, model connections, credentials, conversations and user resources outside the bundled manifest.
- Refresh bundled prompts and skills, including edited bundled files. Keep personal instructions in project `AGENTS.md` or separate skills.
- `--no-shell` suppresses the login shell; `--ext browser` prepares browser tools after base installation.
- Interactive `tui`/`full` installation opens a login shell when PATH needs applying. `server` prints the installed path and startup command without opening a shell.
- For automation, use a new terminal or `exec "$SHELL" -l`. Extension failure reports the completed base installation separately.
- [Browser setup](tools.md#installation-and-updates) · [Prompts](configuration.md#prompts-and-compaction) · [Bundled skills](builtin-skills.md#distribution-and-initialization).

### Upgrade

- Stop running MECA processes first.

```sh
meca upgrade
meca upgrade --tui
meca upgrade --server
meca upgrade --full
```

- Omit the distribution option to retain the current kind; specify one to switch.
- Download the latest stable platform archive and verify SHA-256 before installation. Same-day publication uses the refreshed assets.
- GitHub authentication precedence: `GH_TOKEN`, `GITHUB_TOKEN`, authenticated `gh`.
- The new executable migrates saved public and private team session databases under the installation's exclusive state lease. Each database commits atomically. Resolve a reported file problem, then rerun `meca upgrade` to complete a stopped batch, including pending revisions when the binary is already current.
- Manual upgrade: extract the [archive](releases.md#release-archives), then run `./meca install --no-shell --migrate-sessions`.
- Migration starts at schema 28 and also applies recorded additions to an existing schema-29 database. Unknown older or newer versions, changed revision checksums and invalid session paths fail before any database changes; their originals remain in place.

### Uninstall

- Stop MECA and back up required data before removal.

```sh
meca uninstall
```

- Remove the installed executable, MECA PATH entries and all of `~/.meca`, including API keys and encryption keys.
- Reject replaced executables or modified PATH registration.
- If `~/.meca` is a volume mount point, empty its contents and retain the directory.
- Resolve reported read-only, permission or nested-mount errors before retrying the same command.
- Block ordinary startup and installation during removal.
- [Backup and recovery](configuration.md#api-key-encryption-and-recovery).

## Server and embedded WebUI

- The API requires `server` or `full`; embedded UI requires `full`.

```sh
meca /path/to/project --server --ui           # full
meca /path/to/project --server --protocol sse # server or full
meca /path/to/project --server --protocol socket
meca /path/to/project --server --protocol grpc
```

- Configure `--listen`, `--token-file`, TLS certificate/key, Host/Origin allowlists and `--concurrency`.
- `--external-host` enables the [private execution host API](host.md) for app-owned model calls and tools.
- [Server options](server.md#startup) · [WebUI access](webui-design.md#getting-started).

## Exit status

| Code | Meaning |
| --- | --- |
| `0` | Completed |
| `1` | Input, configuration, execution or cleanup error |
| `130` | Cancelled |

- Errors use stderr; `--mode json` and `--export` reserve stdout for JSONL.
- Persistence or cleanup failure takes precedence over cancellation. [Error classification](diagnostics.md#central-ownership-and-errors).
