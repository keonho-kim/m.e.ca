# Resource ownership and optimization

Context, storage and presentation have separate budgets. Executions, views and bounded caches own derived values; stored originals remain available independently.

- [Measurement procedures](development.md#performance-and-long-lived-resources).

## Model context and providers

- Selective hydration checks SQLite field sizes before restoring bodies within request reservations; text-only models receive image-omission notices. [Reads](../internal/storage/sqlite/context.go) · [Reservations](../internal/agent/run/context_memory.go).
- Compaction retains recent native call/result groups and unread observations, committing a new summary revision. [Controller](../internal/agent/compact/controller.go).
- Completed Code Mode result bodies can be released from active model context after a durable model choice. Restoration projects released markers before large payload reads. [Release](../internal/agent/run/context_release.go) · [Selected reads](../internal/storage/sqlite/context.go).
- Release IDs are written with their source event in a keyed table, so resumption reads only selected IDs after the compaction boundary. [Write](../internal/storage/sqlite/events.go) · [Read](../internal/storage/sqlite/context_release.go).
- `context_status` retains only its 16 largest releasable results while counting context bytes; `release_context` validates only requested IDs. Neither operation builds a list of every completed result. [Operations](../internal/agent/run/context_tools.go).
- Reuse unchanged message projections within one execution; rebuild on model/redaction/call relationships. [Projection](../internal/agent/context/projection.go).
- Bound encoded prefix caches, stop reuse before unread browser observations and release at execution end. [Encoding](../internal/provider/protocol/source_history.go).
- Share Code Mode definitions/schema bytes for the same host catalog, including vLLM tokenization/Claude context identity. [Catalog](../internal/tools/codemode/catalog.go) · [Schema](../internal/provider/protocol/tool_snapshot.go).
- Share parsed local arguments across validation/planning/preparation for the same catalog. [Argument cache](../internal/tools/local/argument_cache.go).
- vLLM tokenization reads only count/window from a bounded stream and skips token IDs. [Reader](../internal/provider/httpclient/context.go).
- Compare redacted/excerpted compaction selection before serialization, preserving order/instructions. [Selection](../internal/agent/compact/source.go).

### Lossless model representation

- Completed Code Mode results can normalize JSON whitespace/optional escapes while retaining objects, arrays, types, values, order, numeric notation and whitespace inside strings. An independent JSON comparison verifies equivalence; the selected model's token comparator measures whether the candidate qualifies for adoption.

| Concern | Contract |
| --- | --- |
| Scope | Completed native-paired codemode results, after redaction |
| Selection | Supported model, at least 32 fewer body tokens; [conditions](model-connections.md#lossless-model-representation) |
| Input bounds | 1KiB–1MiB, depth 32, 32768 values |
| Temporary reservation | Body bytes × 32 + 64KiB from shared context budget; release at call end |
| Token comparison | LM Studio RPC on the configured origin/credentials, or the selected external host; two-second selection cap |
| Failure | Use original; first measurement failure disables later work in the execution |
| Preservation | Storage, calculations and approval retain originals; capture/fallback excerpts are separate |

- Stream standard jsontext tokens without a full tree; the input decoder rejects duplicate names. Already-compact bodies without optional escapes skip allocation/reservation/RPC.
- The execution owns the selector without a separate original/candidate cache. Adopted output is reused in context projection and invalidated by source/model/redaction changes; resumption/compaction use stored originals.
- [Transformation](../internal/agent/context/representation/) · [Selector](../internal/agent/context/representation/selector.go) · [Composition](../internal/agent/run/context_representation.go) · [Token RPC](../internal/provider/httpclient/text_tokens.go) · [Diagnostics](diagnostics.md#operational-logs) · [Verification](development.md#model-representation-verification).

## External execution hosts

- The process-owned registry retains versioned app catalogs, active calls, response queues and replay identities. Model lookups copy the selected descriptor; exported tool definitions own their nested schemas. [Catalog](../internal/host/catalog.go) · [Registry](../internal/host/registry.go).
- Call release clears input/response references and returns retained-payload reservations. Completed replay keeps sequence fingerprints without full response bodies or live call objects. [Calls](../internal/host/calls.go) · [Responses](../internal/host/responses.go).
- Private host delivery has separate admission from ordinary task observers. Detach, cancellation and shutdown release blocked readers and effect waiters; reconnect never reruns an app effect to discover its outcome. [Delivery](../internal/host/delivery.go).
- Logical payload limits exclude replay fingerprints, transport buffers and process RSS. Existing image, model-context and Code Mode limits remain separate. [Protocol limits and lifecycle](host.md#ordering-reconnect-and-limits).

## Conversation storage and SQLite

- Encode in preparation buffers before write transactions. [Preparation](../internal/storage/sqlite/prepare.go).
- Large/shared bodies use payload references; commit payloads/references atomically. [Packing](../internal/storage/content/pack.go).
- Browser model/presentation strings share source payloads; restore with reference/length/integrity checks. [Codec](../internal/storage/sqlite/record_codec.go).
- Read only required context/display/original fields after metadata budget checks. [Timeline](../internal/storage/sqlite/timeline.go).
- Saved-memory search reads bounded candidate metadata before hydrating sources. Group same-source ranges into one authenticated pass, retain original coordinates and copy returned excerpts so they release the source buffer. The derived FTS format, canonical timeline and model-facing redaction have separate lifetimes. [Memory contract](memory.md) · [Index](../internal/storage/sqlite/memory_index.go) · [Candidates](../internal/storage/sqlite/memory_search_page.go).
- Visible history sequence numbers are stored transactionally and batched per commit; history head and page reads use that narrow projection instead of reconsidering hidden records. [Visibility](../internal/storage/sqlite/visibility.go) · [Writes](../internal/storage/sqlite/visible_write.go) · [Pages](../internal/storage/sqlite/display_page.go).
- Eligible large local message sources stream from SQLite during indexing and passage reads. Reserve window/decoder capacity before allocation, authenticate complete sources and composed leaves, and discard provisional results on failure. Raw JSON syntax checks retain fixed scratch instead of whole scalar tokens. [Source](../internal/storage/sqlite/memory_stream_source.go) · [Content codec](../internal/storage/content/stream_text.go) · [Masking/windows](../internal/storage/sqlite/memory_stream_range.go).
- Streaming still scans the complete source to verify it. Event projections, private Team evidence and unsupported streaming representations retain admitted restoration; an excluded next record must not consume a page's reservation. Accepted writes still marshal and pack the full record before commit. [Current scope and ceilings](memory.md#large-records-and-small-ram-operation) · [History reads](../internal/storage/sqlite/memory_sources.go).
- Session schema migrations run only under explicit maintenance and an exclusive state lease. Versioned steps and checksummed schema-29 revisions change one database transaction at a time; the runner scans public and private team files without retaining the full file list. [Runner](../internal/storage/sqlite/migration_runner.go) · [Revisions](../internal/storage/sqlite/migration_revisions.go).
- Share repeated bodies within bounded history pages until the last reference. [Page restoration](../internal/storage/sqlite/page_payloads.go).
- Single-body messages restore directly after length/hash/reference checks. [Message restoration](../internal/storage/sqlite/context_record.go).
- Code Mode payload codec 5 uses same-DB codec 0/1/2 references plus literals; recheck references transactionally. Reject cyclic, nested and cross-session references; search depth eight/128 candidates, repeated-source reuse at most 2MiB until last use. Verify complete length/hash/JSON before returning.

## Team execution and shared records

- Store public discussion/user images once; private databases retain verifiable provenance references. [Text](../internal/storage/sqlite/team_context_page.go) · [Images](../internal/storage/sqlite/team_images.go).
- Batch same-page references with integrity checks; private contexts/approval belong to participants.
- Independent tools share request budgets; recheck overlapping path reservations at execution. [Workspace](../internal/tools/team/workspace/).
- Teams share output-restoration/encoding budgets and return reservations at end. [Output](../internal/tools/local/process/projection.go) · [Encoding](../internal/commands/teamrequest/peer.go).
- Reserve work/first calls before preparing private sessions outside membership locks; activate in public order. [Invitations](../internal/agent/team/invitation.go).
- Reuse public-state projections in 256KiB UTF-8 overviews, prioritizing participants/work/commands. [Budget](../internal/agent/team/overview_budget.go).
- Assemble snapshots/participant summaries on demand; release while idle. Page public originals before hydration. [Projection](../internal/agent/team/context_projection.go) · [Inbox](../internal/agent/team/inbox.go).

## Shell and file operations

- Serial ownership builds fallback output after commit within 512KiB, checks encoded size before full buffers, excerpts only overflow and releases at code-call end without extra reads. [Fallback](../internal/agent/run/code_fallback.go) · [Commit](../internal/agent/run/action_result.go).
- Commands use bounded capture/temp storage and read changed ranges; completed journal originals reuse capture. [Capture](../internal/tools/local/process/capture_file.go) · [Publication](../internal/tools/local/command_capture.go).
- Independent Promises return after persistence; subsequent calls recheck conflicts/approval/targets. [Preparation](../internal/tools/local/parallel.go).
- Active directory subscribers share watches; last release closes them. [Watch pool](../internal/fileview/watch_pool.go).
- Same watch revision checks metadata; changed state compares content, and save rechecks originals. [Probe](../internal/fileview/editor_probe.go).

## Skill catalog and reference files

- Bootstrap locks directories/checks embedded collisions; ordinary startup publishes missing files and batches directory sync. [Bootstrap](../internal/config/bootstrap/skills.go).
- Refresh compares within manifest bounds and atomically replaces changed regular files/permissions, preserving extras. [Refresh](../internal/config/bootstrap/refresh_skills.go) · [Files](../internal/config/statefs/files.go).
- Catalog/autocomplete metadata reuses one second, rescanning changed roots; snapshots obey redaction/lifetime/capacity. [Catalog](../internal/skills/catalog.go) · [Retention](../internal/skills/catalog_retention.go).
- Reference reads use one verified handle and UTF-8-aligned pages; only image processing needs decode admission. [Resources](../internal/skills/resources.go).
- Executions retain read instructions without duplicates while original results remain; compaction relinks required instructions. [Context](../internal/agent/context/skill_reads.go).

## Browser observations and sessions

- Reuse unchanged helper snapshots only when baseline revision, conditions, URL and redaction agree; otherwise obtain full observations. [Inspection](../internal/tools/browser/inspect.go).
- Read text/errors/screenshot/current address together. Sessions own temporary UTF-8 blocks/cursors; consumed blocks are released and read observations become context markers after valid decisions. [Paging](../internal/tools/browser/paging.go) · [Context](../internal/agent/run/observation_pages.go).
- SQLite applies the same boundary before hydration. [Stored observations](../internal/storage/sqlite/observation_context.go).
- Catalog availability checks installation/executable metadata; session startup verifies helper integrity. [Availability](../internal/tools/browser/runtime/availability.go) · [Sessions](../internal/tools/browser/session.go).
- Managed Chrome separates download/selection locks and retains in-use versions until release. [Versions](../internal/tools/browser/runtime/managed.go) · [Leases](../internal/tools/browser/runtime/chrome_use.go).

### Web document retrieval

- Reuse DNS-validated addresses for same-origin connections/resources. [Transport](../internal/tools/browser/webfetch/client.go).
- HTML uses temporary Chromium and one DOM parse for Markdown; text/Markdown/cursors read directly. [Process](../internal/tools/browser/chromium/process_unix.go) · [Documents](../internal/tools/browser/webfetch/document.go).
- Return connections/browser after processing under response/resource/process budgets.
- Allocate batch page budgets from remaining model context; unread blocks and delivered pages have separate lifetimes. [Budget](../internal/agent/run/webfetch_budget.go).
- Browser/WebFetch share block storage/release. [Blocks](../internal/tools/observation/body.go) · [Contract](tools.md#web-document-retrieval).

## Images and previews

- Inspect headers before decode reservation; originals remain immutable. [Decoder](../internal/media/imagefile/decode.go) · [Memory](../internal/processmemory/).
- Send supported compressed formats directly; convert representative frames otherwise. [Formats](images.md#view_image).
- Browser previews resize small attachments serially, otherwise use bounded server thumbnails; retain original model inputs. [Preview](../webui/src/shared/lib/image-preview/).
- Remove cards/revoke URLs; thumbnail reads recheck source/access and coalesce identical conversions. [Cache](../internal/serverapi/thumbnail.go).

## Server events and original reads

- Session retirement owns writer and reader cleanup. Reopening and deletion wait outside the state mutex and honor cancellation. [Resources](../internal/commands/server/job.go) · [Deletion](../internal/commands/server/delete.go).
- Task and observer lifetimes differ; deliver ordered deltas/bounded snapshots. [Projection](../internal/commands/server/stream_projection.go).
- Concurrent observers share redacted events/JSON. [Cache](../internal/serverapi/event_cache.go).
- UI combines task/file subscriptions in one WebSocket with ACK bounds and cursor/snapshot recovery. [Observer](../internal/serverapi/ui_observer.go).
- Original pages recheck access/redaction, reuse same session/source/revision and release with session. [Detail cache](../internal/serverapi/detail/cache.go) · [Admission](../internal/serverapi/admission/budget.go).

## TUI input and presentation

- Interface text and numeric formatting use immutable, lazily initialized language catalogs. The RSS label is cached by rounded value and active language. [Catalogs](../internal/tui/locale/catalog.go) · [Memory label](../internal/tui/session/memory_usage.go).
- Input retains grapheme checkpoints and invalidates edited suffixes. [Boundaries](../internal/tui/input/boundaries.go).
- Markdown reuses settled blocks/parses mutable tails; syntax/width changes invalidate affected layout. [Parser](../internal/tui/markdown/stream.go).
- Viewports use sparse line indexes; source/navigation and rendered cache lifetimes differ. [Index](../internal/tui/viewport/markdown_index.go) · [Shared budget](../internal/tui/viewport/cache_budget.go).
- Bound height reuse, choose visible ranges, then release hidden render state. [Preparation](../internal/tui/viewport/prepared.go).
- Matching source/display conditions hand parsed completion to history and release working state. [Handoff](../internal/tui/viewport/completion.go).
- Thinking and tool folds retain source-height indexes; reopening/width changes recheck conditions. Cold expanded originals share a bounded inline preparation budget and defer larger work until visible. [Folding](../internal/tui/viewport/folding.go) · [Deferred layout](../internal/tui/viewport/deferred.go).
- One existing detail worker handles selected layout preparation and original reads. Source, width and fold state bind results; cancellation retains the slot until completion. Display caches and visible copy fragments release inactive derived resources. [Preparation](../internal/tui/viewport/layout_request.go) · [Worker](../internal/tui/session/detail_layout.go).
- Sort/measure keymaps once per frame for height/drawing. [Keymap](../internal/tui/view/keymap.go).
- Classify commands on edit revision; revalidate submission and assign new revisions to restored drafts. [Classification](../internal/tui/session/input_command.go).
- Determine meaningful streamed Thinking on snapshots. [Stream state](../internal/tui/session/chat_state.go).
- Coalesce team text and refresh usage/model activity together; preserve approval/departure/completion order and saved answers after cancellation. [Delivery](../internal/tui/session/request_delivery.go).
- Header-only usage/activity changes avoid full chat redraw; content/retry/control updates target affected regions. [Event loop](../internal/tui/session/event_loop.go).

## WebUI state and rendering

- TanStack Query owns server data; Zustand owns drafts, selection and live presentation. Inactive reads have count and byte limits. [Cache policy](../webui/src/pages/workspace/api/cache-policy.ts).
- Conversation history owns its cursor, four-page window of 32 summaries, stable row projections and saved/live boundary. The view owns focus and scroll position. [History](../webui/src/pages/workspace/model/use-conversation-history.ts) · [Viewport](../webui/src/pages/workspace/ui/chat/use-history-viewport.ts).
- Live output remains visible until durable history confirms it. [Handoff](../webui/src/pages/workspace/model/history-handoff.ts).
- Reducers validate cursor/epoch once and return accepted original frames. Cache/queue effects reuse that committed receipt; replay-only batches preserve state identity and do not notify. [Projection](../webui/src/pages/workspace/model/stream-projection.ts) · [Effects](../webui/src/pages/workspace/api/events.ts).
- Hidden bodies freeze while approvals, completion and queues continue. Consumers share visibility and modal observation; the last owner releases DOM and store listeners. [Presentation](../webui/src/pages/workspace/model/presentation.ts).
- Unsaved checks run only on input/queue/file-dirty changes. Independent recovery retains its warning after workspace unmount. [Unsaved state](../webui/src/pages/workspace/model/unsaved-work.ts).
- Chat, sessions, files, skills and queues virtualize visible rows with stable keys and retain focused or dragged rows. Normal flow and segment spacers bound mounted DOM. [Window](../webui/src/shared/ui/virtual-window/index.tsx) · [Files](../webui/src/pages/workspace/ui/files/directory-column.tsx).
- Markdown has a separate budget. Built-in syntax reuses settled nodes and finalizes tails; extensions finalize whole documents. Completion releases incremental caches. [Budget](../webui/src/shared/ui/markdown/render-budget.ts) · [Patch](../webui/patches/README.md#streaming-markdown).
- Completion rows and composer metrics share immutable Intl formatters by locale. The page retains at most eight bundles; translated labels are resolved during rendering. [Measurements](../webui/src/pages/workspace/ui/chat/format-statistics.ts).
- Composer applies UTF-8 deltas only to confirmed native ranges; IME/paste/uncertain ranges use full checks. [Input](../webui/src/pages/workspace/model/use-input-edit.ts).
- Syntax highlighting uses separately bounded CSS Highlights; edits/preview/close release ranges, excess falls back to plain editing. [Syntax](../webui/src/shared/ui/code-editor/syntax.ts) · [Editor](../webui/src/shared/ui/code-editor/index.tsx).

## Builds and static assets

- Vite/React Compiler separate initial dependencies/lazy features. [Build](../webui/vite.config.ts).
- Identical assets reuse validated gzip output; the server reads compressed embedded assets. [Generation](../devtools/cmd/uiassets/compression.go) · [Delivery](../internal/webui/assets.go).
- Hashed assets use long-lived caching; HTML, favicon and build metadata revalidate. Generated MECA CSS includes inherited Neutral styling.
- tui excludes server/UI; server excludes terminal/conversation CLI/desktop UI/WebUI/cookies; full includes all paths/assets.
- TUI and server builds are independent of Bun and generated frontend assets. [Distribution boundaries](development.md#distribution-build-boundaries) · [Bundle budgets](development.md#embedded-webui).

## Operational logs

- One bounded writer queue with separate warning slots; aggregate repeats before field encoding and count dropped entries.
- Shutdown drains/joins; execution preserves event order independently of logging.
- [Limits](diagnostics.md#lifetime-and-retention) · [Queue](../internal/diagnostics/logger.go) · [Writer](../internal/diagnostics/writer.go).
