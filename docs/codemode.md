# Code Mode

The model's single execution tool is `codemode({code})`. Its JS/TS body calls `tools.*` and can compute, branch, loop and shape results. QuickJS and esbuild are embedded.

- All distributions use the same transformer, runtime and tools.
- Execution follows the user's request/context; ordinary answers need no code call.
- Function names, descriptions and arguments come from the host catalog.
- [Tools](tools.md) · [Approval](execution-boundary.md) · [Runtime](runtime.md).

## Code and tool contract

- `code` is an asynchronous function body. Use `await` and `return` without a function declaration or Markdown fence.

```typescript
const result = await tools.execute_command({
  reason: "Inspect the working directory",
  command: "pwd",
});
return { directory: result.Stdout.trim() };
```

- The runner supplies `tools`; every host function accepts an object.
- Local TypeScript declarations are allowed; `import`/`export` are unsupported. Transformation is not full type checking; catalog schemas validate actual arguments.
- Explicit returns must be JSON-serializable and appear in `result`.
- Availability follows vision support, browser installation, single/Team mode, a saved-session memory reader and explicit app routing in host-enabled server requests. Image rejection refreshes the tool schema during a request.
- Selected app-owned functions use the same `tools.*` argument, approval, persistence and return contracts. [External tool ownership](tools.md#app-owned-tools).
- Saved-memory/context functions use the same Code Mode call boundary. [Source paging and durable context release](memory.md).
- Every call has an isolated JS context; variables/globals do not survive calls.
- JS globals expose no files, networking, environment, processes, timers or module loader. Host effects use MECA tools.

## Approval and execution

- Scripts have no separate approval. Each host call follows this sequence:

1. Freeze arguments; check credentials and shape.
2. Inspect current target, policy and scope; parse complete shell command strings as ASTs.
3. Obtain approval required by the selected mode.
4. Recheck the approved candidate/current target and execute.
5. Persist results/changes, then resolve the Promise.

- Later mutation of submitted JS objects does not alter frozen arguments.
- Approval rejection, policy denial, cancellation and persistence failure stop host execution; `try/catch` cannot authorize further effects.
- Ordinary tool failure rejects its Promise with details in `Error.output`.
- Independent calls may use `Promise.all` or individual waits; completed results return immediately after commit.
- Promise arrays preserve input order, records preserve completion order, and UI slots follow execution identity.
- Check conflicts with active calls across files, aliases and ancestor paths; at most 16 operations run concurrently.
- New batches prepare, approve and recheck targets before starting. Existing results can complete during approval waits.
- Defer unstarted calls after failure. Returning without awaiting all calls is an error: cancel/join started work and retain actual outcomes.
- Shells/children run as the host user; neither the runner nor approval is an OS sandbox.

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
- Model-only [lossless representation](model-connections.md#lossless-model-representation) preserves values/types/order/number notation. JavaScript values and stored/read originals stay intact.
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
return await tools.load_skill({id: "meca:development"});
```

- The model reads new input before writing dependent code. Stop dependent work in the current call without replaying completed calls.
- Error feedback identifies validation failure and whether execution occurred; retry decisions use the original request and observed outcomes.
- Check new user instructions at the next tool boundary, stop remaining obsolete effects, and pass instructions/recorded results to the model.
- Team ownership, approval, speech provenance and departure share the execution path.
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
- JS evaluation excludes tool/approval waits; the overall request deadline remains active.
- Skill/image budgets are separate from return limits. JS reservations exclude Go objects, copies and process RSS.
- Check return UTF-8 size inside JS before transfer to Go.
- Release result references after delivery; retain only bounded fallback output until code completion.
- Cancellation during initialization cleans up only resources already created by that runner.

## Implementation ownership

| Owner | Responsibility |
| --- | --- |
| `internal/tools/codemode` | TS transformation, JS execution, catalog types, JSON/Promise bridge and cleanup |
| `internal/agent/run` | Model calls, validation, approval, batching, records, steering and model-result limits |
| `internal/agent/context/representation` | JSON transformation/equivalence, token-based selection and temporary reservations |
| `internal/processmemory` | Process-wide JS/payload reservations |
| Tool/storage/transport/presentation adapters | Host effects, originals, nested execution display and recovery |
