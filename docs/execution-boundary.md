# Host execution and approval boundaries

MECA runs host shells and development tools with the execution user's permissions. A project is a working directory, not an OS sandbox. Every interface, provider and distribution shares this policy.

- Every actual host call inside `codemode` is inspected/approved; scripts have no separate approval.
- Shell AST inspection reads complete `tools.execute_command` strings.
- Tokens, TLS and Origin control API access; file/command permissions remain a host boundary.
- Fallback output uses persisted results without repeating approval or effects.
- [Code Mode](codemode.md) · [Server authentication](server.md#authentication-and-network).

## Shell and development environment

- Execute `/bin/sh -c` from the session's canonical project directory for every call. `cd` affects only that call.
- Inherit HOME, PATH, TMPDIR, development settings, proxies and auth agents. Interactive aliases, functions and startup-file behavior are not guaranteed.
- Use host DNS, mounts, networking and caches. OS permissions may allow external files, deletion, hard links and sockets.
- Do not scan the entire project/cache before inspection.
- Builds, tests, package installers and child code also use host permissions. Configure stronger isolation separately; MECA does not elevate privileges.

## Automatic approval and file tools

| Mode | Required approvals | Recorded source |
| --- | --- | --- |
| `default` | Ask TUI/WebUI/API clients; block calls requiring interaction in non-interactive CLI | `user` |
| `all_mighty` | Automatically approve eligible effects, including external transfer/deletion | `all_mighty` |

- Select with TUI `!permission`, WebUI settings, `setSettings.permission` or `config.toml.permission`; fix the mode at request start.
- Both modes retain argument, credential, protected-path and target-revision checks. Prepared effects execute once.
- Policy uses fixed session `project_root`, independent of shell `cd`. Protected paths override approval; other reasons such as Git mutation still apply.

| Example in `~/workspace/meca/project` | Default decision |
| --- | --- |
| `rm sample.py`, `rm -rf src` | Allow deletion of internal descendants |
| `rm ../t2/sample.py` | Ask for external deletion |
| `rm -rf .`, `rm -rf ..` | Block project-root/ancestor deletion |
| `rm *.tmp`, `rm "$(cat target.txt)"` | Ask for unresolved targets |
| `mv a.txt b.txt`, `mv src/a.txt .` | Allow when source and actual destination are internal descendants |
| `mv a.txt ../t2/a.txt` | Ask for external move |
| `mv . ../backup` | Block project-root move |
| `git rm sample.py` | Ask for Git mutation even inside the project |

- Dedicated file tools use ordinary host paths; relative paths use the project.
- Check normalization, symlinks, original revision, exact edits and approval diff binding.
- Save by atomically replacing a same-directory temporary file. Moves use shell `mv` with shell policy/OS permissions.
- File tools/explorers reject direct access to MECA state and known personal secret paths; block protected-root/ancestor moves.
- Separately redact credentials in logs, storage, model context and presentation.
- Model-only JSON representation follows redaction and leaves approval/effects/originals intact. Token comparison stays on the configured LM Studio origin with its credentials. [Conditions](model-connections.md#lossless-model-representation).

## Shell parsing and accident prevention

- Parse with `mvdan/sh` during preparation and immediately before execution, including quotes, escapes, chaining, pipelines, redirects and nested execution.

- Resolve command names, then interpret arguments for the [selective inspection catalog](../internal/policy/command/inspection.go).
- Other executables use default policy; their argument semantics, internal code and children are not traced.
- Separately inspect shell stages, substitutions, function bodies and redirects without executing commands/substitutions or expanding globs.
- Distinguish unresolved targets, expansions and dynamic execution; recheck them against approval before effects.

| Command family | Inspection |
| --- | --- |
| rm, rmdir, unlink | Internal deletion, external/unresolved approval and protected-root rejection |
| mv | Source/actual destination, unresolved/external approval and protected paths |
| cp, install, ln, mkdir, touch, truncate, tee, redirects | Actual write targets |
| sed, gsed | Script effects, in-place/backup targets, separate output and execution |
| find, xargs | Reads versus deletion/output/subcommands |
| git | Subcommands/options/execution configuration, destructive operations and remote changes |
| curl, wget, scp, rsync, ssh, sftp | Explicit transfer, remote execution and uncertain transfer settings |
| chmod, chown, chgrp, system tools | Permissions, ownership, disks and mounts |
| Shell, env, command, eval | Actual executables, nested programs and working directories |

- Inspection covers visible command effects; it neither isolates arbitrary programs nor certifies their complete file/network behavior.

## Outbound transfer approval

- Connections needed for requested public URL reads are ordinary network use; send only required information.
- Default mode presents complete command, reason and sanitized destination for each identified outbound transfer.
- Hide URL userinfo, query values, fragments and known credentials in destination display.
- Rejection stops compound commands/the execution batch before startup. All Mighty automatically approves; the same modes apply to CLI/server.

| Operation | Inspection |
| --- | --- |
| curl, wget | Bodies, uploads, forms, explicit auth, custom headers, queries, mutation methods, config files, unresolved arguments and unsupported options |
| Simple downloads/development commands | Default allow; transmitted query/header data may require approval |
| Explicit loopback HTTP tests | No extra transfer approval unless combined with redirects, proxies or remapping |
| scp, rsync | Remote copy versus local copy/download |
| ssh, sftp, Git push | Remote execution/sessions/mutation; no guessed address from aliases/remotes |

- Inspect execution nodes even inside GET commands, pipes, nested shells, functions and variables. Quoted documentation commands are not execution.
- Internal dependency traffic, implicit configuration/proxies and hidden payloads are outside inspection. MECA is not a firewall.
- [Data transfer policy](../SYSTEM.md#network-use-and-data-transfer).

## Browser action approval

| Action | Default policy |
| --- | --- |
| Open HTTP(S), inspect, continue, scroll, wait, resize, close | No approval |
| Click, type, press, select, check/uncheck, hover, history navigation, reload | Ask |

- Use a dedicated session, including for loopback. All Mighty approves eligible actions automatically.
- Reject candidates if the page address changes before execution.
- Observe current page state after a timeout before retrying.
- [Browser tools](tools.md#browser-integration).

## External app effects

App-owned model and tool execution is enabled only by `--external-host` in server mode. The trusted app receives private calls authenticated with the server Bearer token.

- MECA freezes tool arguments and request context, applies approval policy and binds execution to that proposal.
- The app enforces its own permissions and atomically rechecks the approved target/revision before starting an effect.
- A disconnected or unavailable external handler never redirects a call to local shell or filesystem tools.
- The app owns provider credentials and service handles. Browser UI cookies do not authorize access to the host channel.
- Cancellation records observed non-start, completion or uncertainty. Unknown external effects require inspection before another attempt.
- [Execution host contract](host.md).

## Partial effects

- Inspect actual effects before choosing the next action after failure/cancellation.
- Mark pre-shell file observations stale; recheck current state after uncertain execution.
- Verify DNS, networking, authentication and terminal behavior on the actual OS. Cross-compilation proves builds only.
- [Persistence](runtime.md#output-and-persistence) · [Platform verification](development.md#platform-verification).
