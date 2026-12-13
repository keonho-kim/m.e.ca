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
| `--server --external-host` | Unavailable | App models and tools | App models and tools |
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
- [Connections](models.md) · [Persistence](configuration.md#session-storage-and-restoration).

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
- Host tools and commands execute directly. [Execution](execution-boundary.md).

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
- Reject simultaneous request text. [Connection defaults](models.md#connection-and-defaults).

## Development reference search

- Search installed architecture, backend, frontend and design references without a model connection.

```sh
meca develop "delayed task queue"
meca develop "incremental parsing"
meca develop "무한스크롤"
meca develop "알림 재전송"
meca develop --skill frontend "채팅 재연결"
meca develop --skill design "dashboard visualization"
meca develop --skill meca:backend "서킷 브레이커"
meca develop --skill design "한글 조판"
meca develop --help
```

- Use a precise acronym or 2–5 keywords, quoted together or passed separately. Put `--skill architecture`, `--skill backend`, `--skill frontend` or `--skill design` before the query to restrict the search. A returned skill ID such as `meca:backend` also works.
- Search scans regular Markdown files without following linked reference directories or files. Each line is limited to 1 MiB. Excerpts contain at most 140 Unicode code points. Search compares whole words case-insensitively, splits punctuation and recognizes [selected English and Korean aliases](../internal/config/bootstrap/defaults/architecture/scripts/terms.txt). For example, `INP` does not match `input`. Use keywords without grammatical endings.
- Joined Korean keywords such as `무한스크롤` and `메시지큐` produce the same results as `무한 스크롤` and `메시지 큐`. An exact dictionary entry takes priority. Otherwise every part must be recognized before the word is split.
- Combine an application area with a technical constraint, such as `notifications redelivery`. Results retain the best term coverage. At equal coverage, technical references precede application examples. Ranking uses exact phrases, headings, technical keywords, application areas, nearby terms and paths. A single punctuation-separated identifier must match all its parts. Multiword searches, including recognized Korean compounds, require at least half the distinct terms.
- Read the best matching section using the returned skill ID and relative path. Each of up to ten results includes a line, heading, term count and an excerpt when matching body text is available.
- Edits apply to the next search.

```text
meca:architecture references/algorithms/scheduling-and-streams.md:6: Delayed tasks and expiring entries [3/3 terms]
```

| Item | Requirement |
| --- | --- |
| Executable | `~/.local/bin/meca` |
| Reference roots | `~/.meca/skills/<skill>/references/` |
| Search engine | Built into MECA. Reads current Markdown files and the installed dictionary. |
| Missing PATH entry | `~/.local/bin/meca develop "keywords"` |
| Missing skill | `meca install` |
| Dictionary | `~/.meca/skills/architecture/scripts/terms.txt` |

- A shared lock prevents installation/removal during search. Cancellation stops the scan and releases the lock.
- Use the returned ID with `tools.load_skill`. Supply `topic` for an optional matching guide. Use `tools.read_skill_file` with the ID and relative path if further guidance is needed. These readers work without a shell.
- [Engineering skills](skills.md#bundled-development-guidance-and-references) · [Shell contract](codemode.md#tool-shell-and-file-operations).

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
- [Browser setup](codemode.md#tool-installation-and-updates) · [Prompts](configuration.md#prompts-and-compaction) · [Bundled skills](skills.md#bundled-distribution-and-initialization).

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
meca /path/to/project --server --external-host  # Enable app registration
```

- Configure `--listen`, `--token-file`, TLS certificate/key, Host/Origin allowlists and `--concurrency`.
- Use `--server` for clients that submit tasks to MECA. Direct connections to LM Studio, OpenAI and other providers use [model settings](models.md#connection-and-defaults).
- Add `--external-host` when an app will handle model or tool calls from MECA. The flag enables registration. Select the registered model and tools separately. [Connection sequence](host.md#connection-and-request-sequence).
- [Server options](server.md#startup) · [WebUI access](usage.md#webui-getting-started).

## Exit status

| Code | Meaning |
| --- | --- |
| `0` | Completed |
| `1` | Input, configuration, execution or cleanup error |
| `130` | Cancelled |

- Errors use stderr; `--mode json` and `--export` reserve stdout for JSONL.
- Persistence or cleanup failure takes precedence over cancellation. [Error classification](diagnostics.md#central-ownership-and-errors).
