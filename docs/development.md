# Development guide

One Go module and the cmd/meca composition root build tui, server and full. Build constraints select presentation/server adapters; full embeds a static WebUI SPA.

- [Product](../SYSTEM.md) · [Contribution policy](../CONTRIBUTING.md).

## Responsibilities and dependencies

[SYSTEM.md](../SYSTEM.md) owns package boundaries and state ownership. Feature guides own observable contracts; this guide owns implementation checks and reproducible verification commands.

- Compose dependencies at `cmd/meca`; keep SQL, transport formats and terminal framework types at their adapters.
- `agent/tool.Definition.Clone` owns nested schema copies. Model-facing definitions do not lend mutable execution contracts.

### Tool input acceptance

- The owning catalog supplies model descriptions, input signatures and execution validation. Code Mode generates summary/`Args` comments from that metadata; keep units, optional fields and nested input paths consistent.
- Local action reasons tell the model to use at most 64 Unicode code points. The local parser accepts up to 128 without truncation; rejected input still reports the advertised rule. Other fields and external-app contracts keep their declared limits.
- Verify accepted reason text through admission, preparation and execution, including calls above the parsed-argument cache budget. Verify that 129 code points are rejected before effects and preserve the 64-code-point limit in schemas, generated guidance and failure feedback.

## Change criteria

- Inspect callers, contracts, tests, state, resources and failure paths before editing.
- Prefer functions/native features; require current consumers for abstractions, caches, concurrency and dependencies.
- Parse external input at boundaries, recheck current targets and instructions before effects and never replay uncertain work.
- Propagate context.Context through cancellable I/O and give async resources joined cleanup.
- Use registered diagnostic codes/messages. Behavior changes need reproductions; documentation/mechanical changes need diff/reference checks.
- Authored code/scripts fit 350 physical lines with Purpose/Pattern/Usage/Related headers; generated/vendor exceptions are explicit.
- Keep secrets/private source out of fixtures, reports, logs, captures and commits. Reject unsupported formats without altering originals.
- Write documentation in English and keep each current feature contract in its owning guide. Summaries link to that contract; build and verification procedures belong in this guide.

## Dependencies and distribution

| Input | Owner |
| --- | --- |
| Product Go | [go.mod](../go.mod) |
| Development tools | [devtools/go.mod](../devtools/go.mod) |
| WebUI | [package.json](../webui/package.json), bun.lock |
| Browser helper versions/hashes/platforms | internal/tools/browser/runtime/assets.go |
| Managed Chrome | runtime/stable.go and managed.go |
| Vendor/patch/notices | [Clipboard](../third_party/clipboard/MECA.md), [WebUI patches](../webui/patches/README.md), [notice inputs](../webui/licenses/README.md) |

- Pin direct dependencies and separate development tools. Updates review maintenance, licenses, runtime cost, platforms and notices.
- Code Mode embeds modernc.org/quickjs and esbuild Go APIs without file/module loaders or OS helpers.
- The request loop commits results and resumes JavaScript. Workers execute prepared operations. Local and team catalogs define built-in functions. `internal/tools/routing` combines them with the selected app catalog, and `internal/agent/run` owns fallback output.
- [Tool extension](development.md#tool-input-acceptance) · [Storage](memory.md#storage-format-and-integrity).

### Source builds

- Require Go 1.27.5 or later; full UI also needs Bun 1.4.4 or later. Run from the repository root.

```sh
# tui
go build -tags=godbus_no_tcp,tui -trimpath -o bin/meca ./cmd/meca

# server: no Bun or UI outputs
go build -tags=godbus_no_tcp,server -trimpath -o bin/meca ./cmd/meca

# full
sh scripts/build-ui.sh
go build -tags=godbus_no_tcp -trimpath -o bin/meca ./cmd/meca
```

- Install with ./bin/meca install. godbus_no_tcp excludes D-Bus TCP/nonce-TCP in Linux folder selection.
- Keys use local encrypted storage. [Recovery](configuration.md#api-key-encryption-and-recovery).
- Build outputs, generated UI assets and live state stay untracked.

### Distribution build boundaries

- tui excludes server assembly/WebUI. server excludes TUI, conversation CLI, clipboard, desktop picker, browser auto-open, UI assets/cookie auth/routes. Untagged builds are full; tui/server together are invalid.
- All variants share providers/tools/teams/skills/storage. execution_local.go/execution_server.go choose composition; ui_policy.go/ui_disabled.go choose browser boundaries.
- Full-only uiState owns cookies/observers; shared transports own bearer/first-socket-frame authentication, TLS, Host and Origin.

```sh
GOFLAGS='-tags=tui,godbus_no_tcp' go test ./cmd/meca ./internal/commands/startup
GOFLAGS='-tags=tui,godbus_no_tcp' go test ./cmd/meca -run '^TestTUIExecutable$'
go list -tags=tui,godbus_no_tcp -deps ./cmd/meca
GOFLAGS='-tags=server,godbus_no_tcp' go test ./cmd/meca ./internal/commands/startup ./internal/serverapi ./internal/commands/upgrade
sh scripts/release/distributions.sh tui
sh scripts/release/distributions.sh server
```

- Verify before and after UI generation; pre-existing bundles must remain excluded from tui/server. Generated bundles require !tui && !server constraints.
- [Publication](releases.md).

### Development tools

- Use go tool -modfile=devtools/go.mod from the root.

| Tool | Scope |
| --- | --- |
| Staticcheck / go vet | Errors, API misuse and unnecessary operations |
| govulncheck | Vulnerabilities and reachable calls |
| deadcode | Production/test/platform reachability |
| diagnosticscheck | Central diagnostic contract bypass |
| benchstat | Controlled performance comparisons |
| GoReleaser / nFPM | Distribution/package configuration |

- Review findings with callers/platforms/tests; no blind deletion or broad suppression.
- Build tools for the host before setting target GOOS/GOARCH for cross-platform analysis.

## Change verification

Run the affected feature first through [check.sh](../scripts/test/check.sh). Expand to the shared suites when commands, wire contracts or common fixtures change. Run from the repository root.

| Command | Scope |
| --- | --- |
| `sh scripts/test/check.sh agent` | Agent, team execution, process memory and skills |
| `sh scripts/test/check.sh tools` | Tools, file scopes, file views and media |
| `sh scripts/test/check.sh provider` | Providers, external host and redaction |
| `sh scripts/test/check.sh server` | Server, browser adapters and HTTP encoding |
| `sh scripts/test/check.sh storage` | Storage, migrations and original content |
| `sh scripts/test/check.sh tui` | Terminal, commands and search |
| `sh scripts/test/check.sh config` | Configuration, installation and upgrade |
| `sh scripts/test/check.sh unit` | Default shared Go suite with the server build tag and short tests |
| `sh scripts/test/check.sh race` | Shared concurrent ownership checks |
| `sh scripts/test/check.sh scripts` | Documentation links, runner cleanup and fuzz registration |
| `sh scripts/test/check.sh web` | Build and embed the UI, run units, host replay, asset budgets and Astryx Doctor |
| `sh scripts/test/check.sh browser` | Required Chromium smoke tests against the current embedded UI |
| `sh scripts/test/check.sh browser files` | One [browser feature](../webui/e2e/). Use `all` for all behavior cases or `performance` for isolated probes |

Browser features are `access`, `appearance`, `chat`, `composer`, `files`, `settings`, `team`, `tools` and `workspace`. Build with `web` before running browser checks or full-distribution executable tests. Chromium runs every behavior case. Firefox and WebKit also run files ending in `.cross.spec.ts`. Use native Go package commands for individual tests.

For full source verification after building the embedded UI, run the following checks.

```sh
export GOFLAGS='-tags=godbus_no_tcp'
sh scripts/test/check.sh scripts
gofmt -l cmd internal scripts
go test ./...
go vet ./...
go tool -modfile=devtools/go.mod staticcheck ./...
go tool -modfile=devtools/go.mod govulncheck ./...
go -C devtools run ./cmd/diagnosticscheck -C=.. ./...
go -C devtools test -race ./...
go build ./...
go mod verify
```

| Change | Additional checks |
| --- | --- |
| Concurrency/cancellation/lifetime | Relevant race tests |
| Dependencies | govulncheck |
| CLI/install/distribution/model tools | Full non-short cmd/meca and startup suites per build tag; server also serverapi/upgrade |
| Server contract | Update proto and Go/TS bindings together; [generation](server.md#development-and-generation) |
| Prompts | Inspect actual system/project/Code Mode/skill/error inputs; controlled output and isolated actual-model conversation |
| Code Mode | Generated input documentation, provider delivery, private reason acceptance, instruction-boundary deferral, initialization cancellation, UTF-8 budgets, completion-driven follow-ups, conflicts, denial and persistence failure |
| Fallback output | Null versus missing returns, truncation, redaction, completion order and uncertain commits |
| Documentation | Offline link/anchor/path checks, executable examples and source-contract review |

### Memory and storage verification

- Verify automatic compaction, required instructions, native call/result groups and resource release with `go test ./internal/agent/compact ./internal/agent/run ./internal/processmemory`.
- Original reads cover indexed large messages, tool fields, composed leaves, Unicode boundaries, selected-block corruption, complete-stream verification, redaction revisions and Team provenance. Run `go test ./internal/storage/content ./internal/storage/sqlite ./internal/serverapi/detail`.
- API/TUI paging must retain accepted originals, avoid complete event hydration for supported fields and release derived storage on fold, replacement, view change, cancellation and shutdown.
- Compare cold original supply, allocation, sampled heap/RSS and database size with `go test ./internal/storage/sqlite -run '^$' -bench 'BenchmarkOriginal(Projection|StorageFootprint)' -benchtime=3x -count=3 -benchmem`. Use identical inputs and build settings; report full-source verification and storage costs separately.
- Compare raw JSON syntax against `encoding/json.Valid`, including fragmented escapes, duplicate names, large scalars and the nesting-depth boundary. Run `go test ./internal/storage/content -run '^$' -fuzz '^FuzzRawJSONSyntax$' -fuzztime=30s`. Callbacks remain provisional until syntax, length and digest verification succeeds.
- Migrations cover public/private databases, same-version revisions, checksums, unsupported-version preflight, corrupt-source rollback and idempotent retry. Run `go test ./internal/storage/sqlite -run 'Test(SessionMigration|VisibleTimelineMigration|BlockMigration)' -count=1`, `go test ./internal/config -run TestUpgrade` and `go test ./internal/commands/upgrade -run '^TestUpgradeDistributionAcceptance$' -count=1`.
- Visible history and commit performance use `BenchmarkVisibleHistoryHidden`, `BenchmarkContextCommit`, `BenchmarkJournalTransaction` and `BenchmarkSessionFootprint`. Verify image-only messages, hidden peer context, ordering and migration backfill.

### Test inventory and acceptance

| Layer | Entry point | Required environment |
| --- | --- | --- |
| Shared documentation | `python3 -B scripts/test/documentation.py` | Python and Git; local paths/anchors checked offline |
| Verification scripts | `python3 -B -m unittest discover -s scripts/test -p '*_test.py' -v` | Python; temporary fixtures and stub commands |
| Product Go | `go test -tags=godbus_no_tcp ./...` | Repository Go toolchain, current embedded WebUI assets, deterministic providers and isolated files |
| Development commands | `go -C devtools test -race ./...` | Development Go toolchain |
| Browser units/types/host replay | `bun run --cwd webui verify` | Pinned Bun/dependencies |
| Embedded browser behavior | `bun run --cwd webui test:e2e --project=chromium` | Current embedded assets and Playwright browser |
| Browser measurements | `bun run --cwd webui test:performance` | Chromium; controlled timing/resource workload |
| Native and Linux acceptance | Integration profiles below | Explicit browser/runtime or Docker environments |

- Full go test covers functions/APIs, real CLI file effects, export, install and upgrade. -short omits executable/some installation paths for iteration.
- Use fixtures, t.TempDir and httptest, excluding live credentials, user projects and paid calls.
- Retain tests with distinct observable behavior, failure, cancellation, ordering, security or ownership contracts. Remove obsolete behavior checks, implementation mirrors, arbitrary catalog counts and duplicated assertions without additional coverage.
- Run benchmark fixtures once after changing shared catalogs or measurement contracts; ordinary `go test` does not execute benchmarks. Use controlled repeated samples for performance comparisons.
- Retries use controlled clocks; stream/connection tests use local HTTP. Prompt tests compare context-dependent intent/scope/effects.
- [Contracts CI](../.github/workflows/contracts.yml) gates releases and pull requests with documentation/script checks, the complete shared server-tag Go suite, vet, Staticcheck, reachable-vulnerability scanning, a bounded product race suite, randomized parser/codec exploration, development-tool tests and integration acceptance. Linux integration runs WebUI units, reference-host replay, budgets and Doctor on the same embedded build used by the host scenario. Release checks cover the full distribution after generating assets.
- Ordinary Go tests execute fuzz seeds. Run `sh scripts/test/fuzz.sh 5s` for randomized exploration of all parser/codec targets; use `60s` locally or through the Contracts manual workflow for broader exploration. The verification-script suite rejects missing, stale or duplicate fuzz-runner registrations. Keep reduced failing inputs in the owner's `testdata/fuzz/` corpus. A seed-only pass does not establish a fuzz run.
- WebUI `check` and `verify` include `test:types`, which compiles `tests/*.typecheck.ts` separately from runtime unit tests. `verify` also runs the reference-host client; `test` alone checks runtime units.
- Each browser case owns its server, temporary home, prompts, sessions and cleanup. Choose `archive` for saved history, `externalHost` for app integration and `skillTest` or `test.use({ bundledSkills: true })` for bundled skill documents. Only skill fixtures publish the full skill tree. Keep browser artifacts in Playwright’s `info.outputPath`.
- Documentation checks cover all shared Markdown, relative links, references, local images, heading fragments and exact path casing; examples inside code/frontmatter are excluded. Remote URL availability and semantic correctness still require source review.

| Test input | Location |
| --- | --- |
| Model execution fixture | internal/agent/modeltest |
| Provider transport fixture | Owning protocol package |
| Shared setup / benchmarks | *_fixture_test.go / *_bench_test.go |
| Frontend unit tests | Beside state/API/history owners |
| Browser flows | `webui/e2e/<feature>/` with shared browser actions in `webui/e2e/fixture.ts` |

## Optional-environment integration verification

Run `scripts/test/integration.py` to execute the acceptance checks omitted by ordinary environment-independent tests. Python 3.9+, the repository Go toolchain and network access for official runtime downloads are required.

```sh
python3 scripts/test/integration.py all
# Profiles can also run independently:
python3 scripts/test/integration.py native
python3 scripts/test/integration.py linux
python3 scripts/test/integration.py ui
```

| Profile | Requirements and acceptance |
| --- | --- |
| `native` | macOS/Linux; download and execute the pinned helper and official Stable Chrome, then verify actions, capture limits, crash recovery, process release and WebFetch network restrictions |
| `linux` | Local amd64/arm64 Linux Docker engine; run real X11 clipboard input, simulated WSL PowerShell input, and mount/read-only/non-root installation recovery |
| `ui` | Bun; build current embedded assets, run installed diagnostic scripts through Playwright CLI and verify external-host settings in the embedded UI. Linux needs Playwright Chromium system libraries (`bun run --cwd webui playwright install-deps chromium`) |
| `all` | Run `native`, `linux` and `ui` |

- Required Go cases must report PASS; missing cases, skips and failures reject the profile. Helper entry points remain conditional in ordinary suites and run through their owning clipboard/browser scenarios.
- Each invocation owns a private system temporary directory and isolated fixture homes. Playwright IPC uses a separate short-lived directory under `/tmp` to fit Unix socket path limits. Success, failure, SIGINT, SIGTERM and SIGHUP stop and join active work, remove temporary downloads/output and release owned containers/images. Native fixtures observe cancellation before executing their existing process cleanup. Forced process termination or host loss cannot run handlers.
- Linux display containers use a read-only filesystem, no network and an unprivileged user. Only their private `/tmp` is executable so the mock PowerShell fixture can run. Host clipboard/display sockets are not mounted.
- Existing Playwright browser caches are reused without modification. Missing browser downloads and all test output stay in the invocation's temporary directory. UI build inputs/outputs remain in their normal ignored build locations; the runner creates no repository `.local/` reports.
- [Integration CI](../.github/workflows/integration.yml) runs native/UI profiles on Linux and macOS and the isolated Linux profile on Linux. Contracts and release gating include these jobs.

## Terminal localization

- [internal/tui/locale](../internal/tui/locale/) owns supported choices, native names and complete per-language JSON catalogs, divided by presentation topic. Use canonical app keys and English source descriptions; keep literal content outside translation calls.
- `golang.org/x/text/message` owns localized numeric formatting; `feature/plural` selects singular forms. Catalog entries contain `other` and optional `one` printf messages. Keep their argument types and positions consistent; supply `one` only where the locale has that plural category.
- Prepare a language catalog on first use. Process-owned resources are immutable and bounded by the eight supported languages. Reuse fixed labels and string-only templates; format numeric and plural messages with the selected printer.
- Keep resident-memory quantization in integer arithmetic. Its single cached display label is keyed by rounded value and language; changing either refreshes it.
- [internal/commands/catalog.go](../internal/commands/catalog.go) owns fixed command names and English description defaults. TUI and WebUI localize descriptions at presentation time. Command names and executable syntax never vary by language.
- Verify complete catalogs, printf argument preservation, regional locale selection, narrow language menus, literal previews, saved-preference adoption, Unicode editing and native terminal restoration.

## Platform verification

| Boundary | Native checks |
| --- | --- |
| Terminal | Keys, IME, mouse, resize and restoration |
| Clipboard | Isolated image/file fixtures, empty/oversized input and cancellation |
| WSL | Interop, with/without WSLg and without Windows PATH |
| Credentials | Permissions, ownership, symlink rejection, installation, reinstall, concurrent writes, rotation, backup/restore and removal |
| Install/removal | Ordinary folders, direct/nested mounts, read-only and permission-recovery retries |

- Linux non-root/volume checks: sh scripts/install/test-linux.sh; Docker required, mandatory skips fail.
- Full PTY/install/upgrade after UI generation: GOFLAGS=-tags=godbus_no_tcp go test ./cmd/meca ./internal/commands/upgrade.
- Source installer: go test ./scripts/install.
- Distinguish native execution, cross-build and mocked verification; report missing environments accurately.

## Performance and long-lived resources

- The feature owner manages reservations, release and invalidation. [Architecture](../SYSTEM.md#resource-ownership) and [memory policy](memory.md#resource-ownership) define the boundaries.

### Performance change criteria

- Separate input/execution/storage/presentation budgets. Specify cache ownership, invalidation, capacity and release.
- Compare identical input/environment across cold, warm and cleanup paths; include reuse/readback tradeoffs.
- Measure allocation, retained heap, RSS, I/O and latency separately; never convert a local function result into model TPS.
- Exercise benchmark fixtures and host retention separately from latency comparisons:

```sh
go test -tags=godbus_no_tcp ./... -run '^$' -bench . -benchtime=1x
go test ./internal/host -run '^$' -bench 'BenchmarkHost(Catalog|Responses|Codec)' -benchmem -count=6
go test ./internal/host -run '^$' -bench BenchmarkReplayRetention -benchmem -benchtime=1x
go test ./internal/tools/browser -run '^$' -bench '^BenchmarkBrowserObservationHeap$' -benchtime=128x -benchmem
```

- `BenchmarkBrowserObservationHeap` reports allocation, sampled peak and retained heap for one/eight workers. These observations have no machine-independent acceptance threshold; deterministic admission, artifact-budget and native process-release tests remain regression gates.
- Host replay measurements fill 128 completed calls with 16,384 responses each, collect garbage, sample heap/RSS, close the registry and sample heap again. Payload reservations and replay fingerprints are separate resources. A closed registry releases blocked admission and delivery readers.
- [Body limits](configuration.md#body-limits) · [Server limits](server.md#events-reconnection-and-lifetimes).

### Terminal fold preparation

- Thinking and tool output share fold indexes and a 16KiB per-frame allowance for cold expanded source. Existing incremental streams reuse their normal parsing path. Larger cold originals keep provisional heights and a loading row until the visible block is prepared. Cached-height Markdown replies exposed by folding recover evicted rows through the same worker.
- The existing detail-worker slot owns both original reads and layout calculations. Only one can be outstanding; folding, scrolling, resizing and view changes abandon obsolete work without overlapping replacements. Parser calls finish before cancellation is observed at the next preparation boundary; shutdown joins the worker.
- Admit results only for the current source, width, live/completed state, fold selection and history revision. Preserve record/row anchors as provisional heights settle and retain known prefix heights during cold appends. A failed preparation remains visible and retries on a new source or presentation change. Standalone block Count/Window calls remain synchronous and exact; deferred work belongs to the interactive transcript.
- Parsed rows, plans and visible-window caches share the existing 16MiB cache budget; source-bound sparse height indexes remain separate. Large prepared windows clone only visible text and adjacent copy fragments before releasing larger derived representations. Accepted originals remain under their source owner; folding does not free those originals. Cache accounting is separate from parser scratch and total process RSS.
- Compare input-frame cost separately from selected-block preparation and retained display bytes:

```sh
go test -tags=godbus_no_tcp,tui ./internal/tui/viewport -run '^$' -bench '^BenchmarkFoldFrame$' -benchtime=10x -count=5 -benchmem
go test -tags=godbus_no_tcp,tui ./internal/tui/viewport -run '^$' -bench '^BenchmarkVisibleFoldPreparation$' -benchtime=3x -benchmem
go test -race -tags=godbus_no_tcp,tui ./internal/tui/viewport ./internal/tui/session -run 'TestDeferred|TestDetailLayout|TestDetailRead|TestThinkingFold|TestLiveTool' -count=1
```

- Verify first expansion, repeated toggles, deferred offscreen blocks, Unicode copy/soft wraps, resize/source/fold rejection, input during preparation, cancellation/reopen, failure admission and resource release. Large tool originals use `Ctrl+PgUp/PgDn`; verify page-boundary Unicode, masking, cache reuse and release on fold/shutdown. Run native PTY checks for actual key delivery and terminal restoration.

### PGO build ownership

- scripts/performance/pgo.sh generates engineworkload profiles and cleans temporary data.
- Workload: go test -tags=godbus_no_tcp,engineworkload ./cmd/meca -run '^TestEngineWorkload$'.
- Profiles depend on source/toolchain/platform/workload; confirm representativeness/effect before use and keep them untracked.

### Model representation verification

Deterministic tests verify JSON equivalence, admission, token-comparison decisions and release of temporary reservations.

```sh
go test ./internal/agent/context/representation
go test ./internal/agent/context/representation -run '^$' -fuzz '^FuzzRepresentation$' -fuzztime 30s
go test ./internal/agent/context/representation -run '^$' -fuzz '^FuzzJSONStrings$' -fuzztime 30s
go test ./internal/agent/context/representation -run '^$' -bench 'BenchmarkRepresentation|BenchmarkSelectorUnavailable' -benchmem
```

- Preserve exact string values, numeric notation, key/array order and call/result relationships. Duplicate keys, unsupported bodies and already compact inputs retain their originals.
- Controlled comparators cover the 32-token adoption threshold, failure disabling, cancellation and reservation release without network inference.
- Body-token comparisons remain separate from whole-request provider usage, cost and throughput.
- [Selection contract](models.md#lossless-model-representation) · [Representation owner](../internal/agent/context/representation/).

## Embedded WebUI

- React/Astryx/TypeScript/Bun/Vite static SPA, FSD layers/public APIs. internal/webui serves assets without a JS server.
- theme.ts owns theme source, layout-theme.ts shared size/text flow, editor.css editor-adapter presentation. Do not edit generated CSS/icons/bundles.
- Build converts SVG assets to components rendered through Icon. Browser tests prefer roles/labels/test IDs.
- After confirming a browser session, load the workspace module and capabilities concurrently. Mount the resolved workspace directly. Keep login lazy for unauthenticated sessions and keep recovery independent of either lazy module.
- [Vite](../webui/vite.config.ts) splits startup packages into `react`, `astryx`, `tanstack` and `initial-deps`. Assign React first, then shared packages before the two library scopes. Group application code shared at startup in `startup-shared`. Keep all groups scoped to `$initial` so optional views stay lazy.
- [Design](../webui/DESIGN.md) · [Patches](../webui/patches/README.md).
- [shared/i18n](../webui/src/shared/i18n/) owns supported choices, complete JSON catalogs and active-catalog loading. Use namespaced app keys through Astryx’s public ICU translator, with values for interpolated/plural messages.
- English and Korean are startup catalogs; other app/Astryx catalog pairs load together on demand. Catalogs supply app keys and public Astryx message overrides for untranslated controls. Reject stale activations and release failed loader entries for retry. Keep every catalog complete against the English key type.
- Format human-facing metrics with the provider locale and preserve int64 counts. Share immutable Intl formatter bundles by locale, retaining at most eight for the page lifetime. Retain app feedback as message keys or error identities until rendering. Keep native language names tagged with their language and update the document lang before paint.
- Language checks cover ordered browser preferences, regional defaults, persistence, ICU plurals, failed-load retry, raw content and draft/editor preservation across desktop/narrow layouts.

```sh
sh scripts/test/check.sh web
```

| Check | Contract |
| --- | --- |
| test:built | Check the current build’s asset budgets, WebUI units, reference host and both Doctor targets |
| verify | TypeScript/app and type contracts, Biome, Oxlint, Knip, Steiger, units and reference-host replay |
| bundle:budget | Each minified JS file up to 500 kB before compression, initial load/preload gzip up to 640 KiB, total gzip up to 1536 KiB |
| analyze | Initial/lazy dependency composition |
| Doctor props | @typescript/typescript6 compiler API alongside TypeScript 7 |

- Use the Bun version pinned in [package.json](../webui/package.json) for CI and reproducible builds. Knip checks the TypeScript graph. Vite resolves the CSS imports from [base.css](../webui/src/app/styles/base.css) and packages the generated theme. Review lockfiles, notices and patches on updates. [Budget implementation](../webui/scripts/bundle-budget.ts).

### Astryx checks

- Core/Neutral/CLI use matching stable versions. Review `upgrade --from <version> --path .` before `--apply`; inspect manual findings/generated files.
- Doctor dist inspects delivery/CSS; Doctor . inspects source styles/icons. Compare warnings with public APIs/tokens/intended registration/rendering.
- Vite chunk notices describe uncompressed individual JS, separate from initial gzip/lazy boundaries. Fix build/type/behavior failures; never broadly suppress findings.

### Browser performance and recovery ownership

| Owner | Contract |
| --- | --- |
| shared/api | HTTP, reply validation, read deadlines, auth lifetime and large-request encoding |
| workspace/api/observer | Shared task/file WebSocket, reconnect/page restoration |
| workspace/api/directory | Revision-bound directory pages and read-only reuse of fresh, active listings in the folder tree |
| workspace/model | Admission, queue, input budgets, documents and durable handoff |
| workspace/model/draft-positions | Stable ordering metadata for active history groups and live rows. Read changing bodies from the latest visible snapshot by slot |
| workspace/model/use-conversation-history | History cursors, four-page windows of 32 summaries, stable row projections and durable acknowledgement |
| workspace/ui/composer/use-composer-triggers | Cancel superseded skill lookups before transport. Delay typed prefixes by 120 ms. A palette opening retains up to eight exact searches for its workspace |
| shared/ui/code-editor | Verify unchanged prefix and suffix before counting a small edit incrementally. Fall back to bounded UTF-8 encoding for uncertain changes. Keep undo and redo within the shared 8 MiB text budget |
| shared/lib/reload and shared/ui/recovery | Unsaved protection and independent recovery |
| shared/ui/markdown and code-preview | Paging, incremental work and wrapping |
| shared/lib/image-preview | Derived pixels/decode budgets/URL lifetime |

- Check accepted work/unsaved drafts across reconnect, auth expiry, lazy failures and restored pages.
- Cover hidden completion/queues and virtual focus/drag lifetime. Units: bun run --cwd webui test.
- Playwright builds the Go fixture once; each case owns a temporary home, mock model, server and cleanup. Create expensive inputs only for cases using them.

```sh
sh scripts/build-ui.sh
bun run --cwd webui playwright install --no-shell chromium
bun run --cwd webui test:e2e:smoke
bun run --cwd webui test:e2e --project=chromium
```

- @smoke is release-required; missing server/mandatory skips fail. Install Firefox/WebKit and select their projects for portable coverage.
- TLS/HTTP2: MECA_UI_TLS=1 plus absolute MECA_UI_CERTIFICATE/MECA_UI_KEY test paths.
- `test:performance` collects INP, CLS, LCP and cold login, cold restoration and warm transfer samples. The page records login focus and the first appearance of workspace tabs. Readiness is sampled after two animation frames following login focus or the appearance of a visible, enabled composer and a workspace group. Compare medians on the same fixture and browser. Missing vitals fail.
- Resource-lifetime profiling measures post-GC heap, DOM/listeners, Highlights and object URLs after streaming, repeated settings/editor transitions and image removal. Reduced motion excludes transient animation DOM; verify highlight creation/release. MECA_UI_HEAP_SNAPSHOTS=1 adds warm/cycled snapshots.
- The lifetime profile checks stable documents, DOM nodes and listener counts, and limits post-GC heap growth across cycles 10–30 to 2MiB. Its JSON samples remain in ignored test output; initial lazy-code growth is measured separately.
- Distinguish V8 code/browser cache growth from retained app objects; browser heap is not process RSS.
- Playwright CLI covers screens/input/network, narrow viewports, keyboard, forced colors and reduced motion. Scope actual Safari IME, screen readers, HTTP versions and bfcache separately.
- Connection files, cookies, traces, captures and logs remain local outputs.

## Repository contents

| Content | Git policy |
| --- | --- |
| README/SYSTEM/CONTRIBUTING/SECURITY/docs | Current usage, contracts and development procedures |
| Licenses/notices/vendor provenance | Required redistribution text |
| Product/test/fixture sources | Tracked |
| Generated Go/TS API bindings | Tracked reproducible build inputs |
| Bootstrap defaults/examples/media/notices | Tracked distribution inputs |
| WebUI design/patches/licenses | Tracked implementation inputs |
| Dependency files/scripts/workflows | Tracked reproducibility inputs |
| bin/dist/UI bundles/themes/icons | Ignored generated outputs |
| Caches/local reports/browser auth | Ignored working artifacts |
| AGENTS and local agent/IDE/design state | Ignored personal environment |
| Tokens/keys/live DBs/logs | Private runtime state |

- Preserve intentional fixtures/assets/bindings. gitignore does not untrack existing files/history; removal needs exact target review. Revoke disclosed credentials at the issuer.
- [Git ignore](https://git-scm.com/docs/gitignore).

## External host verification

Verify the [external host contract](host.md) with deterministic hosts and synthetic app resources. Build the embedded UI with `sh scripts/build-ui.sh` before running the browser case.

```sh
go test -race -tags=server,godbus_no_tcp ./internal/host ./internal/provider/external ./internal/tools/external ./internal/tools/routing ./internal/commands/server ./internal/serverapi
go test -race -tags=server,godbus_no_tcp ./cmd/meca -run '^TestExternalHost' -count=1
bun run --cwd examples/host test
bun run --cwd webui test:e2e --project=chromium --grep @external-host
```

- Verify the disabled and enabled server paths, Bearer authentication and rejection of unknown protocols. Check that the host protocol, app catalog version and public API namespace stay independent.
- Check local and app model selection separately from tool routing. Verify that mixed catalogs reject collisions, `externalOnly` retains skill readers, and an unavailable app never invokes a local substitute.
- Cover preparation lifetime, ordered completion, native bytes, image failures and usage provenance.
- Effect cases traverse Code Mode, execution admission and SQLite. Assert committed effect counts, duplicate/gap rejection, stale targets and conservative handling of uncertain outcomes.
- Scope cases cover private peer contexts, request instructions, digest conflicts, stored selections and reconnect without effect replay.
- Lifetime cases cover reserved host-response admission, bounded call/response retention, rejected preparation cleanup and shutdown release.
- Shared API changes require Go/TypeScript binding checks and tui/server/full distribution boundaries. Cross-compilation and native execution remain separate checks.
