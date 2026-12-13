# Command line

Run `meca --help` to identify your distribution and see its options.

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

With no path, MECA opens the current project. Use `resume` to browse all projects or `--session` to continue a specific conversation in the selected project.

## Non-interactive execution

Configure a [model](configuration.md#model-connections) first. A session selection takes precedence over the global default. MECA combines prompt text with piped input and saves the conversation.

```sh
meca /path/to/project --print "Review this change"
meca /path/to/project --mode json "Create the requested file"
meca /path/to/project --session SESSION_ID --print "Continue the change"
git diff | meca --print "Review the supplied diff"
```

`--print` writes the final answer. `--mode json` streams ordered JSONL events. Tools run with the host account's permissions. [Execution boundaries](codemode.md#execution-boundaries)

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

Search installed engineering references locally in English or Korean. Use `--skill` to narrow the results.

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

Run the extracted binary as the account that will use MECA. `--no-shell` suppresses the login shell. `--ext browser` prepares [browser tools](codemode.md#browser-tools). If extension setup fails, check the base installation before retrying.

### Upgrade

Stop MECA and [back up your state](configuration.md#api-key-encryption-and-recovery) first.

```sh
meca upgrade
meca upgrade --tui
meca upgrade --server
meca upgrade --full
```

Omit the distribution flag to keep the current variant. Upgrade verifies the archive, replaces bundled prompts and skills, and migrates supported session databases. If interrupted, resolve the reported problem and rerun `meca upgrade`. Unsupported databases remain untouched.

For a manual upgrade, extract the matching archive and run `./meca install --no-shell --migrate-sessions`.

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
