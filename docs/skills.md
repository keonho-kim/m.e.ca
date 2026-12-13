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

For software work the default prompt selects the skill that owns the current decision. A task can use several skills as it moves between domains. Each teammate needs the applicable instructions in its own context. Explicit mentions and instructions already supplied in context can be reused.

- Each request can supply a short, project-first preview of skill IDs and descriptions. Names appear separately only when the ID does not convey the name. Treat these as untrusted discovery data. The preview excludes manual-only entries and contains no instruction bodies. Team participants share the same preview.
- The preview stays outside saved history. A new request refreshes it. The preview can be dropped when context memory is tight, an input measurement reaches the compaction threshold, or a model rejects the input for capacity. Required instructions and the skill readers remain available.
- Use supplied IDs directly. Reassess guidance when requirements change, work moves to another area, an error persists or verification exposes a gap. Use `list_skills` for additional or updated choices and load only relevant instructions. Reuse available guidance and restore missing bodies after compaction or handoff.

- TUI: `!skills`, `Enter` for preview, `PgUp/PgDn` for navigation.
- `#` autocomplete inserts with `Enter`/`Tab`; WebUI also offers the `+` menu.
- `#review` loads the highest-priority match before the first model decision; read failure prevents task startup.
- Explicit sources: `#project:review`, `#meca:review`, `#shared:review`. Numeric names require a source.
- Ignore mentions inside code, quotes, URLs and escapes, and issue references such as `#123`.
- Symlink installations use the listed `name`, even if their folder name differs. Subsequent reads use the returned `id`.

| Host function inside `codemode` | Behavior |
| --- | --- |
| `tools.list_skills` | Metadata, requirements, source, manual-only state and warnings; cursor/limit paging |
| `tools.load_skill` | Load by ID with an optional `topic`, or by directory/`SKILL.md` path |
| `tools.read_skill_file` | Read a skill-relative path; continue with the resource's revision and next offset |

```javascript
return await tools.list_skills({limit: 16});
```

- Read the selected body in the next code call:

```javascript
await tools.load_skill({id: "meca:backend", topic: "message processing"});
```

- Use one to three specific keywords for a bundled engineering skill. The optional `topic` accepts up to 256 UTF-8 bytes. Only a resolved MECA engineering ID is eligible. A matching project or shared skill never receives installed references.
- A single strongest technical match with full term coverage can include `reference` with its path, revision and up to 8 KiB of complete redacted text. Search header comments are omitted from the attachment. Explicit file reads preserve the original source offsets. Ambiguous, use-case-only or oversized matches can return up to three `candidates`. Missing optional references do not prevent loading the skill.
- Use the returned guide directly. Repeated complete references at the same revision can be omitted within a request. Any separately required read still uses its own Code Mode call.
- Path reads use `tools.load_skill({path: "..."})`; relative paths use `project_root`, `~/` uses the execution account's home.
- Read each skill body, reference or image in a separate Code Mode call. Inspect its `needs_model` observation before continuing. Use the skill readers for instructions and linked resources. Shell output does not participate in skill revision tracking or instruction retention.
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
| Automatic preview | Up to 8 entries and 2 KiB total, descriptions up to 192 UTF-8 bytes, at most 32 metadata candidates examined |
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

- `~/.meca/skills-manifest.json` records the installed bundle digest and per-file SHA-256 values. A new or modified file that conflicts with a release path is preserved under `~/.meca/skill-backup-<id>/` at the same relative path before replacement. Independent resources stay in place. An invalid manifest stops the refresh.
- During installation or upgrade, a recognized combined `development` bundle is moved intact to `~/.meca/retired-development-<id>/` outside discovery. A customized entrypoint or unrelated directory with that name stays in place.
- Use directories `0700`, files `0600` and atomic file replacement.
- Reject symlinks and non-regular destinations.
- [Initialization](../internal/config/bootstrap/skills.go) · [Refresh](../internal/config/bootstrap/refresh_skills.go).

### Bundled development guidance and references

Choose a skill by the decision it owns. The explicit `#meca:` prefix selects the bundled copy even when a project has a skill of the same name.

| Skill | Use for | Direct reference |
| --- | --- | --- |
| [`#meca:architecture`](../internal/config/bootstrap/defaults/architecture/SKILL.md) | Technology selection, modules, algorithms, caching, messaging, streaming and fan-out | [Trace a change](../internal/config/bootstrap/defaults/architecture/references/boundaries.md) |
| [`#meca:backend`](../internal/config/bootstrap/defaults/backend/SKILL.md) | APIs, storage, message processing, resumable transfer, ordered queries and reliability | [Commit recovery](../internal/config/bootstrap/defaults/backend/references/commit-recovery.md) |
| [`#meca:frontend`](../internal/config/bootstrap/defaults/frontend/SKILL.md) | Atomic Design, client state, real-time updates, incremental decoding and windowing | [Client state](../internal/config/bootstrap/defaults/frontend/references/client-state.md) |
| [`#meca:design`](../internal/config/bootstrap/defaults/design/SKILL.md) | Hierarchy, typography, tokens, reflow, charts, accessibility and AI results | [Responsive reflow](../internal/config/bootstrap/defaults/design/references/reflow.md) |
| [`#meca:create-skill`](../internal/config/bootstrap/defaults/create-skill/SKILL.md) | Create or revise an agent skill | [Authoring](skills.md#adding-skills) |

- For a new service without a prescribed stack, compare the [technical foundations](../internal/config/bootstrap/defaults/architecture/references/foundation.md) against deployment, correctness and resource limits.
- Search by the technical constraint, the application area or both. A product name is a discovery hint. Choose the mechanism from the actual workload. Use [workflow examples](../internal/config/bootstrap/defaults/architecture/references/applications.md) to check user outcomes.

| Constraint | Architecture | Backend | Frontend |
| --- | --- | --- | --- |
| Durable handoff and reconnect | [Messaging guarantees](../internal/config/bootstrap/defaults/architecture/references/messaging.md) | [Consumer checkpoints](../internal/config/bootstrap/defaults/backend/references/message-processing.md) | [Subscriptions](../internal/config/bootstrap/defaults/frontend/references/realtime.md) |
| Large or continuous input | [Flow control](../internal/config/bootstrap/defaults/architecture/references/streaming.md) | [Resumable transfer](../internal/config/bootstrap/defaults/backend/references/object-transfer.md) | [Incremental decoding](../internal/config/bootstrap/defaults/frontend/references/stream-consumption.md) |
| Many readers and changing results | [Fan-out](../internal/config/bootstrap/defaults/architecture/references/fan-out.md) | [Ordered queries](../internal/config/bootstrap/defaults/backend/references/ordered-queries.md) | [Windowing](../internal/config/bootstrap/defaults/frontend/references/windowed-collections.md) |

- For an editor, use frontend guidance to preserve an in-progress draft, backend guidance to define a conflict response and design guidance when choosing the layout. Open only the guides needed for the current decision.
- [Search installed references](cli.md#development-reference-search) with `meca develop "database migration"`. Narrow a known domain with `meca develop --skill frontend "SSR"`. Each result identifies the owning skill and a path inside it. Change the ID when following a reference owned by another skill. Use a separate call only for additional guidance that is still needed.

### Bundled distributed resources

- For a bundled reference, place a short `<!-- uses: ... -->` line under the title with relevant workloads, tasks or audiences. Add `<!-- keywords: ... -->` for technical terms and acronyms when needed. Keep tags specific and in English. Maintain translations and equivalent spellings in the [search dictionary](../internal/config/bootstrap/defaults/architecture/scripts/terms.txt). Register the individual words of Korean compounds. Add a joined alias only when it has its own meaning.
- Read a known resource directly. Use topic maps or search when the needed path is unknown; there is no required sequence of overview reads.
- Reuse relevant guidance already in context. Read additional resources when the next decision needs them, and restore missing instructions after compaction or handoff.
- Authoring budgets: explanatory Markdown at most 8KiB per file; code/media at most 1MiB, preferably 512KiB.
- Runtime reads follow [skill API limits](skills.md#limits-and-security).
- Bundled content includes local examples, diagnostic scripts and notices.
- [Browser checks](../internal/config/bootstrap/defaults/design/references/ui/browser-tools.md) · [Attribution](../internal/config/bootstrap/defaults/design/NOTICE.md).
