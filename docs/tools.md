# Tools and engine integration

The model invokes `tools.*` inside `codemode`. Every distribution, interface and provider shares argument, approval, execution and persistence contracts.

- [Runtime](runtime.md) · [Execution boundaries](execution-boundary.md).

## Tool catalog

- Availability follows model capabilities, installation, team mode and explicitly selected external tool routing.

| Host function | Purpose |
| --- | --- |
| `tools.execute_command` | Run a host-shell command for reads, searches, builds, tests, packages, moves and deletion |
| `tools.list_command_runs` | Inspect owned commands, elapsed time and uncollected results |
| `tools.wait_command` | Wait/read status and excerpts by `command_id` |
| `tools.cancel_command` | Cancel the process group and return observed termination/partial output |
| `tools.create_directory` | Create `paths` and missing ancestors |
| `tools.write_file` | Create/replace complete UTF-8 content, including empty files |
| `tools.edit_file` | Apply non-overlapping edits against one original; each old text must match once |
| `tools.view_image` | Read raster pixels/metadata on confirmed vision connections; [formats](images.md#view_image) |
| `tools.list_skills` | Catalog names, descriptions, sources, requirements and cursors |
| `tools.load_skill` | Load instructions/revision by ID or path |
| `tools.read_skill_file` | Read inside the verified skill root; [contract](skills.md#user-invocation-and-host-functions) |
| `tools.browser_action` | Dedicated-session navigation/input through Chrome/Chromium and agent-browser |
| `tools.browser_inspect` | Snapshots, text, errors, screenshots and observation continuation |
| `tools.web_fetch` | Read one HTTP(S) HTML/Markdown/text document through installed Chromium and MECA transport |
| `tools.search_memory` | Search saved conversation experience in the current session; return short passages and source sequences |
| `tools.read_memory` | Read a bounded passage from a saved memory source, with a continuation offset |
| `tools.context_status` | Inspect context, time, model-call and process-memory observations and releasable Code Mode results |
| `tools.release_context` | Remove selected completed Code Mode result bodies from future model input while retaining saved originals |
| `tools.add_team_member` | Invite one peer with a public domain/message; optionally refer to a proposal with work_ref or restore a departed member by name |
| `tools.list_team_members` | Membership, invitations, assigned domains, public proposals, paths and contributions |
| `tools.read_team_messages` | Page discussion after a sequence |
| `tools.set_work` | Publish contribution, file paths and owned domains; empty arrays release their respective scopes |
| `tools.discuss` | Publish proposals/questions/answers/reviews; connect reply_to and mentions |
| `tools.leave_team` | Leave results and terminate participation; the last participant answers the user |

- [Local catalog](../internal/tools/local/catalog/) · [Team catalog](../internal/tools/team/catalog/catalog.go) · [User commands](usage.md#commands-and-keyboard) · [API commands](server.md#common-commands).

- Memory tools are request-owned and available with a saved session in direct and external-host execution. [Memory scope, arguments, source coordinates and limits](memory.md) belong to their runtime contract.

## Core registration and execution

1. Select names, descriptions, object schemas and effects from local, Team, request-owned memory and explicitly selected external catalogs.
2. `internal/tools/codemode` generates TypeScript specifications and registers only `codemode` with the provider.
3. Provider adapters deliver complete code calls to the embedded transformer/runner.
4. `internal/agent/run` validates, prepares, approves, rechecks and executes.
5. Commit original results/state before resolving JS Promises; model input uses explicit return, fallback and needs-model contracts.

- Scripts have no separate approval. Shell ASTs inspect actual strings; parallel calls check active-work conflicts.
- [Code Mode](codemode.md) · [Tool contracts](../internal/agent/tool/) · [Preparation](../internal/tools/local/prepare.go) · [Execution](../internal/agent/run/execute.go).

## App-owned tools

In `server`/`full`, an app registered through `--external-host` can supply tool definitions and prepared executions. `start.hostContext` selects the app and catalog version for that request.

- External names are bound to the selected catalog and do not fall back to local effects when unavailable.
- Definitions become `tools.*` functions inside the same `codemode` execution contract. Arguments, approval bindings, result persistence and cancellation remain with the engine.
- The app rechecks its target/revision before an effect and owns app permissions and long-lived services.
- `externalOnly` retains local skill readers, saved-session memory tools and the selected external tools; ordinary local effect tools are excluded.
- [Registration, wire values and limits](host.md) · [Approval boundary](execution-boundary.md#external-app-effects).

## Adding and verifying tools

| Concern | Owner |
| --- | --- |
| Name, description, schema, effects | Owning local, Team, memory or external catalog |
| Code Mode types and argument validation | Same catalog schema; [parser](../internal/tools/local/catalog/arguments.go) |
| Local effects/candidates | `internal/tools/local`, concrete adapters and Prepare |
| Collaboration | [Team executor](../internal/tools/team/executor.go) |
| Saved-memory/context operations | [Memory catalog](../internal/agent/memory/tools.go) and [runtime preparation](../internal/agent/run/prepare_execution.go) |
| Wire format | Provider adapter |

- Verify per-request availability, malformed input, changed approved targets, call/result identity, failure, cancellation and cleanup. [Commands](development.md#change-verification).

## Shell and file operations

| Field/operation | Contract |
| --- | --- |
| `reason` | Required for execute/write/edit; one visible, single-line purpose, at most 64 characters |
| `execute_command` | Default observation 30 seconds; ongoing work returns command ID/status/output |
| `wait_command` | Default 180 seconds; continue with the same ID after expiry |
| `cancel_command` | Cancel the actual process group |
| Command count | 16 queued/running/finalizing per agent |
| Paths | Absolute or relative to fixed session project_root |
| `write_file` | Complete UTF-8 body |
| `edit_file` | Validate non-overlapping single matches against the same original |
| `format_policy` | Default preserve retains line endings/EOF; literal uses supplied formatting |

- Each call has one reason independent of JSON key order; background completion retains it.
- The executor owns process groups/output pipes. Inspect active commands/uncollected results before final reporting; detached daemons remain host-managed.
- Case-sensitive results: `command_id`, `Status`, `Stdout`, `Stderr`, `ExitCode`, `Truncated`, `StdoutPath`, `StderrPath`.
- Confirm termination before interpreting exit codes; explicitly return decision-relevant results.
- Preserve startup state, output, exit status and partial effects. Long output has excerpts and retrievable logs for the executor lifetime.
- Search development references with `meca develop`, then read under the same skill ID.
- [Arguments](../internal/tools/local/catalog/commands.go) · [Registry](../internal/tools/local/process/registry.go) · [Output limits](usage.md#long-output) · [Approval](execution-boundary.md) · [Search](cli.md#development-reference-search).

## Browser integration

| Path | Runtime |
| --- | --- |
| browser_action / browser_inspect | Structured agent-browser arguments |
| web_fetch | Go HTTP plus independent Chromium DevTools pipe |

- Run on the MECA host, including the server host. API-only builds support these tools separately from WebUI installation.
- The first open creates a dedicated name/profile/socket; team participants have separate sessions. Personal profiles/tabs cannot be attached.
- Close releases the action session/observations; request termination/cancellation also releases WebFetch results.
- Default admission: three combined action/rendering sessions. Override with positive `MECA_BROWSER_MAX_SESSIONS`.
- Block new browsers on macOS memory warning/critical pressure, Linux/WSL available/cgroup-v2-adjusted memory below 512MiB, or failed measurement.
- [Availability](../internal/tools/browser/runtime/availability.go) · [Sessions](../internal/tools/browser/session.go) · [Admission](../internal/tools/browser/admission.go) · [Reuse](optimization-strategies.md#browser-observations-and-sessions).

### Installation and updates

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

### Browser actions

- Support open, back/forward, reload, click, type, key, hover, select/check, scroll, wait, resize and close.
- Target current-snapshot references or verified selectors. Allow HTTP(S) only, without embedded credentials.
- Use structured fields. [Schema](../internal/tools/local/catalog/browser.go) · [Approval](execution-boundary.md#browser-action-approval).

| Inspection | Result |
| --- | --- |
| snapshot | References, text and state; default depth five; optional selector scope |
| text | Page/region text |
| errors | Browser errors |
| screenshot | Current viewport PNG; vision required, maximum 4096000 pixels |

- Decode screenshots only after byte/pixel/memory admission; retain originals through model execution. [Limits](images.md#resources-and-persistence).

### Web document retrieval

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

- [Document reader](../internal/tools/browser/webfetch/document.go) · [Destinations](../internal/tools/browser/webfetch/destination.go) · [Resources](../internal/tools/browser/chromium/resources.go) · [Transport](../internal/tools/browser/webfetch/client.go) · [Network policy](../SYSTEM.md#network-use-and-data-transfer).

### Observations and continuation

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
