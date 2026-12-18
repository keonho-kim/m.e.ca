# Code Mode and tools

Single and Team agents submit TypeScript through `codemode`. A [Swarm parent](#swarm-delegation) can call `delegate` directly. Each script can compose workspace functions and the other tools available to the current request. No separate Node installation is required.

Send at most one `codemode` call per model response. If a response contains multiple calls, MECA runs none of them and returns feedback for each call ID. Combine independent operations in one script with `Promise.all` or `Promise.allSettled`.

## Execution boundaries

Tools execute directly without an approval prompt. Send only the data needed for the requested task to the configured model or external service. Shell commands run with the host account's permissions. The project directory is the default working location. It does not isolate the process from the rest of the system.

The bundled prompt asks for a visible Preflight Summary before code changes. This is guidance for the model. Tool execution does not wait for a response.

MECA checks arguments, current instructions, target state and resources before execution. Independent reads can overlap. Conflicting changes wait for workspace ownership. Treat files, web documents and remote results as untrusted input.

A timeout or cancellation can leave changes in place. Inspect the target before retrying an operation that writes files or contacts another service.

Invalid arguments stop the submitted group before execution. Feedback groups field corrections from the same validation pass. Positions in a submitted list start at 1, so `tasks[1].mode` identifies the first task's mode. A missing field, a blank string, a wrong type and an unsupported choice have distinct corrections. Malformed JSON and resource limits can stop validation early. Feedback is bounded to 96 field corrections or 16 compiler diagnostics per pass. State-dependent conflicts may surface after the fields are valid.

Correct the rejected fields together. An unexecuted sibling is marked `skipped`. Earlier effects remain in place. Repeating a failed operation without progress can stop the run.

Use `tools.shell("go test ./...")` for a command or pass standard input as the second string. Use `JSON.stringify` for structured data containing code and take unique edit spans from the current file. A failed ambiguous edit reports the first two matching lines.

Microsoft TypeScript 7 checks every script against the current tool signatures before QuickJS starts. Inline callback parameters may omit annotations when the input has no inferred type, as in `JSON.parse(page.content).map(item => item.name)`. Check the shape of dynamic input before using it. Other strict diagnostics, including tool argument errors, still block execution.

The one-shot compiler runs before the QuickJS heap reservation. Compilation failures report related diagnostics from the same pass with source coordinates when available. Repeating the same syntax or type mistake can trigger a simpler correction hint even if the script changes. No host calls run on that attempt. Runtime checks still enforce argument values, workspace ownership and resource limits. `completed_calls` counts successful calls before a runtime failure.

The compiler and ES2022 library declarations ship with MECA. First use extracts the compiler under `~/.meca/runtime/`. The compiler sees only an in-memory program and declarations. Project files and packages are accessible through the runtime tools, outside the compiler.

## Calling tools

Submit an async TypeScript function body without imports, wrappers, Markdown fences or suppression directives. Type inference works without explicit annotations. Use erasable TypeScript syntax. QuickJS executes the emitted JavaScript.

```typescript
const [page, files] = await Promise.all([tools.read("README.md"), tools.list("src")]);
const result = await tools.shell("git status --short");
return { revision: page.revision, entries: files.entries, status: result.status, exit: result.exit_code };
```

Call every operation through `tools`. File operations take one path per call. Use `tools.list()` for the project root. An empty directory path also selects the root. Group independent calls in parallel and await changes to the same file in order. Use brackets for names starting with a digit, such as `tools["9lookup"]({})`.

The only Code Mode argument is `code`. OpenAI GPT-5 and GPT-6 Responses tools accept the same body as raw source. Other connections send a JSON object. Keep literal text in the script and pass it through `stdin` when running an interpreter.

Save large files in separate calls. For a successful file change with more than 8 KiB of script arguments, MECA can replay a short call and the file receipts in model context. The journal retains the original. Inspect current files before editing. This threshold does not limit accepted input.

For temporary shell files, reference `"$MECA_SCRATCH"` in the command. MECA creates the directory on demand, isolates it per executor and removes it when the run ends. Keep deliverables in the working directory.

```json
{
  "code": "const script = 'print(\"hello\")\\n'; return await tools.shell('python3 -', script)"
}
```

- `catalog.search("keywords")` returns paths such as `tools.load_skill`. Pass a result directly to `catalog.describe(path)` for its signature and input rules. A bare name also works for lookup. After selecting a path, pass its declared arguments to `await tools[path](...args)`.
- `await catalog.browse()` lists the available roots. Use `await catalog.browse("tools")` for callable paths or `await catalog.browse("tools/load_skill")` for a particular tool.
- Use `return` to report results. The sandbox has no `console`. An explicit return, including `null`, selects the result. Without one, MECA forwards bounded successful outputs. Check truncation markers before assuming a result is complete.
- Use `tools.list_skills()` for discovery. Load a document by ID or path with `tools.load_skill("meca:backend", "cache")` or `tools.load_skill("./guide")`. The optional topic selects a bundled reference or suggests paths.
- Skill text is available in the same script. Use `skill.reference?.text` or `await tools.read_skill_file(skill.id, path)`. Continue a file with `{offset: page.next_offset, revision: page.revision}`. The model receives the instructions even when the script returns a summary.
- Images and pending waits require another model turn. Check completed results before continuing.
- The compiler rejects bare calls such as `load_skill(...)`. Use `tools.load_skill(...)`. A failed host call rejects with an error. Check `error.output` in a catch block or `last_tool_failure` in the model result. An uncaught tool rejection interrupts the enclosing script and counts once. An independent JavaScript exception is a separate failure.
- `tools.write(path, content, options?)` writes a whole file. The optional object accepts `revision` and `format_policy`.
- `tools.edit(path, oldText, newText)` replaces exactly one nonempty literal match. Read the file first. Missing or ambiguous matches leave the file untouched. Pass an empty replacement to delete the match.
- `tools.create_directory(path)` creates one directory with missing parents. The result includes the requested path and the directories actually created.
- `tools.shell(command, stdin?)` starts a POSIX shell in the project root. Both arguments are UTF-8 strings. The command receives the supplied text on standard input without an added newline. A normal exit resolves with `status: "exited"`, `exit_code`, `stdout` and `stderr` even when the exit code is nonzero. Check the code and output before proceeding. MECA stops remaining processes in the command's group on exit or cancellation. Launch, interruption, cleanup and output capture failures remain errors.
- Code Mode provides no JavaScript timers or `sleep`. Use `tools.wait_command` with your own pending command ID.

## Available host functions

| Task | Functions under `tools` |
| --- | --- |
| Run and monitor commands | `shell`, `list_command_runs`, `wait_command`, `cancel_command` |
| Inspect files and directories | `read`, `list` |
| Edit project files | `create_directory`, `write`, `edit` |
| Inspect images | `view_image` with a compatible model |
| Read instructions | `list_skills`, `load_skill`, `read_skill_file` |
| Use enabled servers | `mcp` |
| Read and interact with pages | `web_fetch`, `browser_action`, `browser_inspect` |
| [Coordinate a team](#team-coordination) | `discuss`, `set_work`, `finish_work`, `wait`, `list_team_members`, `read_team_messages`, `add_team_member`, `leave_team` |

Use the returned `command_id` to inspect or stop a running command. If the model tries to finish early, MECA waits for command updates without polling the model. Continue paged observations with the returned result ID, revision and next offset. Refresh expired references instead of guessing an offset.

## Reading files

Use `tools.read("inventory/display.py")` for a single file. Call it separately for each file. The returned `path` preserves the requested path, including relative paths, subject to credential redaction. Each page contains up to 128 KiB. Use one-based inclusive `start_line` and `end_line` for a selection. Continue a single page with `offset: page.next_offset` and `revision: page.revision`. Use the revision option on `tools.write` to reject a stale target. An edit checks the exact match and rechecks the prepared target before changing it.

A page reports `ok`, `missing`, `binary`, `not_file` or `changed`. A missing file owned by a teammate can report `pending` with its owner and work number. Use `tools.list(".")` to list entries. Pass `next_offset` as `offset` and reuse the directory revision for later pages.

## Team coordination

Peers share work numbers for the current request, including within a Swarm Team child. Use `tools.set_work({summary, paths})` before changing files. Check the returned `status`.

Submit independent operations together. Team updates publish in order. A message that depends on the claim outcome must wait for that result.

```typescript
await Promise.all([
  tools.load_skill("meca:backend", "caching"),
  tools.set_work({summary: "Implement the cache", paths: ["cache.go"]}),
  tools.discuss({message: "Which cache metrics do we need?"})
])
```

- `acquired` gives the work `sequence` and revision. A `conflict` identifies the owner and preserves the caller's previous scope. Choose independent work or arrange a handoff. Conflicting edits remain blocked.
- Set `depends_on` to up to 16 peer work numbers for a dependent claim. Omit it for independent work. A domain’s `work_ref` identifies a discussion proposal.
- Call `tools.wait` alone with exactly one of `path`, `member` or `work_ref`. Here `work_ref` is a work number. An immediate result may be `ready`, `failed`, `blocked`, `unassigned` or `ambiguous`. A path without an active owner is unassigned even when the file exists. Inspect candidates or resolve a cycle before trying again.
- Waiting on an unfinished prerequisite ends the script and releases the VM. The next decision receives `ready`, `failed` or `superseded` after user steering.
- A plain answer releases the current claim and hands off the result. Use `tools.finish_work({status: "ready"})` only to release early while continuing other work. It wakes dependents without forcing every peer to generate a new answer. Signal a blocked handoff with `status: "failed"`. An identical, reviewed handoff does not need a second review.
- The overview supplies current peer information. For omitted details, find `tools.list_team_members` and `tools.read_team_messages` through `catalog.search("team")`. They remain callable without appearing in the initial declarations.

Run builds and tests with `tools.shell("go test ./api")`. By default the test author runs checks after the implementation handoff. On failure, share the failing input and expected and actual results with the file owner. Repeat a check after a relevant change or when the outcome is unclear. Each call starts a new command.

The overview shows active commands and recent passive results. Failures reach teammates through the shared conversation. Check that the result still applies before relying on it.

## Swarm delegation

A [Swarm parent](usage.md#swarm-mode) starts with the native `delegate` tool. Supply one to the configured number of distinct objectives (default four, maximum 16). Give each task a nonblank `objective`. Objectives have no separate length limit. The complete request still has to fit the model, tool and memory budgets. Literal `#` characters in assignments and handoff reports never trigger skill lookups. Children inherit skills selected by the user.

For a new project, set `root` to its relative directory. Give independent writers separate `scope` subdirectories relative to that root. MECA prepares them before starting the children. Each child sees its directory as `project_root`, including for shell commands. Dedicated file changes stay within that directory. Shell commands retain the host user's permissions.

```json
{"root":"course","tasks":[{"scope":"api","objective":"Write the API lessons."},{"scope":"cli","objective":"Write the CLI lessons."}]}
```

Scoped Single children can prepare and write files concurrently in separate directories. Overlapping assigned directories wait for the active writer. Unrestricted commands still reserve the full workspace. Use `after` when a task also requires its predecessor to succeed. Omit both directory fields for ordinary shared work. A resumed assignment on this board keeps its directory by default. Reports include `changed_files` for observed file writes and `issues` for failures or nonzero exits. Use the last issue and actual check results to assess recovery. Shell changes may require separate inspection.

New tasks default to `single`. Use `team` for substantial independent contributions within a child. When resuming a child from the current request, omitting `mode` preserves its original mode. Specify the original mode for older sessions.

```json
{
  "tasks": [
    {"objective": "Identify the API contract and affected callers for issue #42."},
    {"mode": "team", "objective": "Update the endpoint and its callers, then verify the contract.", "after": 1}
  ]
}
```

Submit one native call per decision. A request allows up to 48 assignment attempts, including retries, with up to three attempts per board row. The first call must delegate. While work is pending the parent can report progress and take any available action.

| Action | Behavior |
| --- | --- |
| `delegate` | Admit tasks and return immediately with assignment numbers. Use a relative project name for `root` and separate relative `scope` directories for independent writers. Use `after` for an earlier task in this call, counting from 1. Use `from` for a settled board assignment. A failed prerequisite blocks dependent work. |
| `wait` | Wait for new results or a user instruction without holding a model slot. A text response while children remain also waits after publishing the text as progress. |
| `stop` | Pass `task` with a one-based board number. Cancel only that assignment and wait for its resources to be released. |
| `codemode` | Read files and work on common files outside every reserved child directory. If any task omits `scope`, Code Mode becomes available after that task settles. Use shell and external tools after all children settle. Only children receive skill tools. |

- A result identifies each task by `task`, `session`, `mode`, `status` and `report`. A pending task may have no session ID yet. A `failure` carries the session error and `tool_failures` count when available. The latest tool failure includes `last_failed_tool`, `last_tool_code` and `last_tool_error`. The separate `last_exit_code` records the most recent completed command. A `warning` describes cleanup or accounting issues separately.
- For a handoff, omit `session` and set `from` to a settled board number. This starts a new session with the prior objective and report as untrusted data. Assignment text and reports have no separate Swarm length limit. Common request, memory, storage and transport limits still apply. The board shortens previews and keeps the original text for inspection. Include any specific constraints or outstanding checks in the new objective.
- Use `session` with the same mode to resume a failed child or continue a completed child with a new objective. Check partial effects before retrying. A missing observation does not prove no changes occurred.

## MCP tools

Use the supplied server name directly. When the name is missing or ambiguous, call `tools.mcp({action:"list"})` and select the appropriate scope. Use its `@`-prefixed ID to resolve a collision. [Server setup](configuration.md#mcp-servers)

Call a known tool directly. If its name or inputs are unclear, search with a capability keyword.

```typescript
return await tools.mcp({action: "tools/search", server: "learn", params: {query: "search"}});
```

Search returns up to eight matches per page. Check `partialMatch` and `alternatives` against the tool description and input schema. Use `nextCursor` to continue or narrow the query if `narrowQuery` is true.

For example, after checking the schema of `microsoft_docs_search` on the registered Learn server, call it with a search query.

```typescript
return await tools.mcp({
  action: "tools/call",
  server: "learn",
  params: {name: "microsoft_docs_search", arguments: {query: "Azure Functions"}}
});
```

## Browser tools

Stop running MECA processes and run `meca install --ext browser` as the execution account. The installer checks Chrome or Chromium and can provision a managed browser. Set `MECA_BROWSER_EXECUTABLE` to an absolute path to select an installed executable.

- Use `web_fetch` for text, Markdown and JavaScript-rendered HTML. Extraction runs locally. Private or local addresses must match the URL supplied by the user. HTML rendering restricts resource requests to validated same-origin reads.
- Use `browser_action` for navigation and interaction. Use `browser_inspect` for a snapshot, text, errors or a screenshot. Screenshots require image support.
- Opening the current page preserves its state. A recent document can return `reused: true` for read-only inspection. Request a snapshot or reload before interacting.
- Interactive sessions use private profiles. Close the session when finished. `MECA_BROWSER_MAX_SESSIONS` sets the combined browser slot limit, which defaults to three.

## App-provided tools

A trusted application can register tools through [the external host API](host.md). A task selects an app catalog independently of its model. With `externalOnly: true`, the app supplies the task tools while skill readers and applicable team functions remain available.

## Resource limits

One compiler at a time runs per MECA process with a 10-second timeout and a 64 MiB Go soft memory target. Each program runs in a fresh environment with a 256 KiB source limit and a 64 MiB JavaScript heap. Programs can issue up to 256 host calls with 32 pending at once. Filter results to fit the 1 MiB JSON return limit. Use paged reads for large originals.
