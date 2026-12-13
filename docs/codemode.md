# Code Mode

The model's single execution tool is `codemode({code})`. Its JS/TS body calls `tools.*` and can compute, branch, loop and shape results. QuickJS and esbuild are embedded.

- All distributions share the transformer and runtime. Each request exposes only its available functions. “Host function” means a `tools.*` function provided to JavaScript. Built-in functions run without `--external-host`.
- Execution follows the user's request/context; ordinary answers need no code call.
- Function names, descriptions and arguments come from the host catalog.
- Native tool catalogs own result types. MECA generates a summary and `Args` comments for local, team and app-provided functions from their catalog parameters. The comments describe required and optional fields, nested paths, bounds and units. TypeScript signatures supply input types.
- Field byte limits are capped by Code Mode's shared argument budget; the complete encoded argument object must still fit. A registered tool's larger standalone field limit does not expand this execution budget.
- Generated TypeScript signatures describe native JSON results, including pending and completed commands. Field names are case-sensitive. App functions return `unknown` because the external catalog supplies no output schema. The TypeScript transformer does not check types at runtime.
- `ModelInput<T>` describes a result delivered to the next model decision. Successful instruction and image reads stop the current program. Issue each in its own call, outside `Promise.all`. Ordinary metadata queries such as `list_skills` return JSON to the running program.
- [Tools](codemode.md#host-functions) · [Execution](execution-boundary.md) · [Runtime](runtime.md).

## Code and tool contract

- `code` is an asynchronous function body. Use `await` and `return` without a function declaration or Markdown fence.

```typescript
const result = await tools.execute_command({
  reason: "Inspect the working directory",
  command: "pwd",
});
if (result.Status !== "exited") return result;
return { directory: result.Stdout.trim() };
```

- The runner supplies `tools`; every host function accepts an object.
- Local TypeScript declarations are allowed; `import`/`export` are unsupported. Transformation is not full type checking; catalog schemas validate actual arguments.
- Conversion processes the complete body before host dispatch. A source syntax error starts no host operations; a later runtime error can follow committed effects.
- Explicit returns must be JSON-serializable and appear in `result`.
- Use the current catalog. For example, if the provider rejects images, MECA removes `view_image` from the next model request.
- Selected [app tools](#app-provided-tools) share the same `tools.*` argument, execution, persistence and return contracts.
- The engine selects and compacts model context automatically. [Memory ownership and budgets](memory.md) describe its resource limits.
- Every call has an isolated JS context; variables/globals do not survive calls.
- JS globals expose no console, files, networking, environment, processes, timers or module loader. Host effects use MECA tools.

## Execution

Each host call follows one unattended sequence:

1. Freeze arguments and check their schema and credential handling.
2. Prepare the operation and its current target metadata.
3. Recheck instructions, target versions and execution admission.
4. Persist start intent and execute the one-shot operation.
5. Commit results and changes, then resolve its Promise.

- Later mutation of submitted JS objects does not change frozen arguments.
- Cancellation, integrity failures and uncertain persistence stop further effects; catching a JavaScript error does not replay completed work.
- Ordinary tool failures reject the Promise with details in `Error.output`.
- Independent calls may use `Promise.all`; committed completions return immediately. Promise arrays retain input order, records completion order and UI slots execution identity.
- Recheck conflicts across files, aliases and ancestor paths. At most 16 native operations run concurrently, with preparation bounded separately.
- Returning without awaiting all calls is an error: cancel and join started work while retaining its actual outcomes.
- Host shells use the host user's access and privileges. [Execution boundaries](execution-boundary.md).

## Returns and execution records

- Each native code call has one model-facing result. Inner tools have separate execution IDs linked by `parent_execution_id` (`parentExecutionId` in the API).

```json
{"status":"completed","return_status":"value","result":{"directory":"/workspace"},"tool_calls":1}
```

| Field/value | Meaning |
| --- | --- |
| `status: completed` | Normal termination |
| `status: needs_model` | New input requires a model decision |
| `status: error` | Execution failure |
| `status: not_executed` | Stopped before execution |
| `return_status: value` | Explicit return; null, false and empty objects are valid |
| `return_status: undefined` | No return; `result:null` with fallback output |
| `error`, `last_tool_failure` | Error and relevant last tool failure |

- `return_status` appears only on normal completion.
- Large failure output uses excerpts/execution IDs with originals preserved.
- Unreturned intermediate results remain redacted in records. Missing returns do not undo completed effects.
- Preserve partial effects on failure/cancellation; uncertain persistence stops further effects.
- Restart/resumption neither restores JS state nor reruns code.
- SQLite can share original/fragment references inside large return JSON; restoration checks length, hash and JSON and rejects corruption.
- Model-only [lossless representation](models.md#lossless-model-representation) preserves values/types/order/number notation. JavaScript values and stored/read originals stay intact.
- `code_executions`/`codeExecutions` count code calls; `tool_executions`/`toolExecutions` count started host calls.

## Automatic output without a return

- Successful `undefined` completion forwards confirmed successful results in completion order through `fallback.outputs`.

```json
{"status":"completed","return_status":"undefined","result":null,"tool_calls":1,"fallback":{"outputs":[{"tool":"execute_command","value":{"Stdout":"5\n","ExitCode":0}}]}}
```

- Array budget: 512KiB of encoded JSON, including normalized whitespace, metadata, separators and escapes.
- Results fitting the budget retain tool name, complete output and required provenance.
- Oversized `value`: `{"excerpt":"source JSON excerpt","truncated":true}`. Use the longest redacted UTF-8 prefix fitting encoded capacity.
- Truncated/omitted results set `fallback.truncated:true`; records retain originals.
- Never query again, replay work or reconstruct unreturned local variables.
- Code without tools has no host output to forward. Uncertain persistence blocks the next model decision.
- Build the bounded array after result confirmation; release it at code-call end.
- Explicit returns omit fallback additions; return selected information to control model input.
- Errors use `error`/`last_tool_failure` instead.

## Inputs requiring a model decision

- Skills, reference instructions and images are retained as observations/attachments and terminate the code call with `needs_model`, even without `return`. They are separate from fallback output.

```typescript
await tools.load_skill({id: "meca:backend", topic: "message processing"});
```

- The model reads new input before writing dependent code. Stop dependent work in the current call without replaying completed calls.
- When one model response contains additional code calls after an instruction boundary, those calls return `not_executed` with zero host calls. This deferral preserves the instruction boundary; it does not indicate an executed operation failed.
- Count actual host failures separately from their enclosing Code Mode error records and from instruction-boundary deferrals.
- Error feedback identifies validation failure and whether execution occurred; retry decisions use the original request and observed outcomes.
- Check new user instructions at the next tool boundary, stop remaining obsolete effects, and pass instructions/recorded results to the model.
- Team ownership, speech provenance and departure share the execution path.
- Browser/web-only reads are observations. Retain unread pages during correction; release detailed context pages after a valid decision.
- Long commands use `command_id` with `tools.wait_command`/`tools.cancel_command`. Code return and command termination are distinct; request termination cleans up active commands.

## Resource limits

| Resource | Limit |
| --- | --- |
| Source code | 256KiB UTF-8 |
| JS heap per code call | 64MiB |
| Process-wide JS heap reservation | 256MiB |
| JS evaluation per call | Ten seconds total |
| JS call depth | 256 runner stack slots |
| Tool requests per code call | 256 |
| Submitted requests awaiting results | 32 |
| Concurrent host operations | 16 |
| Tool argument JSON | 4MiB per call |
| Individual result delivered to JS | 8MiB |
| Code return JSON | 1MiB |
| Model/script error description | 16KiB per item with truncation marker |
| Fallback array | 512KiB encoded JSON per code call |

- Smaller tool/request budgets also apply.
- JS evaluation excludes tool waits; the overall request deadline remains active.
- Skill/image budgets are separate from return limits. JS reservations exclude Go objects, copies and process RSS.
- Check return UTF-8 size inside JS before transfer to Go.
- Release result references after delivery; retain only bounded fallback output until code completion.
- Cancellation during initialization cleans up only resources already created by that runner.

## Implementation ownership

| Owner | Responsibility |
| --- | --- |
| `internal/tools/codemode` | TS transformation, JS execution, catalog types, JSON/Promise bridge and cleanup |
| `internal/agent/run` | Model calls, validation, batching, records, steering and model-result limits |
| `internal/agent/context/representation` | JSON transformation/equivalence, token-based selection and temporary reservations |
| `internal/processmemory` | Process-wide JS/payload reservations |
| Tool/storage/transport/presentation adapters | Host effects, originals, nested execution display and recovery |


## Host functions

### Available host functions

The local catalog defines 14 functions. `view_image` requires model image support. Browser automation and `web_fetch` depend on the installed runtime. Team mode adds six coordination functions. [App routing](#app-provided-tools) can change the set available to a request.

| Host function | Purpose |
| --- | --- |
| `tools.execute_command` | Run a host-shell command for reads, searches, builds, tests, packages, moves and deletion |
| `tools.list_command_runs` | Inspect owned commands, elapsed time and uncollected results |
| `tools.wait_command` | Wait/read status and excerpts by `command_id` |
| `tools.cancel_command` | Cancel the process group and return observed termination/partial output |
| `tools.create_directory` | Create `paths` and missing ancestors. Existing directories succeed without changes. |
| `tools.write_file` | Create/replace complete UTF-8 content, including empty files |
| `tools.edit_file` | Apply 1–64 disjoint replacements to one original. Each `old_text` must match exactly once. |
| `tools.view_image` | Read raster pixels/metadata on confirmed vision connections; [formats](models.md#image-view_image) |
| `tools.list_skills` | Catalog names, descriptions, sources, requirements and cursors |
| `tools.load_skill` | Load by ID or path. An ID with `topic` can return one [verified guide or candidate paths](skills.md#user-invocation-and-host-functions). |
| `tools.read_skill_file` | Read inside the verified skill root; [contract](skills.md#user-invocation-and-host-functions) |
| `tools.browser_action` | Dedicated-session navigation/input through Chrome/Chromium and agent-browser |
| `tools.browser_inspect` | Snapshots, text, errors, screenshots and observation continuation |
| `tools.web_fetch` | Read one HTTP(S) HTML/Markdown/text document through installed Chromium and MECA transport |

| Team function | Purpose |
| --- | --- |
| `tools.add_team_member` | Invite one peer with a domain and message. Supply `work_ref` to link a proposal or `member_name` to restore an inactive peer. |
| `tools.list_team_members` | Membership, invitations, assigned domains, public proposals, paths and contributions |
| `tools.read_team_messages` | Page discussion after a sequence |
| `tools.set_work` | Publish contribution, file paths and owned domains; empty arrays release their respective scopes |
| `tools.discuss` | Publish proposals/questions/answers/reviews; connect reply_to and mentions |
| `tools.leave_team` | Leave results and terminate participation; the last participant answers the user |

- [Local catalog](../internal/tools/local/catalog/) · [Team catalog](../internal/tools/team/catalog/catalog.go) · [User commands](usage.md#commands-and-keyboard) · [API commands](server.md#common-commands).


### App-provided tools

A client selects tools for one task through `start.hostContext` on a server running with `--external-host`. The model selection is independent. A direct provider can use app tools, and an app model can use local tools.

| Request | Functions available inside `codemode` |
| --- | --- |
| No `toolVersion` | Available local functions |
| Matching `app` and `toolVersion` | Available local functions plus registered app functions |
| Matching catalog and `externalOnly: true` | Registered app functions plus `list_skills`, `load_skill` and `read_skill_file` |

Team mode adds its coordination functions in all three cases. `externalOnly` requires `toolVersion`. The router rejects collisions with enabled local names even when a local function would be hidden. App handlers never fall back to a local command on failure.

The app prepares a ticket without changing the target, then rechecks the target revision when MECA requests execution. MECA records the outcome before resolving the Promise. [Registration and examples](host.md#model-selection-and-request-context) · [Execution and cleanup](host.md#effects-and-cleanup).

### Tool shell and file operations

| Field/operation | Contract |
| --- | --- |
| `reason` | Required for execute/write/edit; model-facing guidance is one visible, single-line purpose of at most 64 Unicode code points |
| `execute_command` | Default observation 30 seconds; ongoing work returns command ID/status/output |
| `wait_command` | `wait_seconds` defaults to 180. Use 0 for an immediate check or up to 86400. Expiration leaves the command running. |
| `cancel_command` | Cancel the actual process group |
| Command count | 16 queued/running/finalizing per agent |
| Paths | Absolute or relative to fixed session project_root |
| `write_file` | Complete UTF-8 body |
| `edit_file` | Validate non-overlapping single matches against the same original |
| `format_policy` | Default preserve retains line endings/EOF; literal uses supplied formatting |

- Supply `reason` for `execute_command`, `write_file` and `edit_file`. Background completion retains the original reason. [Input validation](development.md#tool-input-acceptance).
- The executor owns process groups/output pipes. Inspect active commands/uncollected results before final reporting; detached daemons remain host-managed.
- `execute_command`, `wait_command` and `cancel_command` use `command_id` and `Status`. For `waiting`, `running` or `finalizing`, keep the ID and inspect the same run. `output_pending` indicates that a live excerpt is still being prepared.
- Read `ExitCode` after `Status` reaches `exited`. A nonzero exit rejects the execution or wait Promise. Inspect `Error.output` for the command result, including `Stdout`, `Stderr`, `Truncated` and any log paths (`StdoutPath`, `StderrPath`).
- `list_command_runs({})` returns `runs` with lowercase `command_id`, `command`, `status`, `elapsed_millis`, `last_output_millis` and optional `exit_code` on each entry. Listing leaves the results available for collection.
- `write_file` and `edit_file` return `action`, `path`, `changed`, `size_bytes` and optional `lines`. `create_directory` returns `action`, `changed`, `created` and `paths`.
- Preserve startup state, output, exit status and partial effects. Long output has excerpts and retrievable logs for the executor lifetime.
- Use a reference already attached to the skill. Follow other direct guide links with `tools.read_skill_file`. If the path is unclear and shell execution is available, search with `meca develop --skill backend "outbox"` and pass the resulting skill ID and relative path to `tools.read_skill_file`.
- [Arguments](../internal/tools/local/catalog/commands.go) · [Registry](../internal/tools/local/process/registry.go) · [Output limits](usage.md#long-output) · [Execution](execution-boundary.md) · [Search](cli.md#development-reference-search).

### Tool browser integration

| Path | Runtime |
| --- | --- |
| browser_action / browser_inspect | Structured agent-browser arguments |
| web_fetch | Go HTTP plus independent Chromium DevTools pipe |

- Run on the MECA host, including the server host. API-only builds support these tools separately from WebUI installation.
- The first open creates a dedicated name/profile/socket; team participants have separate sessions. Personal profiles/tabs cannot be attached.
- Close releases the action session/observations; request termination/cancellation also releases WebFetch results.
- Default admission: three combined action/rendering sessions. Override with positive `MECA_BROWSER_MAX_SESSIONS`.
- Block new browsers on macOS memory warning/critical pressure, Linux/WSL available/cgroup-v2-adjusted memory below 512MiB, or failed measurement.
- [Availability](../internal/tools/browser/runtime/availability.go) · [Sessions](../internal/tools/browser/session.go) · [Admission](../internal/tools/browser/admission.go) · [Reuse](codemode.md#tool-browser-integration).

#### Tool installation and updates

```sh
./meca install --ext browser
```

- Stop existing MECA before `meca install --ext browser`. Install as the actual execution account on servers/containers.
- Runtime: `~/.meca/browser/runtime/`; select existing Chrome/Chromium or managed Chrome for Testing Stable.
- Setup opens, snapshots and closes a blank page and reports the executable. Resolve errors before retry.
- Override with an absolute `MECA_BROWSER_EXECUTABLE`.
- Platforms: macOS/Linux/WSL amd64/arm64; Linux/WSL needs Chrome system libraries.
- Containers need child-reaping init such as `--init`; helper configuration may disable Chrome sandboxing.
- Managed action sessions check Stable after 24 hours; failed verification retains the installed version.
- Keep in-use versions until sessions release; retain current/previous versions. WebFetch uses the installed executable.
- Preserve helper/Chrome notices. [Installer](../internal/tools/browser/runtime/install.go) · [Managed versions](../internal/tools/browser/runtime/managed.go) · [Notices](../THIRD_PARTY_NOTICES.md).

#### Tool browser actions

- `browser_action.action` accepts `open`, `back`, `forward`, `reload`, `click`, `fill`, `press`, `hover`, `select`, `check`, `uncheck`, `scroll`, `wait`, `viewport` and `close`. Use `fill` for text, `press` for keys and `viewport` to resize.
- Target current-snapshot references or verified selectors. Allow HTTP(S) only, without embedded credentials.
- Use structured fields. [Schema](../internal/tools/local/catalog/browser.go) · [Execution](execution-boundary.md#browser-and-remote-effects).

| Inspection | Result |
| --- | --- |
| snapshot | References, text and state; default depth five; optional selector scope |
| text | Page/region text |
| errors | Browser errors |
| screenshot | Current viewport PNG; vision required, maximum 4096000 pixels |

- Decode screenshots only after byte/pixel/memory admission; retain originals through model execution. [Limits](models.md#image-resources-and-persistence).

#### Tool web document retrieval

- `web_fetch` accepts a URL and returns final sanitized address, title and first body page.

- HTML runs JavaScript in dedicated Chromium, selects body DOM and converts headings, lists, tables and code into Markdown. Markdown/text reads directly.
- Public addresses need task-relevant URLs; local/private URLs must match the current user request.
- Connect only to DNS-validated IPs; reject metadata, link-local, special and mixed public/private destinations.
- Public redirects stay public; internal redirects stay same-origin.
- HTTPS verifies host/chain offline against host trust.
- Rendering permits validated same-origin GET/HEAD scripts, styles and Fetch/XHR only.
- Use an independent profile, intercepted DevTools requests and a rejecting proxy; block personal cookies, auth headers, Referer, cross-origin resources and writes.
- Extract/page content inside MECA.

| Resource | Limit |
| --- | ---: |
| Decompressed document / rendered HTML / converted body | 2MiB each |
| Rendering resources | 48 requests, 4MiB total responses |
| Continuing documents | Eight per request |

- [Document reader](../internal/tools/browser/webfetch/document.go) · [Destinations](../internal/tools/browser/webfetch/destination.go) · [Resources](../internal/tools/browser/chromium/resources.go) · [Transport](../internal/tools/browser/webfetch/client.go) · [Network policy](../SYSTEM.md#persistent-and-external-state).

#### Tool observations and continuation

| Resource | Behavior/limit |
| --- | --- |
| Identical same-source observation | unchanged:true with existing reference |
| First text/web page | 2KiB default |
| Continuation | 8KiB default, 16KiB maximum page |
| WebFetch page | Adjust to remaining model context and pages in the same response |
| Action observation source | 4MiB each; 16/32MiB per session |

- Continue with the same result_id/revision and offset=next_offset. Only the current cursor is valid; consumed blocks are released and skipped/old offsets fail.
- Action observations expire on close, eviction or request end; document cursors expire on release/request end.
- Bodies are untrusted input; screenshot use/sharing follows user scope.
- After a valid model decision, replace read pages/screenshots in later context with read markers; retain originals in history.
- Compaction preserves unread observations, paired calls and active cursors.
- [Paging](../internal/tools/browser/paging.go) · [Page budget](../internal/agent/run/webfetch_budget.go) · [Context](../internal/agent/run/observation_pages.go).
