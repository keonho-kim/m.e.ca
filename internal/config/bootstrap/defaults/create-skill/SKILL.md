---
name: create-skill
description: Create or revise a reusable Agent Skill, including SKILL.md metadata, task guidance and supporting resources.
---

# Create an Agent Skill

Inspect the user's workflow, existing skill and requested destination. Define when the skill applies and what successful use produces. Reuse a suitable installed skill before creating another. Preserve unrelated content and user edits.

## Define the entrypoint

- Use the requested destination. Otherwise create `<project_root>/.agents/skills/<name>/SKILL.md`. MECA also discovers personal skills in `~/.meca/skills/` and shared skills in `~/.agents/skills/`.
- Follow the [Agent Skills specification](https://agentskills.io/specification). Start UTF-8 Markdown immediately with YAML frontmatter between `---` lines.
- `name` is required: 1–64 lowercase ASCII letters, digits or hyphens, matching the directory. Reject leading, trailing or consecutive hyphens.
- `description` is required and at most 1024 characters. Explain the capability and concrete requests that should select it. Selection uses metadata before the body is read.
- Optional `compatibility` describes actual requirements in at most 500 characters. Preserve relevant `license` and string-valued `metadata`. Omit unused fields. MECA ignores experimental `allowed-tools` as an execution policy.
- Quote YAML containing special syntax such as `: ` or `#`. Reject duplicate keys and placeholders.

```markdown
---
name: review-changes
description: Review source changes for incorrect behavior and failure handling when the user requests a code review.
---
# Review changes

Read the diff and affected callers. Trace the changed behavior and relevant failure paths.
Report actionable defects with file locations, observed consequences and supporting evidence.
```

## Keep instructions selective

- State the outcome, decision criteria, relevant constraints, tools and verification. Omit general advice, copied policies, hardcoded machine paths and examples that add no decision value. Guidance does not authorize extra effects or work.
- Keep shared instructions in SKILL.md and conditional detail in linked references. Prefer direct links with a clear reason to read them. Reassess needed references when the task changes or evidence exposes a gap, reusing guidance already in context.
- Use `references/` for focused guidance, `scripts/` for useful repeatable operations and `assets/` for deliverable inputs. These are roles, not required directories. Avoid empty folders, duplicate README files and unused scripts. Keep credentials and live state out of the skill.
- Explain script inputs, dependencies, effects and cleanup. Reading a script does not execute it. Add functional checks only for meaningful gaps and inspect changed commands with disposable inputs.

## Verify through MECA

- Use supplied IDs with `tools.load_skill`. Discover missing or changed skills with `tools.list_skills`. Metadata alone does not supply instructions.
- Load the completed skill through `codemode` with `await tools.load_skill({path: "<skill-directory>"})`. Use its returned ID with `tools.read_skill_file({id, path})` for skill-root-relative resources. Resolve links from the containing document. Instruction reads return `needs_model`; inspect them before dependent work.
- Check metadata, description, source and needed links through the existing readers. If `skills-ref` is installed, its validator is optional. Exercise a representative request to confirm the guidance helps produce the intended result.
- `!skills` previews skills; `#<name>` explicitly invokes one. These are MECA conventions. Run scripts only when the task needs their effects, using `tools.execute_command`. Report paths, actual checks and remaining limitations.
