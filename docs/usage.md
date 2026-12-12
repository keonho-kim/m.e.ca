# TUI usage

The TUI provides project conversations, model configuration, file references and team work in `tui`/`full`. Use `meca --help` for startup options; `server` uses the [API](server.md#startup).

- [CLI](cli.md) · [Configuration](configuration.md) · [Connections](models.md) · [WebUI](usage.md#web-interface).
- Key names are capitalized; Shift appears only when required. In Y / Shift+N confirmations, y/Y accepts, uppercase N cancels and lowercase n is ignored.
- Control is the default on macOS too; Cmd works only when forwarded by the terminal. Modified arrows, Ctrl+Backspace and Shift+Enter require distinguishable terminal events.

## Interface language

- Choose auto, English, Korean, Simplified Chinese, Japanese, French, German, Spanish or Brazilian Portuguese through `!language` while idle.
- Use a UTF-8 terminal and a font covering the selected language.

| Input | Action |
| --- | --- |
| Left/right | Select language |
| Enter → Y | Save globally, apply and return to chat |
| Enter → Shift+N | Cancel and return |
| Esc during confirmation | Retain draft and return to settings |
| Esc in settings | Discard draft and close |

- Saving updates labels and history presentation, then returns to the latest conversation position. A save failure keeps the active language; a history read failure retains visible content and shows an error.
- Direct config edits apply after restart. Model responses follow the current request's language; Thinking is unrestricted.
- TUI and WebUI share the saved interface choice. Opening and cancelling the language menu preserves it.
- Command names and syntax such as `!language` and `!model` stay identical in every language. Descriptions, interface labels and measurements are localized; user/model/tool originals, identifiers, paths, diffs and external diagnostics remain literal.
- Auto precedence: LC_ALL, LC_MESSAGES, LANG; C/POSIX means English. Other locales respect GNU LANGUAGE preferences. Without environment locale on macOS, use the first AppleLanguages entry; unsupported/failed lookup falls back to English.
- Example: `LC_MESSAGES=ko_KR.UTF-8 meca`; LC_ALL takes precedence. [Configuration](configuration.md#interface-language).

## Startup and model connection

- First startup publishes missing defaults under ~/.meca. Ordinary startup lists project conversations/new conversation; meca resume lists all projects.
- New conversations use the global model; restored sessions prioritize their saved selection.
- !model configures provider, URL, API key, model ID, Thinking, effort and save scope.

| Input | Action |
| --- | --- |
| Up/down, Tab | Change field |
| Right/left | Start editing/next value or previous value |
| Ctrl+U while editing URL | Clear address |
| Enter → Y / Shift+N | Save / cancel and return to chat |
| Esc during confirmation | Retain draft and return to settings |
| Esc in settings | Close editing/information; again discards and returns |

- Opening model-ID editing fetches candidates; typing filters by substring/fuzzy matches (q38 → Qwen-3.8). Up/down chooses, Tab inserts; direct IDs remain available on discovery failure/no match.
- Right expands identity evidence, controls and limits; PgUp/PgDn reads them. Requests retain serving IDs.
- Keys are masked; unauthenticated local servers use empty keys. Connection checks vision; connection diagnostics/--diagnose exercise actual answers/Thinking. Tools separately require native calling/parsers.
- Input/cancellation stays available during saves; confirmed/uncertain results follow the [commit contract](configuration.md#reusing-model-connections).
- [Endpoints](models.md#connection-and-defaults) · [Images](models.md#image-input) · [Credential backup](configuration.md#api-key-encryption-and-recovery).

## Thinking

- Ctrl+G toggles `Fold thinking` in single-agent chat, queue editing and file input; default is off.

- Turning folding on immediately hides live and completed Thinking behind a summary. New chunks and completion preserve the fold state; whitespace-only Thinking creates no summary. Turning folding off reveals the latest streamed text and loaded originals.
- Large expanded Thinking and tool output show `Loading…` while the visible original is prepared. Typing, scrolling and folding remain available. Offscreen originals wait until needed; the scrollbar can adjust as their heights become known, while reading anchors retain their record and row.
- Tool folding/statistics are separate. Teams hide private Thinking and this shortcut.
- Save only [ui].auto_collapse_thinking globally; use it for new/restored/restarted conversations. Rapid changes persist the latest selection; normal shutdown joins pending save.
- Save failure retains the current display and shows error/unsaved status plus diagnostics. New conversations/shutdown remain available; later runs use the last stored value.
- !model Thinking/effort controls generation, independently of folding. Display advertised defaults, mandatory-ON constraints and saved preferences; unknown state shows DEFAULT and omits controls.
- Explicit ON/OFF requires support; no generation merely to infer defaults. Selecting effort from unspecified state enables Thinking. OFF retains preference without transmitting effort.
- Keep IDs and ON/OFF/DEFAULT literal; use diagnostics to verify effect.

## Commands and keyboard

| Input | Action |
| --- | --- |
| !model | Connection/model/reasoning settings |
| !language | Confirm global interface language |
| !dir [path] | File browsing/reference selection |
| !team | Toggle current conversation; active changes apply next request |
| !skills | Catalog/source/errors; Enter previews, PgUp/PgDn reads |
| !compact | Compact idle conversation |
| #skill-name | Explicit skill; suggestion Enter/Tab inserts |
| !new | Join current resources and open a new conversation in the project |
| !quit, Ctrl+C without selection | Clean up and exit |
| Text after ! | Search command names/descriptions |
| Candidate up/down / Enter / Tab | Move / execute / insert |
| Enter / Shift+Enter | Send / newline; input initially capped at five visible rows |
| Alt+V / macOS Ctrl+V | Attach clipboard image; blue IMAGE markers |
| Leading Backspace / Alt+Backspace | Remove last image |
| Input up/down | Move by visual line |
| Ctrl+up/down | Browse prior input/current draft |
| Enter during active text input | Steer at safe response/tool boundary |
| Enter with images during work | Queue image follow-up |
| Tab during active plain input | Append FIFO follow-up, no count cap |
| Chat Shift+up/left | Edit the last queued request |
| Queue Shift+up/left or down/right | Previous/next queue item; beyond last restores original draft |
| Queue Enter / Tab | Save at the same queue position, restore draft |
| Queue Esc / Ctrl+Backspace | Cancel edits / delete item |
| Ctrl+O | Toggle all tool results; default collapsed |
| Ctrl+G | Toggle globally saved single-agent Thinking folding |
| Esc | Close foreground UI, otherwise stop work |
| PgUp/PgDn | Scroll output |
| :q + Enter | Return from non-file feature screens or end session |

- Command candidates appear only while editing the first token; substring then fuzzy matching supports !mdl → !model. Open candidates own arrows/Tab/Esc first.
- Natural text, arguments and paste never auto-execute; :q in !dir input is ordinary text.
- Footer keymap uses at most two rows, prioritizing exit/cancel/execute/select/focus. Supporting hints use remaining room and omit whole entries with ellipsis when needed.
- Hide steering/queue/stop hints while stopping.

## Skills

- Browse source/body with !skills; invoke with #skill-name. The agent can read and apply relevant instructions. [Authoring](skills.md).

## Presentation and usage

- Accumulate answers after user input, with two lines before the next request. Footer order: input, model, keymap; multiline input grows upward.
- Right scrollbar has five text columns of separation; track clicks page and thumb drag seeks.
- Load older history at the top; follow output at the bottom. Scrolling up preserves reading position; returning down/new submission resumes following. Compaction preserves reading state.
- Slow terminals coalesce painting and prioritize input/paste/scroll without stopping receive/persistence.
- Team output identifies authors and hides Thinking; usage/cost aggregate participants while elapsed time belongs to the request.
- Selection uses weight/intensity; queue editing uses blue/bold. Preserve terminal background except diff/drag-selection colors.
- Header shows state, elapsed time, RSS, input/output and TPS; OpenRouter adds total cost. Narrow screens prioritize relevant fields and compaction status.

| Metric | Source |
| --- | --- |
| MEM | MECA process RSS including teams; excludes child processes/model server/GPU; unknown is an em dash |
| INPUT/OUTPUT | Actual provider usage, including generation/tool arguments/retries/compaction; excludes diagnostics |
| TOTAL COST | Reported OpenRouter USD usage.cost only |
| Generation TPS | Ollama generation tokens / generation duration |
| Receive TPS | Growth in cumulative tokens / distinct receive interval |

- Replace active cumulative snapshots; aggregate once at completion/cancellation, avoiding duplicate Thinking/tokens. Model-only body-token comparisons never enter totals.
- Retain latest counts between updates; initial counts are zero and restored conversations use stored totals.
- Missing cost is an em dash; reported free calls show $0. Display up to six decimals, with positive values below that as <$0.000001.
- Show wait duration before first output; answer/Thinking/tool arguments start speed observation. A single final usage sample cannot establish TPS.
- Retries/new calls start new measurements; teams show the newest active participant's rate.
- Completion/stop/failure stores a summary with the checkpoint after partial output: wall time includes tools/compaction, usage/cost uses actual reports, average TPS uses measured output/summed sampled call times, excluding tool/post-completion waits and unknown samples.
- Unknown usage shows an em dash and no TPS; reported zero stays zero. Centered summary is excluded from model/compaction context; alignment spaces are excluded from copy.

## Stopping and follow-ups

| Action | Behavior |
| --- | --- |
| Steering with Enter | Apply at safe boundaries; restore undelivered input after stop/failure/exit |
| Queue with Tab | Run FIFO after successful predecessor completion; no count cap |
| Esc without foreground UI | Stop request; retain Thinking, partial answer and results on screen/in DB |

- Queue captures text, images and selected paths; later selection does not change it. Pending queue is session memory, persisted when executed. Local ! commands are not queued.
- Failure/stop restores remaining queue/steering ahead of the draft and stops automatic continuation. If merged text exceeds 16MiB, preserve originals in a held list; Enter on empty chat explicitly resumes.
- Undelivered steering budget: 32MiB. Editable input history: 200 entries/16MiB, separate from preserved conversation originals.
- Resume excludes interrupted Thinking, quotes partial answers as incomplete, and uses requests/results/new instructions without replaying effects.
- Stop notices clear on input/navigation.
- Queue editing changes only text, preserving order/images/references and the original draft/cursor. Scroll to and highlight the selected item; reject empty body saves and require explicit deletion.
- Save/cancel unsaved queue edits before moving. Enter saves queue content without executing local commands; Ctrl+up/down history is disabled.
- Current work continues while next automatic request waits for editing to finish. Successful completion resumes; stop/failure restores drafts. Automatic queue start does not close the file view.
- Esc closes selection, suggestions, send confirmation, preview and queue editing before stopping. In files it returns to chat; while selection saves it cancels only send. During diagnostics it cancels diagnostics.
- !new/!quit/unselected Ctrl+C join work, processes, connections and databases. !new preserves old conversations/global model connection.

## File browsing and references

- Use !dir [path] to browse and select references.

- Show unchecked/checked markers; folders use slash/dotted underline with solid fallback. Space selects; arrows navigate; Shift+Tab changes input/browser focus.
- Display project-relative paths internally and absolute paths externally; show up to three reference rows while retaining all selections.
- Requests carry paths without auto-inserting content/Markdown links. @ stays literal.
- Browsing/input remain usable during work. Enter confirms send/steer; active Tab confirms queue. Y submits/returns to chat; Shift+N/Esc retains draft, selection and file view.
- Wait for selection persistence before send; failures, input changes or missing connections retain drafts. Esc during wait cancels only send.

| Preview input | Action |
| --- | --- |
| File Tab / Enter | Right-half / fullscreen preview |
| Preview Tab/Enter | Toggle size |
| Arrows, PgUp/PgDn, Home/End, wheel | Scroll |
| Shift+R | Toggle Markdown Raw/rendered, reset mode position |
| Esc | Close preview; from browser return to chat |

- Read up to the first 16MiB of UTF-8 with explicit omission/binary/failure feedback.
- .md/.markdown defaults to Markdown; Mermaid remains code. Other files/Raw show numbered originals.
- Initial layout, resize and mode change run in background; close stays available. Switching modes never rereads files.
- Previews do not become model tools/history; closing preserves work/draft/references.
- Coalesce directory notifications for 150ms; refresh list/preview while preserving draft, focus, selection and scroll. Rescan missed events; show watch failures and retry on reopening. Navigation/close/exit releases watches.

## Host execution

- Available tools and host commands run directly through the shared engine.
- File diffs include context lines, additions/deletions, line numbers and EOF/CRLF notes. Comparison limits can fall back to a full remove/add diff.
- Task cancellation remains available while commands execute. Completed results and saved originals remain readable after cancellation or folding.
- [Execution boundaries](execution-boundary.md) · [File tools](codemode.md#tool-shell-and-file-operations).

## Tool results and Markdown

Large tool originals expand into bounded pages. Use `Ctrl+PgDn` / `Ctrl+PgUp` to move between pages, and `Ctrl+O` to fold or expand. The page header shows position; folding releases its derived document while preserving saved originals.

- Nest host tools under Code Mode. Undefined return is distinct from execution failure.
- Preserve stdout/stderr/errors and localize status. Collapsed failure still shows diagnostic summary; originals retain exit code/full output with explicit display omissions.
- File changes display actual committed diffs and before/after positions, retaining color/source through restore/folding. Ordinary +/- output is not a diff. Preview max 16MiB, never duplicated into model context.
- Team command cards update the same command ID; elapsed updates affect headers only. Retry hints clear on the same sender's answer/output-token receipt.
- Answers/Thinking use monochrome Markdown, with dimmed Thinking. Support headings, emphasis, code, lists, quotes, links and tables without external fetches.
- Users, tools, Raw, queue and statistics remain literal. Strike syntax/tilde ranges stay literal.
- Preserve code whitespace and graphemes; parser-limit fallback is plain source. Tables wrap cells, or use header-labeled entries on narrow screens.
- Layout never changes stored/model originals.
- [Results](codemode.md#returns-and-execution-records) · [Browser](codemode.md#tool-browser-integration) · [Rendering](usage.md#tool-results-and-markdown).

## Selection and copy

- Drag conversation/input/address/model/file text; Ctrl+C or forwarded Cmd+C copies. Unselected Ctrl+C exits; Backspace/Delete removes selected editable text.
- Input, paste, scroll, navigation and resize clear selection.
- Copy uses OSC 52, with local macOS pbcopy fallback; SSH never alters a remote Mac clipboard.
- Exclude visual wraps/margins/scrollbar and preserve source newline/spacing. Offscreen drag auto-scroll is unsupported.

## Long-command progress and cancellation

- Refresh elapsed/last stdout/stderr times each second; show status without output.
- Independent calls may run concurrently; results in a batch display in call order.
- Updates preserve folding; Ctrl+O works before the first result. Esc stops when no foreground UI owns it.
- [Command lifetime](codemode.md#tool-shell-and-file-operations) · [Follow-ups](#stopping-and-follow-ups).

## Model retry presentation

- During recovery retain current answer/Thinking and show retry state; hide incomplete arguments. Interruption retains available partial output/reason. [Recovery](runtime.md#model-streams-and-recovery).

## Long output

- Tools default collapsed; Ctrl+O toggles all while retaining names/targets/status/error/change summaries.
- Small expanded details restore within a 1MiB read budget. Large supported originals stream into masked paged documents, showing at most 32KiB per page. Folding/leaving cancels reads, rejects obsolete results and closes derived documents.
- Model stdout/stderr each use 32KiB head/tail excerpts plus retrievable logs, accessible through cat/sed. Executor shutdown removes logs; collected originals remain in DB/export.
- Capture max 16MiB per stream with explicit truncation. Output persistence failure is separate from exit code and stops the request.
- Export with `meca --session ID --export`. [CLI](cli.md#non-interactive-execution).

## Server execution and integration

- API requires server/full; embedded WebUI requires full. [CLI](cli.md#server-and-embedded-webui) · [Startup](server.md#startup) · [WebUI](usage.md#web-interface).


## Web interface

The embedded WebUI ships in `full` and requires no Bun, Node or separate frontend server at runtime. `server` exposes bearer-authenticated APIs without UI assets, cookies or UI-only routes.

- [Server startup](server.md) · [Integration API](server.md#browser-integration).

### WebUI getting started

```sh
meca /path/to/project --server --ui
```

1. Open `http://127.0.0.1:8787/ui/`.
2. Enter the terminal's `Server token: …`, separate from provider keys.
3. Configure a model in bottom-left settings.

- [Address, TLS and authentication](server.md#startup).

### WebUI navigation

- Left workspace/conversation list supports selection, creation and deletion. First send creates a conversation for the selected workspace.
- Header tabs select chat/files/skills. Sidebar collapse is above; settings/theme below. Conversation links open in new tabs.
- Local workspace addition uses the OS folder picker; remote access uses a server folder modal supporting creation/selection.
- The header shows search when the conversation has saved content. Search saved messages and Thinking and jump to the original position. Open tool disclosures to inspect tool originals.
- Workspaces run independently; accepted tasks continue after navigation. Leaving unsaved files asks for confirmation.

### WebUI commands and settings

| Command | UI |
| --- | --- |
| !model | Settings → Model |
| !team | Composer team toggle / Execution settings |
| !language | Header language menu |
| !dir [path] | Files tab |
| !skills | Skills tab / plus menu |
| !compact | Idle-conversation compaction |

- Model settings save the global default; direct-provider discovery follows the current endpoint.
- Model IDs support direct typing and filtered catalog selection. Selecting a match retains its ID when the search query clears; explicit clearing leaves a required empty field. Save requires confirmation and preserves edits on rejection.
- Closing edited model settings asks whether to discard the draft; canceling a save does not discard those edits.
- For direct providers such as LM Studio, choose the provider in **Settings → Model**.
- To use a model supplied by a separate app, start `meca --server --ui --external-host` with `full`. After the app registers, select **External app** and enter its App ID, Model reference and Catalog version. The app keeps the provider credentials. If it disconnects, its saved reference stays visible until it reconnects or you change the selection.
- Model settings select the model only. A server client can request app tools separately through [`start.hostContext`](host.md#model-selection-and-request-context).
- Team selection belongs to the current conversation. Confirm saves; retain input on failure. Use UI actions for conversation creation/deletion.
- The language menu offers system selection, English, Korean, Simplified Chinese, Japanese, French, German, Spanish and Brazilian Portuguese. Save the choice globally; drafts, editors and active work retain their state.
- Command names and syntax stay the same in every language; command descriptions follow the selected language.
- App copy, Astryx controls, plural forms, numeric metrics, USD amounts  share the active locale. User/model text, code, paths and server originals remain literal.

| Input | Action |
| --- | --- |
| Enter | Send / steer active work |
| Shift+Enter | New line |
| Ctrl/Cmd+Enter | Queue follow-up |
| Ctrl/Cmd+K in the composer | Open Commands and skills without sending the draft |
| Send button with empty input | Stop active work |

- Open suggestions take precedence; IME Enter never submits during composition.
- Type `!` for inline command suggestions or `#` for skills. Use the arrow keys and Enter or Tab to insert a suggestion. Escape dismisses the list. Submit a completed command to run it.
- For a separate search, choose **+ → Commands and skills** or press **Ctrl/Cmd+K** in the composer. Prefix a query with `!` to find a command by name or localized description, or `#` to find a skill by name prefix. Selecting a command runs it directly. Selecting a skill inserts its mention into the draft. Escape returns to the composer.
- Attach through plus/drop/paste; remove with thumbnail X. Explicit clipboard shortcuts: Alt+V, macOS Ctrl+V. Use file selection when clipboard permissions/security context prevent reading.
- Select skills from plus to insert mentions. [Images](models.md#image-input) · [Skills](skills.md).

### WebUI task state and output

- Accepted server tasks continue after the browser closes. Unsent drafts/follow-ups belong to the open page.

- The transcript separates answers, Thinking, tools and completion statistics. Current usage appears under the composer; task metrics follow output.
- Tool names expand results; the request disclosure reads arguments lazily. Large results page by field/range from stored originals, independent of model-only JSON representation.
- Code Mode groups nested tools with indentation. Tool disclosures expose the command, request, output or diff. Expand **Execution details** to inspect the labeled metadata.
- Saved history follows live publication order. Long conversations load in pages and render a visible window while retaining focused rows and reading position.
- The jump-to-bottom button appears while reading earlier content and stays hidden during automatic following. Transcript focus pauses following; composer focus leaves it active.
- A missing selected team member resets the filter to all members. Completed output remains visible until saved history confirms it, including same-server reconnects.
- Answers appear after Thinking character presentation/Markdown completion. Whitespace-only deltas do not start an answer.
- Thinking can be folded while work continues. Reduced motion and stored history display text immediately.
- [Stream restoration](server.md#browser-state-and-stream-restoration).

### WebUI connection and recovery

- Reconnect with a fresh token after restart/expiry. Expiry clears sensitive forms/caches while protecting drafts.
- Refreshing or closing the page may lose browser drafts. If the UI cannot load, recovery offers unsaved-file download or explicit discard and reload.
- Reconnection never resubmits accepted work.

### WebUI file and content safety

- In **Files**, open **Folder tree** beside Refresh to browse the current branch. Expand or collapse with Right or Left, move with Up or Down, and press Enter to open a folder. Choose **Select folder** to navigate. Use the parent button or path field for earlier ancestors.
- **Move** uses the same tree. Browse up to 50 child folders at a time with **Previous page** and **Next page**. Choose the destination, then confirm the move. Browsing a branch alone changes no files.
- Selecting a file opens the editor. Markdown Preview and Raw share the draft. Click the preview to return to Raw.
- Editing accepts complete UTF-8 documents up to 2 MiB and checks external revisions. A brief confirmation appears after a successful save when no newer edits are pending. Conflicts keep the draft available for recovery.
- Binary, oversized or redacted files are read-only. Entry menus support reference, rename, move and deletion; folder drop moves files.
- Remote Markdown images remain links rather than auto-loading. Attachment previews are derived images separate from originals.
- [Paging, revisions and mutations](server.md#browser-integration).

### WebUI visual system

- Light by default; dark/system choices persist. Monochrome surfaces use semantic status colors; modals/menus/lists stay opaque.
- Long answers, code and tables wrap within the content area. Controls support narrow layouts, keyboard input and reduced motion.
