# Skills

Skills are `SKILL.md` instructions read and applied by the agent. All distributions share discovery and instruction reading.

- API clients use `listSkills`, `suggestSkills`, `getSkill` and `readSkillFile`; include `#skill-name` in `start.text` for explicit invocation.
- [Bundled skills](skills.md#bundled-library) · [Common commands](server.md#common-commands).

## Quick start

```text
!skills
#review Review the changes.
```

- Browse with `!skills`; invoke with `#skill-name`. `review` is the user skill in the example below.

## Discovery locations

| Priority | Path |
| --- | --- |
| 1 | `<project_root>/.agents/skills/<name>/SKILL.md` |
| 2 | `~/.meca/skills/<name>/SKILL.md` |
| 3 | `~/.agents/skills/<name>/SKILL.md` |

- Use the session's fixed `project_root`, independent of shell `cd`.
- Inspect direct child skill directories. Deduplicate links to the same real directory; equal content in separate directories remains separate.

## Adding skills

1. Create `<name>/` under the appropriate discovery root.
2. Write usage conditions/instructions in `SKILL.md`; split long references into relative-linked files.
3. Check the list, diagnostics and preview with `!skills`, then use the skill in a request.

```sh
mkdir -p .agents/skills/review
```

### File format

```text
.agents/skills/review/
  SKILL.md
  references/checklist.md
  scripts/check.sh
  assets/example.png
```

```markdown
---
name: review
description: Review changed code for correctness and failure handling.
---
- Identify the purpose and callers, then read references/checklist.md.
- Report observed results separately from unverified behavior.
```

| Field/policy | Requirement |
| --- | --- |
| `name` | Actual directory name; 1–64 lowercase alphanumeric/hyphen characters; no leading, trailing or repeated hyphens |
| `description` | Nonempty string, at most 1024 characters |
| `compatibility` | Optional string, at most 500 characters; included in requirements and revision |
| `disable-model-invocation: true` | Restrict automatic body loading |
| `agents/openai.yaml` → `policy.allow_implicit_invocation: false` | Restrict automatic body loading |

- Require `SKILL.md` with YAML `name` and `description`.
- Reject duplicate keys, wrong types, excessive nesting, aliases and invalid UTF-8. Invalid files appear in diagnostics while valid skills remain available.
- Manual-only skills still support explicit invocation and preview.
- Unsupported execution extensions (`hooks`, `context`, `allowed-tools`) produce warnings. Skills never expand access.

## User invocation and host functions

Default prompts require reading `meca:development` before creating, modifying, reviewing, debugging or validating code/scripts when skill functions are available. This includes inline code, temporary scripts and tests in any language. Each participant needs the instruction body in its own context and may reuse an already supplied body; a teammate's read report does not provide it. Reading guidance never expands the user's requested scope.

- TUI: `!skills`, `Enter` for preview, `PgUp/PgDn` for navigation.
- `#` autocomplete inserts with `Enter`/`Tab`; WebUI also offers the `+` menu.
- `#review` loads the highest-priority match before the first model decision; read failure prevents task startup.
- Explicit sources: `#project:review`, `#meca:review`, `#shared:review`. Numeric names require a source.
- Ignore mentions inside code, quotes, URLs and escapes, and issue references such as `#123`.
- Symlink installations use the listed `name`, even if their folder name differs. Subsequent reads use the returned `id`.

| Host function inside `codemode` | Behavior |
| --- | --- |
| `tools.list_skills` | Metadata, requirements, source, manual-only state and warnings; cursor/limit paging |
| `tools.load_skill` | Load by either ID or directory/`SKILL.md` path |
| `tools.read_skill_file` | Read a skill-relative path; continue with the resource's revision and next offset |

```javascript
return await tools.list_skills({limit: 16});
```

- Read the selected body in the next code call:

```javascript
await tools.load_skill({id: "meca:development"});
```

- Path reads use `tools.load_skill({path: "..."})`; relative paths use `project_root`, `~/` uses the execution account's home.
- Instructions, reference text and supported images use `needs_model`; inspect them before writing follow-up code.
- Calls do not share variables. Supply known IDs/paths explicitly and reuse instructions already received within the current request.
- Reading a script leaves it unexecuted. Running it locally requires `tools.execute_command` and the script’s runtime. With [`externalOnly`](codemode.md#app-provided-tools), the three skill readers remain available. Use the skill’s topic map and `tools.read_skill_file` to navigate references.
- Resolve relative links from the containing document, then pass a skill-root path: `references/ui.md` + `ui/layout-map.md` becomes `references/ui/layout-map.md`.

| Read state | Behavior |
| --- | --- |
| First catalog page | New metadata snapshot |
| Later pages | Cursor bound to read scope and redaction revision |
| Expired/evicted cursor | Restart with empty cursor; `!skills` retries once |
| Body/resource read | Recheck current file and access policy |
| Evicted path registration | Reload the original path |
| Manual-only resource | Allowed for the explicitly invoking request |
| Unsupported vision, other binary or server resource request | Metadata only |

- Text paging starts at `offset:0` without revision. Continue `next_offset > 0` with the same ID/path and the **resource result's revision**; zero/absent next offset ends paging.
- Identity, size, modification/change time or redaction revision changes require restarting at the first page.
- Body and resource revisions are distinct API-generated values; do not author them in skill files.
- [Code Mode](codemode.md) · [Schemas](codemode.md#execution) · [Paging](skills.md#limits-and-security).

## Context and records

- Preserve bodies in messages, tool results and events. Instructions read in the current request survive compaction; do not duplicate an original still in context.
- Keep the latest read per skill ID: reuse equal revisions, replace changed ones.
- Reference text is keyed by file/revision/offset; a new revision drops earlier pages.
- Automatic reads exceeding retention fail; source audit history remains separate. New requests do not automatically inherit auxiliary instruction state.
- Explicit mentions can supply instruction bodies to team participants. Each participant follows the [default reading policy](skills.md#user-invocation-and-host-functions) in its own context; another participant's report is not the instruction body.
- File edits affect future reads, not already returned bodies.
- Public read records expose ID, name, source and revision; `getSkill`/`tools.load_skill` retrieve current bodies.
- Conversation backup does not include entire skill reference directories.

## Limits and security

| Resource | Limit |
| --- | --- |
| Frontmatter / optional invocation policy | 64KiB each |
| Complete `SKILL.md` | 256KiB |
| Catalog page | 32 entries, about 16KiB; bounded diagnostics |
| Discovery | 4096 directory entries across roots; 8MiB metadata |
| Reference text page | 64KiB; source-byte `next_offset` |
| Path registrations | 128 per reader; 512KiB of paths |
| Catalog snapshots | Eight / 8MiB per reader; 64-byte cursor valid for two minutes |
| Current-request instructions/reference text | 8MiB total |

- Model context budgets also apply; overflow is an error.
- Redact credentials spanning page boundaries.
- Skill-directory symlinks are allowed; resources must resolve within the verified real root.
- Reject protected-path bypass, special files and root escapes. Private-state permission is limited to skill reads.
- Back up personal skills separately. [Execution boundaries](execution-boundary.md) · [Removal](cli.md#uninstall).


## Bundled library

### Bundled distribution and initialization

| Trigger | Behavior |
| --- | --- |
| Ordinary startup | Publish missing bundled files only |
| Installation or upgrade | Refresh bundled instructions, references, scripts and assets, including edited bundled files |
| Identical content and permissions | Skip writes |

- Preserve personal skills and extra resources outside the manifest.
- Use directories `0700`, files `0600` and atomic file replacement.
- Reject symlinks and non-regular destinations.
- [Initialization](../internal/config/bootstrap/skills.go) · [Refresh](../internal/config/bootstrap/refresh_skills.go).

### Bundled development guidance and references

- `#development` supports explanation, comparison, guided work or implementation according to the request. Single-agent and team execution share its instructions.

| Decision | Owner |
| --- | --- |
| Responsibilities, patterns, state and resource ownership | [Patterns](../internal/config/bootstrap/defaults/development/references/patterns.md) |
| DP, graphs, range queries, strings, data structures and optimization | [Algorithms](../internal/config/bootstrap/defaults/development/references/algorithms.md) |
| User flows, records, permissions and acceptance criteria | [Applications](../internal/config/bootstrap/defaults/development/references/applications.md) |
| Components, interaction, accessibility, motion and browser verification | [UI](../internal/config/bootstrap/defaults/development/references/ui.md) |
| Databases, transactions, APIs, diagnostics, security, search and recovery | [Backend](../internal/config/bootstrap/defaults/development/references/backend.md) |
| Domain boundaries, shared specifications and integration | [Team workflow](../internal/config/bootstrap/defaults/development/references/team-workflow.md) |
| Environment, operation, lifetime and delivery verification | [Serviceability](../internal/config/bootstrap/defaults/development/references/serviceability.md) |

- Application references cover administration, AI workspaces, booking/calendars, collaborative documents, commerce, content/media, support, file sharing, forms, forums, learning, messaging, offline work, projects, reporting and social feeds.
- UI references include components, layouts, visual systems and local examples.
- Backend references connect command transactions, read models, workflow and failure/concurrency checks.
- Algorithm references cover lookup, snapshots, expiry, aggregation, large sorting, dependencies, allocation, budgets, variable-height lists and incremental parsing.
- Each reference links use conditions, structure, ownership, updates, cost and verification. Shared workflow and TDD guidance live in the skill body.
- [Choose an algorithm case](../internal/config/bootstrap/defaults/development/references/algorithms.md#start-from-the-observed-work).

### Bundled distributed resources

- Navigation depth: body, discipline guide, relevant map, selected reference; at most four levels.
- Reuse resources read for the same request.
- Authoring budgets: explanatory Markdown at most 8KiB per file; code/media at most 1MiB, preferably 512KiB.
- Runtime reads follow [skill API limits](skills.md#limits-and-security).
- Bundled content includes local examples, diagnostic scripts and notices.
- [Browser checks](../internal/config/bootstrap/defaults/development/references/ui/browser-tools.md) · [Attribution](../internal/config/bootstrap/defaults/development/NOTICE.md).
