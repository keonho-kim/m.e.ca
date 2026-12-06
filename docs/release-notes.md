# Release notes

- MECA supports eight interface languages and uses Astryx 0.7.19 for the WebUI. Long conversations use paged history and virtualized rendering.

## Interface languages

- TUI and WebUI support English, Korean, Simplified Chinese, Japanese, French, German, Spanish and Brazilian Portuguese.
- `!language` selects a saved global preference or automatic selection from the terminal or browser locale.
- Labels, command descriptions, status messages, plural forms and numeric measurements follow the selected language. WebUI approval timestamps use the same locale.
- Command names and syntax, including `!language` and `!model`, are identical in every language. User and model text, code, paths and stored originals remain literal.
- WebUI language changes preserve drafts, open editors and running tasks. Failed catalog loads retain the active language and allow retry.
- [Language preferences](https://github.com/keonho-kim/m.e.ca/blob/main/docs/configuration.md#interface-language).

## WebUI

- Astryx Core, Neutral and CLI use version 0.7.19. Public components and theme extensions own layout, controls and icons.
- Conversation output separates answers, Thinking, tools and completion statistics. Incremental Markdown finalization preserves completed syntax and source positions.
- Automatic scrolling follows live output. Reading earlier content or focusing transcript controls pauses following; returning to the bottom resumes it.
- Virtual history retains focused rows and reading position. Large conversations, Markdown and tool results use bounded windows or pages.
- File editing preserves drafts and undo state across Raw and Markdown Preview. Syntax highlighting uses bounded CSS Highlight ranges.
- [WebUI guide](https://github.com/keonho-kim/m.e.ca/blob/main/docs/webui-design.md).

## Sessions and resource lifetime

- Reopening or deleting a retiring session waits for its writer cleanup. Waiting operations honor cancellation; conversations with active work reject deletion.
- Stream replay validation precedes cache updates and queued follow-up effects. Live output remains visible until saved history confirms it.
- Covered chat content pauses presentation while task state, approvals and completion continue. Consumers share visibility and modal observation.
- Additional WebUI language catalogs and optional readers load on demand. TUI catalogs initialize on first use, and browser measurements share a bounded locale formatter cache.
- Closing views releases owned reads, subscriptions, timers, image URLs and highlight ranges. Inactive query caches have count and byte limits.
- [Resource ownership](https://github.com/keonho-kim/m.e.ca/blob/main/docs/optimization-strategies.md).

## Documentation and distribution

- Repository guides are in English and describe current features, limits and operating procedures.
- macOS, Linux and WSL archives are available for amd64 and arm64. `tui`, `server` and `full` binaries run without Go, Bun or Node installed; the embedded WebUI is included in `full`.
- Conversations, execution history and settings stay local. Upgrades preserve them and refresh bundled prompts and skills.
- [Installation and upgrades](https://github.com/keonho-kim/m.e.ca/blob/main/docs/releases.md) · [Documentation](https://github.com/keonho-kim/m.e.ca/blob/main/docs/README.md).
