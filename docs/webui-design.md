# WebUI guide

The embedded WebUI ships in `full` and requires no Bun, Node or separate frontend server at runtime. `server` exposes bearer-authenticated APIs without UI assets, cookies or UI-only routes.

- [Server startup](server.md) · [Integration API](webui-api.md).

## Getting started

```sh
meca /path/to/project --server --ui
```

1. Open `http://127.0.0.1:8787/ui/`.
2. Enter the terminal's `Server token: …`, separate from provider keys.
3. Configure a model in bottom-left settings.

- [Address, TLS and authentication](server.md#startup).

## Navigation

- Left workspace/conversation list supports selection, creation and deletion. First send creates a conversation for the selected workspace.
- Header tabs select chat/files/skills. Sidebar collapse is above; settings/theme below. Conversation links open in new tabs.
- Local workspace addition uses the OS folder picker; remote access uses a server folder modal supporting creation/selection.
- Conversation search covers saved messages/Thinking and navigates original positions, excluding tool originals.
- Workspaces run independently; accepted tasks continue after navigation. Leaving unsaved files asks for confirmation.

## Commands and settings

| Command | UI |
| --- | --- |
| !model | Settings → Model |
| !permission | Settings → Execution → Approval |
| !team | Composer team toggle / Execution settings |
| !language | Header language menu |
| !dir [path] | Files tab |
| !skills | Skills tab / plus menu |
| !compact | Idle-conversation compaction |

- Model settings save the global default; direct-provider discovery follows the current endpoint.
- Model IDs support direct typing and filtered catalog selection. Selecting a match retains its ID when the search query clears; explicit clearing leaves a required empty field. Save requires confirmation and preserves edits on rejection.
- Closing edited model settings asks whether to discard the draft; canceling a save does not discard those edits.
- With `--external-host` enabled, **External app** settings select a registered App ID, Model reference and Catalog version. The app owns provider credentials; a disconnected app keeps its saved reference visible and must reconnect before execution. [Host integration](host.md).
- Team selection belongs to the current conversation. Confirm saves; retain input on failure. Use UI actions for conversation creation/deletion.
- The language menu offers system selection, English, Korean, Simplified Chinese, Japanese, French, German, Spanish and Brazilian Portuguese. Save the choice globally; drafts, editors and active work retain their state.
- Command names and syntax stay the same in every language; command descriptions follow the selected language.
- App copy, Astryx controls, plural forms, numeric metrics, USD amounts and approval timestamps share the active locale. User/model text, code, paths and server originals remain literal.

| Input | Action |
| --- | --- |
| Enter | Send / steer active work |
| Shift+Enter | New line |
| Ctrl/Cmd+Enter | Queue follow-up |
| Send button with empty input | Stop active work |

- Open suggestions take precedence; IME Enter never submits during composition.
- Reopen an open command or skill menu after resizing the viewport to refresh its position.
- Attach through plus/drop/paste; remove with thumbnail X. Explicit clipboard shortcuts: Alt+V, macOS Ctrl+V. Use file selection when clipboard permissions/security context prevent reading.
- Select skills from plus to insert mentions. [Images](images.md) · [Skills](skills.md).

## Task state and output

- Accepted server tasks continue after the browser closes. Unsent drafts/follow-ups belong to the open page.

- The transcript separates answers, Thinking, tools and completion statistics. Current usage appears under the composer; task metrics follow output.
- Tool names expand results; the request disclosure reads arguments lazily. Large results page by field/range from stored originals, independent of model-only JSON representation.
- Code Mode groups nested tools with indentation. Approvals show the tool, target and reasons; details expose the command or diff.
- Saved history follows live publication order. Long conversations load in pages and render a visible window while retaining focused rows and reading position.
- The jump-to-bottom button appears while reading earlier content and stays hidden during automatic following. Transcript focus pauses following; composer focus leaves it active.
- A missing selected team member resets the filter to all members. Completed output remains visible until saved history confirms it, including same-server reconnects.
- Answers appear after Thinking character presentation/Markdown completion. Whitespace-only deltas do not start an answer.
- Thinking can be folded while work continues. Reduced motion and stored history display text immediately.
- [Stream restoration](webui-api.md#state-and-stream-restoration).

## Connection and recovery

- Reconnect with a fresh token after restart/expiry. Expiry clears sensitive forms/caches while protecting drafts.
- Refreshing or closing the page may lose browser drafts. If the UI cannot load, recovery offers unsaved-file download or explicit discard and reload.
- Reconnection never resubmits accepted work.

## File and content safety

- Selecting files opens editing; Markdown Preview/Raw reads the draft, and ordinary preview clicks return to Raw.
- Files remain unchanged until save. Editing accepts complete UTF-8 documents up to 2MiB and checks external revisions.
- Binary, oversized or redacted files are read-only. Entry menus support reference, rename, move and deletion; folder drop moves files.
- Remote Markdown images remain links rather than auto-loading. Attachment previews are derived images separate from originals.
- [Paging, revisions and mutations](webui-api.md).

## Visual system

- Light by default; dark/system choices persist. Monochrome surfaces use semantic status colors; modals/menus/lists stay opaque.
- Long answers, code and tables wrap within the content area. Controls support narrow layouts, keyboard input and reduced motion.

## Related guides

- [Design contract](../webui/DESIGN.md) · [Build/browser procedures](development.md#embedded-webui) · [State/rendering ownership](optimization-strategies.md#webui-state-and-rendering).
