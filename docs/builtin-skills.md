# Bundled skills

All distributions install the same skills in `~/.meca/skills/`; TUI, WebUI and API readers share the [skill contract](skills.md).

| Invocation | Purpose | Source |
| --- | --- | --- |
| `#development` | Engineering judgment, patterns, algorithms, optimization, applications, UI, backend and verification | [SKILL.md](../internal/config/bootstrap/defaults/development/SKILL.md) |
| `#create-skill` | Skill authoring and reference organization | [SKILL.md](../internal/config/bootstrap/defaults/create-skill/SKILL.md) |

## Distribution and initialization

| Trigger | Behavior |
| --- | --- |
| Ordinary startup | Publish missing bundled files only |
| Installation or upgrade | Refresh bundled instructions, references, scripts and assets, including edited bundled files |
| Identical content and permissions | Skip writes |

- Preserve personal skills and extra resources outside the manifest.
- Use directories `0700`, files `0600` and atomic file replacement.
- Reject symlinks and non-regular destinations.
- [Initialization](../internal/config/bootstrap/skills.go) · [Refresh](../internal/config/bootstrap/refresh_skills.go).

## Development guidance and references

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

## System instructions and reading

- Select specialized knowledge needed by the current request.
- Load the body with `tools.load_skill({id: "meca:development"})`; read references with `tools.read_skill_file` using the returned ID and skill-relative path.
- Explicit `#development` loads before the first model decision. Reuse instructions already received.
- Skill reads do not expand the user's scope. Choose subsequent work after reading the instructions.
- Search through `meca develop` or `tools.execute_command`, then read matches under the same skill ID.
- [Invocation contract](skills.md#user-invocation-and-host-functions) · [Search](cli.md#development-reference-search).

## Skill authoring

- Use `#create-skill Create a project review skill` to create or update a skill.
- Follow Agent Skills structure for instructions, examples, references and validation.
- Default destination: project `.agents/skills/`.
- [Authoring instructions](../internal/config/bootstrap/defaults/create-skill/SKILL.md) · [File format](skills.md#file-format).

## Distributed resources

- Navigation depth: body, discipline guide, relevant map, selected reference; at most four levels.
- Reuse resources read for the same request.
- Authoring budgets: explanatory Markdown at most 8KiB per file; code/media at most 1MiB, preferably 512KiB.
- Runtime reads follow [skill API limits](skills.md#limits-and-security).
- Bundled content includes local examples, diagnostic scripts and notices.
- [Browser checks](../internal/config/bootstrap/defaults/development/references/ui/browser-tools.md) · [Attribution](../internal/config/bootstrap/defaults/development/NOTICE.md).
