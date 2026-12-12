# Host execution boundaries

MECA executes available tools and host commands directly. Every interface, provider and distribution uses the same unattended execution contract; no human approval queue or permission mode participates in execution.

- [Code Mode](codemode.md#execution) · [Runtime](runtime.md) · [External hosts](host.md).
- Authentication, input validation, resource limits, cancellation and durable completion have separate owners.

## Shell and development environment

- `execute_command` starts the host POSIX shell in the fixed `project_root`, using a frozen environment. A prior call's `cd` does not change another call's directory.
- Commands have no command-policy filter. Builds, package installers, outbound transfers, deletion and privilege-related commands follow the same execution path.
- Processes use the host user's actual filesystem access, networking, mounts, caches and privileges. MECA does not supply additional operating-system privileges or a filesystem/network sandbox.
- Use `&&` for dependent steps and preserve nonzero results. An arbitrary program's effects cannot be inferred from its command text.
- Input size, command capacity, output capture and request deadlines remain bounded. [Command ownership and limits](codemode.md#tool-shell-and-file-operations).

## Native file operations

- File paths are absolute or relative to `project_root`, independently of shell directories. Internal scope values select the native file root.
- Normalize paths, resolve aliases and use the owning filesystem boundary before access. Private-state and credential protections remain part of that boundary.
- Preparation captures original contents and versions. Execution rechecks the current target and original version; stale operations fail before a native write.
- A prepared operation executes once. File replacement uses a same-directory temporary file and atomic publication; directory creation preserves observed partial results on interruption.
- Redacted diffs and format notes describe file changes in tool results. They do not request consent or bind a user decision.
- [File tools](codemode.md#available-host-functions) · [File editing](usage.md#file-browsing-and-references).

## Cooperative workspace ownership

- Team participants declare their contributions with `set_work`. Native file operations check that declaration and reserve their canonical targets.
- Commands reserve the participant's declared contribution paths for their actual process lifetime. Overlapping declared paths wait for shared access; independent declarations can progress concurrently.
- Work declarations coordinate participants. They do not contain a host shell or establish the actual scope of arbitrary program effects.
- New user instructions invalidate obsolete pending work. Cancellation and target conflicts remain execution-state transitions.
- [Team workflow](runtime.md#team-development-workflow).

## Browser and remote effects

- Browser actions use an isolated session and execute through the same unattended contract. Interactions require the currently observed page; stale-page checks, input validation and vision requirements remain active.
- Web content and observations are untrusted evidence. Browser/WebFetch extraction runs locally; URL credential checks and output redaction remain at their owning boundaries.
- With `--external-host` enabled, the selected app receives a frozen tool call, request context and binding during `tool.prepare`. At `tool.execute`, it atomically rechecks the target revision before applying the change. The engine serializes external tool execution across peers and tasks. [App tool routing](codemode.md#app-provided-tools).
- App/API/browser access errors remain ordinary failures. MECA does not add a separate approval message or execution flag.
- [Browser tools](codemode.md#tool-browser-integration) · [External tool contract](host.md#effects-and-cleanup).

## Partial effects

- Persist started effects and actual outcomes before acknowledging completion or resolving host-call Promises.
- Inspect uncertain partial effects before another mutation. A lost response does not establish that the effect did not run.
- Reuse confirmed results and stable request identities instead of replaying effects.
- Stop requested work through cancellation, settle started operations and join owned resources before reporting its outcome.
- Folding output, compaction and view-cache eviction preserve saved originals. [Storage and memory](memory.md).
