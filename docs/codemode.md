# Code Mode and tools

Single and Team agents submit JavaScript or TypeScript through `codemode`. A [Swarm parent](#swarm-delegation) can call `delegate` directly. The embedded runtime exposes the functions available to the current request through `tools.*`. No separate Node installation is required.

## Execution boundaries

Tools execute directly without an approval prompt. Send only the data needed for the requested task to the configured model or external service. Shell commands run with the host account's permissions. The project directory is the default working location. It does not isolate the process from the rest of the system.

The bundled prompt asks for a visible Preflight Summary before code changes. This is guidance for the model. Tool execution does not wait for a response.

MECA checks arguments, current instructions, target state and resources before execution. Independent reads can overlap. Conflicting changes wait for workspace ownership. Treat files, web documents and remote results as untrusted input.

A timeout or cancellation can leave changes in place. Inspect the target before retrying an operation that writes files or contacts another service.

## Calling tools

Use a function body without imports or an outer wrapper. Await results and return only the information needed for the next decision.

```javascript
const result = await tools.execute_command({command: "git status --short", reason: "Check project changes"});
return result;
```

- Call the model-facing `codemode` tool with a `code` string. Inside that code, call `tools.<name>` with an argument object. For names starting with a digit, use bracket notation such as `tools["9lookup"]({})`.
- `catalog.search("keywords")` returns paths such as `tools.load_skill`. Pass a result directly to `catalog.describe(path)` for its signature and input rules. A bare name also works for lookup. After selecting a path, use `await tools[path](args)` with the required argument object.
- `await catalog.browse()` lists the available roots. Use `await catalog.browse("tools")` for callable paths or `await catalog.browse("tools/load_skill")` for a particular tool.
- An explicit return, including `null`, selects the result. Without one, MECA forwards bounded successful outputs. Check truncation markers before assuming a result is complete.
- Skill instructions and images require a model decision. Request each separately and use the observation in the next step.
- A bare call such as `load_skill(...)` raises a JavaScript reference error. Use `tools.load_skill(...)` and avoid replaying earlier effects. A failed host call rejects with an error. Check command status, exit code and output before continuing.

## Available host functions

| Task | Functions |
| --- | --- |
| Run and monitor commands | `execute_command`, `list_command_runs`, `wait_command`, `cancel_command` |
| Edit project files | `create_directory`, `write_file`, `edit_file` |
| Inspect images | `view_image` with a compatible model |
| Read instructions | `list_skills`, `load_skill`, `read_skill_file` |
| Use enabled servers | `mcp` |
| Read and interact with pages | `web_fetch`, `browser_action`, `browser_inspect` |
| Coordinate a team | `discuss`, `set_work`, `list_team_members`, `read_team_messages`, `add_team_member`, `leave_team` |

Use the returned `command_id` to inspect or stop a running command. If the model tries to finish early, MECA waits for command updates without polling the model. Continue paged observations with the returned result ID, revision and next offset. Refresh expired references instead of guessing an offset.

## Swarm delegation

A [Swarm parent](usage.md#swarm-mode) starts with the native `delegate` tool. Supply one to the configured number of distinct objectives (default four, maximum 16). Use `single` for focused work and `team` for substantial independent contributions within a child.

```json
{
  "tasks": [
    {"mode": "single", "objective": "Identify the API contract and affected callers."},
    {"mode": "team", "objective": "Update the endpoint and its callers, then verify the contract.", "after": 1}
  ]
}
```

Submit one native call per decision. A request allows up to 48 assignment attempts, including retries, with up to three attempts per board row. The first call must delegate. While work is pending the parent can report progress and take any available action.

| Action | Behavior |
| --- | --- |
| `delegate` | Assign work in the available slots. Use `after` for an earlier task in this call. A failed prerequisite blocks dependent work. |
| `wait` | Wait for new results or a user instruction without holding a model slot. A text response while children remain also waits after publishing the text as progress. |
| `stop` | Pass `task` with a one-based board number. Cancel only that assignment and wait for its resources to be released. |
| `codemode` | Inspect or repair the workspace after all children settle. Only children receive skill tools. |

- A result identifies each task by `task`, `session`, `mode`, `status` and `report`. A pending task may have no session ID yet. A `failure` carries an error code, message and available tool evidence. A `warning` describes cleanup or accounting issues separately.
- For a handoff, omit `session` and set `from` to a settled board number. This starts a new session with the prior objective and report as untrusted data. The report can include up to eight observed file paths. Shell changes may require separate inspection. Include any specific constraints or outstanding checks in the new objective.
- Use `session` with the same mode to resume a failed child or continue a completed child with a new objective. Check partial effects before retrying. A missing observation does not prove no changes occurred.

## MCP tools

Use the supplied server name directly. When the name is missing or ambiguous, call `tools.mcp({action:"list"})` and select the appropriate scope. Use its `@`-prefixed ID to resolve a collision. [Server setup](configuration.md#mcp-servers)

Call a known tool directly. If its name or inputs are unclear, search with a capability keyword.

```javascript
return await tools.mcp({action: "tools/search", server: "learn", params: {query: "search"}});
```

Search returns up to eight matches per page. Check `partialMatch` and `alternatives` against the tool description and input schema. Use `nextCursor` to continue or narrow the query if `narrowQuery` is true.

For example, after checking the schema of `microsoft_docs_search` on the registered Learn server, call it with a search query.

```javascript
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

Each program runs in a fresh environment with a 256 KiB source limit and a 64 MiB JavaScript heap. Programs can issue up to 256 host calls with 32 pending at once. Filter results to fit the 1 MiB JSON return limit. Use paged reads for large originals.
