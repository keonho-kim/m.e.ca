# Command line

Run `meca --help` to see the installed distribution and available options. Put the project path before flags and the prompt after them.

## Supported commands

| Command or option | `tui` | `server` | `full` |
| --- | --- | --- | --- |
| `meca [path]`, `resume` | TUI | Unavailable | TUI |
| `--print`, `--mode json`, `--export`, `--diagnose` | Non-interactive | Unavailable | Non-interactive |
| `meca [path] --server` | Unavailable | API | API |
| `--server --ui` | Unavailable | Unavailable | Embedded WebUI |
| `--server --external-host` | Unavailable | App models and tools | App models and tools |
| `--help`, `develop`, `install`, `upgrade`, `uninstall` | Available | Available | Available |

## Projects and saved conversations

```sh
meca
meca /path/to/project
meca resume
meca /path/to/project --session SESSION_ID
```

With no path, MECA uses the current directory. Use [`resume`](usage.md#find-and-manage-saved-conversations) to search across projects or `--session` to continue a conversation in the selected project. One-shot requests also use the selected session's saved [execution mode](usage.md#execution-modes).

## Non-interactive execution

Configure a [model](configuration.md#model-connections) first. A session selection takes precedence over the global default. MECA combines prompt text with piped input and saves the conversation.

```sh
meca /path/to/project --print "Review this change"
meca /path/to/project --mode json "Create the requested file"
meca /path/to/project --session SESSION_ID --print "Continue the change"
git diff | meca --print "Review the supplied diff"
```

`--print` writes the final answer to stdout. `--mode json` streams ordered JSON Lines events. Keep stderr separate when piping output into another program. Interactive MCP questions are declined in headless runs. Tools run with the host account's permissions. [Execution boundaries](codemode.md#execution-boundaries)

### Conversation export

```sh
meca /path/to/project --session SESSION_ID --export > conversation.jsonl
```

Export requires a session ID. It includes saved messages and tool output. Treat the file as private.

### Model diagnostics

```sh
meca /path/to/project --diagnose
meca /path/to/project --session SESSION_ID --diagnose
```

Run diagnostics without a task prompt to check the configured connection. [Troubleshooting](configuration.md#troubleshooting)

## Development reference search

Search installed engineering references in English or Korean without a model connection. Use `--skill` to restrict the search to `architecture`, `backend`, `frontend` or `design`.

```sh
meca develop "circuit breaker"
meca develop --skill frontend "무한스크롤"
```

[Using and writing skills](skills.md)

## Installation, upgrade and removal

### Installation

```sh
./meca install
./meca install --no-shell
./meca install --ext browser --no-shell
```

Run one command as the account that will use MECA. The installer places the executable in `~/.local/bin`. Use `--no-shell` for unattended installation. The optional `--ext browser` prepares [browser tools](codemode.md#browser-tools). If browser setup fails, the base installation can still be present. Check `meca --help` before retrying.

### Upgrade

Stop MECA and [back up your state](configuration.md#api-key-encryption-and-recovery) first.

```sh
meca upgrade
meca upgrade --tui
meca upgrade --server
meca upgrade --full
```

Omit the flag to keep the current distribution. Choose one flag to switch. MECA verifies the release, checks the target sessions and requires 1 GiB of free space on the state filesystem before installation. See [signed checksums](releases.md#signed-checksums) for verification requirements.

For authenticated GitHub downloads, MECA checks `GH_TOKEN`, then `GITHUB_TOKEN`, then the signed-in `gh` account.

The installer refreshes bundled prompts and skills, publishes the executable and migrates supported session databases. Schema 29 includes a revision for partial Swarm charges. Run `meca upgrade` before opening sessions that lack required revisions. For a manual upgrade, extract the matching archive and run `./meca install --no-shell --migrate-sessions`.

The session migration preserves the selected execution mode, titles and pins. Conflicting execution settings stop migration for the affected database. Keep its original files for recovery.

**If an upgrade stops**, check the reported failure before running it again. Cancellation rolls back the open database transaction. Completed migrations and a published executable can remain in place. Preserve unsupported databases and restore from a complete backup if needed.

### Uninstall

**`meca uninstall` deletes the executable, PATH registration and all of `~/.meca`, including conversations, credentials and encryption keys.** Stop running processes and make a backup first.

## Server and embedded WebUI

Use `meca [path] --server` for the API or add `--ui` in `full`. See [server startup](server.md#startup) for network and transport options.

## Exit status

| Code | Meaning |
| --- | --- |
| `0` | Completed |
| `1` | Input, configuration, execution or cleanup error |
| `130` | Cancelled |
