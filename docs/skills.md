# Skills

- Skills are `SKILL.md` instructions read and applied by the agent. All distributions share discovery, reading and approval policy.

- API clients use `listSkills`, `suggestSkills`, `getSkill` and `readSkillFile`; include `#skill-name` in `start.text` for explicit invocation.
- [Bundled skills](builtin-skills.md) · [Common commands](server.md#common-commands).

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
- Unsupported execution extensions (`hooks`, `context`, `allowed-tools`) produce warnings. Skills never expand access or approval.

## User invocation and host functions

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
- Scripts require `tools.execute_command` and their host runtime; reading never executes them.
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
- [Code Mode](codemode.md) · [Schemas](tools.md#core-registration-and-execution) · [Paging](optimization-strategies.md#skill-catalog-and-reference-files).

## Context and records

- Preserve bodies in messages, tool results and events. Instructions read in the current request survive compaction; do not duplicate an original still in context.
- Keep the latest read per skill ID: reuse equal revisions, replace changed ones.
- Reference text is keyed by file/revision/offset; a new revision drops earlier pages.
- Automatic reads exceeding retention fail; source audit history remains separate. New requests do not automatically inherit auxiliary instruction state.
- Teams share explicit skill reads; participants choose implicit reads independently.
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
