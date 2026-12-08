# TUI usage

The TUI provides project conversations, model configuration, file references and team work in `tui`/`full`. Use `meca --help` for startup options; `server` uses the [API](server.md#startup).

- [CLI](cli.md) · [Configuration](configuration.md) · [Connections](model-connections.md) · [WebUI](webui-design.md).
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
- [Endpoints](model-connections.md#connection-and-defaults) · [Images](images.md) · [Credential backup](configuration.md#api-key-encryption-and-recovery).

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
| !permission | Confirm global default/All Mighty policy |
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
- Completion/stop/failure stores a summary with the checkpoint after partial output: wall time includes approval/tools/compaction, usage/cost uses actual reports, average TPS uses measured output/summed sampled call times, excluding tool/approval/post-completion waits and unknown samples.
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
- Current work continues while next automatic request waits for editing to finish. Successful completion resumes; stop/failure restores drafts. Approval temporarily takes keymap priority. Automatic queue start does not close the file view.
- Esc closes selection, suggestions, send confirmation, preview and queue editing before stopping. In files it returns to chat; while selection saves it cancels only send. In approvals it denies; during diagnostics it cancels diagnostics.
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
- Previews do not become model tools/history; closing preserves work/draft/references. Approvals temporarily replace the view, then restore it.
- Coalesce directory notifications for 150ms; refresh list/preview while preserving draft, focus, selection and scroll. Rescan missed events; show watch failures and retry on reopening. Navigation/close/exit releases watches.

## Execution scope and approval

- !permission: arrows, Enter, Y to save / Shift+N to cancel / Esc to edit; applies to later requests.
- Tool approval: arrows choose, Enter confirms, Esc denies.
- File diffs include three context lines, green additions/red deletions, +/- markers, line numbers, EOF/CRLF; exceeded comparison budgets fall back to full remove/add.
- Command approval shows complete command, directory, relevant subcommands, targets and reasons. Moves identify source/destination; shell deletion identifies command/targets.
- [Policy](execution-boundary.md#automatic-approval-and-file-tools) · [File tools](tools.md#shell-and-file-operations).

## Tool results and Markdown

- Nest host tools under Code Mode. Undefined return is distinct from execution failure.
- Preserve stdout/stderr/errors and localize status. Collapsed failure still shows diagnostic summary; originals retain exit code/full output with explicit display omissions.
- File changes display actual committed diffs and before/after positions, retaining color/source through restore/folding. Ordinary +/- output is not a diff. Preview max 16MiB, never duplicated into model context.
- Team command cards update the same command ID; elapsed updates affect headers only. Retry hints clear on the same sender's answer/output-token receipt.
- Answers/Thinking use monochrome Markdown, with dimmed Thinking. Support headings, emphasis, code, lists, quotes, links and tables without external fetches.
- Users, tools, Raw, queue and statistics remain literal. Strike syntax/tilde ranges stay literal.
- Preserve code whitespace and graphemes; parser-limit fallback is plain source. Tables wrap cells, or use header-labeled entries on narrow screens.
- Layout never changes stored/model originals.
- [Results](codemode.md#returns-and-execution-records) · [Browser](tools.md#browser-integration) · [Rendering](optimization-strategies.md#tui-input-and-presentation).

## Selection and copy

- Drag conversation/input/address/model/file text; Ctrl+C or forwarded Cmd+C copies. Unselected Ctrl+C exits; Backspace/Delete removes selected editable text.
- Input, paste, scroll, navigation and resize clear selection.
- Copy uses OSC 52, with local macOS pbcopy fallback; SSH never alters a remote Mac clipboard.
- Exclude visual wraps/margins/scrollbar and preserve source newline/spacing. Offscreen drag auto-scroll is unsupported.

## Long-command progress and cancellation

- Refresh elapsed/last stdout/stderr times each second; show status without output.
- Independent calls may run concurrently; results in a batch display in call order.
- Updates preserve folding; Ctrl+O works before the first result. Esc stops when no foreground UI owns it.
- [Command lifetime](tools.md#shell-and-file-operations) · [Follow-ups](#stopping-and-follow-ups).

## Model retry presentation

- During recovery retain current answer/Thinking and show retry state; hide incomplete arguments. Interruption retains available partial output/reason. [Recovery](runtime.md#model-streams-and-recovery).

## Long output

- Tools default collapsed; Ctrl+O toggles all while retaining names/targets/status/error/change summaries.
- Expanded detail restores at most 1MiB per read; retain source references/omission guidance beyond that. Folding/leaving cancels reads and rejects late cancelled results.
- Model stdout/stderr each use 32KiB head/tail excerpts plus retrievable logs, accessible through cat/sed. Executor shutdown removes logs; collected originals remain in DB/export.
- Capture max 16MiB per stream with explicit truncation. Output persistence failure is separate from exit code and stops the request.
- Export with `meca --session ID --export`. [CLI](cli.md#non-interactive-execution).

## Server execution and integration

- API requires server/full; embedded WebUI requires full. [CLI](cli.md#server-and-embedded-webui) · [Startup](server.md#startup) · [WebUI](webui-design.md).
