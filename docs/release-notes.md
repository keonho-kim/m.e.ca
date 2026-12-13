# Engineering skills and offline reference search

MECA includes four engineering skills in every distribution. Use `#meca:architecture` for system boundaries and resilience, `#meca:backend` for APIs and storage, `#meca:frontend` for browser behavior, and `#meca:design` for layout and visual decisions. An explicit mention loads the selected instructions before the first model decision.

## Find a reference

Run `meca develop` after installation to search local references without connecting to a model. Search by technical term or use case in English or Korean. Use `--skill` to narrow the results.

```sh
meca develop "circuit breaker"
meca develop --skill frontend "무한스크롤"
```

In Code Mode, `load_skill` accepts a topic with a bundled engineering skill ID. A clear match can include one complete guide of up to 8 KiB. Ambiguous or oversized matches can return up to three paths for explicit reading. Loaded instructions survive context compaction within the request.

[Search examples](https://github.com/keonho-kim/m.e.ca/blob/main/docs/cli.md#development-reference-search) · [Skill discovery and usage](https://github.com/keonho-kim/m.e.ca/blob/main/docs/skills.md)

## Working in a project

- Single-agent and team prompts ask agents to reconsider relevant skills as work changes and provide a Preflight Summary before edits.
- Agents are instructed to keep work and temporary files under the project root unless you request another destination. These instructions do not enforce filesystem isolation or pause execution for approval.
- Code Mode shows tool input constraints and named return types so agents can use results in subsequent operations.

[Code Mode](https://github.com/keonho-kim/m.e.ca/blob/main/docs/codemode.md) · [Team execution](https://github.com/keonho-kim/m.e.ca/blob/main/docs/runtime.md#team-execution)

## Upgrade and local customizations

Run `meca upgrade` to refresh your installed distribution, bundled prompts and skills. Update any saved `#meca:development` mentions to use the relevant skill above.

- Installation and upgrade move the recognized combined development bundle intact to `~/.meca/retired-development-<id>/`. A customized entrypoint or unrelated directory stays in place.
- If a personal or edited file conflicts with a bundled path, MECA saves a copy under `~/.meca/skill-backup-<id>/` before replacing it. An invalid skill manifest stops the refresh.

[Installation and upgrade options](https://github.com/keonho-kim/m.e.ca/blob/main/docs/releases.md) · [Distribution archive names](https://github.com/keonho-kim/m.e.ca/blob/main/docs/releases.md#release-archives)
