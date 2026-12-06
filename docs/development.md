# Development guide

- One Go module and the cmd/meca composition root build tui, server and full. Build constraints select presentation/server adapters; full embeds a static WebUI SPA.

- [Product](../SYSTEM.md) · [Contribution policy](../CONTRIBUTING.md).

## Responsibilities and dependencies

| Owner | Responsibility |
| --- | --- |
| cmd/meca | Distribution CLI routing, composition and process lifetime |
| internal/distribution | Variant identity and build selection |
| internal/agent | Model/Code Mode orchestration, context, compaction, ordering and teams |
| internal/commands | User commands, configuration, conversations and server use cases |
| internal/provider | Discovery, connection and provider wire adapters |
| internal/tools | Catalogs, preparation, execution and results |
| internal/tools/codemode | Embedded TS/JS, Promises and JSON boundaries |
| internal/tools/browser and runtime | Setup, sessions, observation pages and managed Chrome |
| internal/policy | Paths, commands and approval |
| internal/storage | Conversations, admission and credentials |
| internal/config | Settings, bootstrap, prompts and bundled skills |
| internal/skills | Discovery, reads, provenance and resources |
| internal/diagnostics | Error classification, messages and operational logging |
| internal/serverapi / api/meca/v1 | Authentication, transports, public contracts and projections |
| internal/tui | Terminal event loop, input and presentation state |
| internal/webui / webui | Static assets and browser application |
| devtools | Development-only commands and pinned dependencies |

- Compose at entry points; mutate/cancel/release with resource owners. Call owners directly; interfaces serve real I/O/substitution boundaries.
- Keep SQL, wire and terminal types inside adapters.

## Change criteria

- Inspect callers, contracts, tests, state, resources and failure paths before editing.
- Prefer functions/native features; require current consumers for abstractions, caches, concurrency and dependencies.
- Parse external input at boundaries, recheck approvals before effects and never replay uncertain work.
- Propagate context.Context through cancellable I/O and give async resources joined cleanup.
- Use registered diagnostic codes/messages. Behavior changes need reproductions; documentation/mechanical changes need diff/reference checks.
- Authored code/scripts fit 350 physical lines with Purpose/Pattern/Usage/Related headers; generated/vendor exceptions are explicit.
- Keep secrets/private source out of fixtures, reports, logs, captures and commits. Reject unsupported formats without altering originals.
- Write documentation in English, lead with the current contract/action and use concise bullets. Keep work logs, run results and before/after measurements in ignored artifacts, outside documentation.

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
- Request serial ownership persists results/resumes JS; workers execute prepared tools. Local/team catalogs own names/arguments/effects; agent/run owns fallback output.
- [Tool extension](tools.md#adding-and-verifying-tools) · [Storage](optimization-strategies.md#conversation-storage-and-sqlite).

### Source builds

- Require Go 1.27.4 or later; full UI also needs Bun 1.4.4 or later. Run from the repository root.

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
GOFLAGS='-tags=tui,godbus_no_tcp' go test -short ./cmd/meca ./internal/commands/startup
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

- Start with affected packages; expand for shared contracts.

```sh
export GOFLAGS='-tags=godbus_no_tcp'
gofmt -l cmd internal scripts
go test ./...
go vet ./...
go tool -modfile=devtools/go.mod staticcheck ./...
go -C devtools run ./cmd/diagnosticscheck -C=.. ./...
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
| Code Mode | Initialization cancellation, UTF-8 budgets, completion-driven follow-ups, conflicts, denial, effect blocking after persistence failure |
| Fallback output | Null versus missing returns, truncation, redaction, completion order and uncertain commits |
| Documentation | Diff, local paths, anchors and examples |

- Full go test covers functions/APIs, real CLI file effects, export, install and upgrade. -short omits executable/some installation paths for iteration.
- Use fixtures, t.TempDir and httptest, excluding live credentials, user projects and paid calls.
- Retain tests with distinct observable behavior, failure, cancellation, ordering, security or ownership contracts. Remove obsolete behavior checks, implementation mirrors, arbitrary catalog counts and duplicated assertions without additional coverage.
- Retries use controlled clocks; stream/connection tests use local HTTP. Prompt tests compare context-dependent intent/scope/effects.

| Test input | Location |
| --- | --- |
| Model execution fixture | internal/agent/modeltest |
| Provider transport fixture | Owning protocol package |
| Shared setup / benchmarks | *_fixture_test.go / *_bench_test.go |
| Frontend unit tests | Beside state/API/history owners |
| Browser flows | webui/e2e |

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

- The feature owner manages reservations, return and invalidation. [Implementation map](optimization-strategies.md).

### Performance change criteria

- Separate input/execution/storage/presentation budgets. Specify cache ownership, invalidation, capacity and release.
- Compare identical input/environment across cold, warm and cleanup paths; include reuse/readback tradeoffs.
- Measure allocation, retained heap, RSS, I/O and latency separately; never convert a local function result into model TPS.
- [Body limits](configuration.md#body-limits) · [Server limits](server.md#events-reconnection-and-lifetimes).

### PGO build ownership

- scripts/performance/pgo.sh generates engineworkload profiles and cleans temporary data.
- Workload: go test -tags=godbus_no_tcp,engineworkload ./cmd/meca -run '^TestEngineWorkload$'.
- Profiles depend on source/toolchain/platform/workload; confirm representativeness/effect before use and keep them untracked.

### Model representation verification

- scripts/contexteval compares original/represented synthetic tasks on local LM Studio. Code Mode performs computation and in-memory JSON reads without project/network/credential access.

```sh
lms load ternary-bonsai-2.5-27b --context-length 262144 --parallel 1 --yes
go run ./scripts/contexteval -count-only
go run ./scripts/contexteval -repeats 3 -output .local/context-eval.json
go run ./scripts/contexteval -case jsx_log -cold-prefix -repeats 3 -output .local/context-cold.json
go test ./internal/agent/context/representation -run '^$' -fuzz '^FuzzRepresentation$' -fuzztime 30s
go test ./internal/agent/context/representation -run '^$' -fuzz '^FuzzJSONStrings$' -fuzztime 30s
go test ./internal/agent/context/representation -run '^$' -bench 'BenchmarkRepresentation|BenchmarkSelectorUnavailable' -benchmem
```

- Require loaded context 262144; run output cap 16384, temperature zero and Thinking OFF without automatically changing loaded settings. These are evaluation conditions, not product defaults.
- Use the production selector, alternate original/candidate order and skip paired inference for unchanged representations.
- Tasks cover lookup, failures, totals, empty/null, Unicode, logs and HTML/JSX. Independent decoder fuzzing and expected order/numeric notation verify preservation.
- Persist per-call provider usage; count retries separately. Missing usage invalidates token measurement. Body counts never substitute for whole-request usage.
- elapsed_ms includes construction, representation, token RPC and follow-up calls; preparation_ms/tokenizer_ms remain separate. Exclude model-configuration reads, case selection and report writes.
- request_bytes sums encoded model bodies; tokenizer_text_bytes describes comparison text, not auth/WebSocket/total traffic.
- cold-prefix gives each pair a matching new tag. Compare task SHA-256/tag/call identity and separate first/reuse conditions.
- Assess JSON values, answer correctness, total tokens, calls, preparation and elapsed time together. Failures, output limits and cancellation are not successful samples; means must not hide case regressions.
- Benchmarks include dense small-value arrays, wide objects, long strings, passthrough and post-failure behavior; distinguish logical reservations, allocation, heap and RSS.
- Keep reports/responses in ignored .local/. Synthetic reductions do not establish general project quality, latency or traffic guarantees.

## Embedded WebUI

- React/Astryx/TypeScript/Bun/Vite static SPA, FSD layers/public APIs. internal/webui serves assets without a JS server.
- theme.ts owns theme source, layout-theme.ts shared size/text flow, editor.css editor-adapter presentation. Do not edit generated CSS/icons/bundles.
- Build converts SVG assets to components rendered through Icon. Browser tests prefer roles/labels/test IDs.
- Startup/recovery stays in initial dependencies. Load login only when authentication is needed; load workspace after session restoration. Retain the login Suspense boundary across session checking and transition without delayed fallback.
- [Design](../webui/DESIGN.md) · [Patches](../webui/patches/README.md).
- [shared/i18n](../webui/src/shared/i18n/) owns supported choices, complete JSON catalogs and active-catalog loading. Use namespaced app keys through Astryx’s public ICU translator, with values for interpolated/plural messages.
- English and Korean are startup catalogs; other app/Astryx catalog pairs load together on demand. Catalogs supply app keys and public Astryx message overrides for untranslated controls. Reject stale activations and release failed loader entries for retry. Keep every catalog complete against the English key type.
- Format human-facing metrics with the provider locale and preserve int64 counts. Share immutable Intl formatter bundles by locale, retaining at most eight for the page lifetime. Retain app feedback as message keys or error identities until rendering. Keep native language names tagged with their language and update the document lang before paint.
- Language checks cover ordered browser preferences, regional defaults, persistence, ICU plurals, failed-load retry, raw content and draft/editor preservation across desktop/narrow layouts.

```sh
bun run --cwd webui verify
bun run --cwd webui build
bun run --cwd webui astryx doctor --built dist
bun run --cwd webui astryx doctor --built .
bun run --cwd webui bundle:budget
```

| Check | Contract |
| --- | --- |
| verify | TypeScript, Biome, Oxlint, Knip, Steiger and units |
| bundle:budget | Initial load/preload gzip 640KiB, total gzip 1536KiB |
| analyze | Initial/lazy dependency composition |
| Doctor props | @typescript/typescript6 compiler API alongside TypeScript 7 |

- App checking uses pinned typescript. Review lockfiles, notices and patches on updates. [Budget implementation](../webui/scripts/bundle-budget.ts).

### Astryx checks

- Core/Neutral/CLI use matching stable versions. Review `upgrade --from <version> --path .` before `--apply`; inspect manual findings/generated files.
- Doctor dist inspects delivery/CSS; Doctor . inspects source styles/icons. Compare warnings with public APIs/tokens/intended registration/rendering.
- Vite chunk notices describe uncompressed individual JS, separate from initial gzip/lazy boundaries. Fix build/type/behavior failures; never broadly suppress findings.

### Browser performance and recovery ownership

| Owner | Contract |
| --- | --- |
| shared/api | HTTP, reply validation, read deadlines, auth lifetime and large-request encoding |
| workspace/api/observer | Shared task/file WebSocket, reconnect/page restoration |
| workspace/model | Admission, queue, input budgets, documents and durable handoff |
| workspace/model/use-conversation-history | History cursors, four-page windows of 32 summaries, stable row projections and durable acknowledgement |
| workspace/ui/composer/use-composer-triggers | Astryx trigger adaptation, cancellable metadata searches and localized item rendering |
| shared/lib/reload and shared/ui/recovery | Unsaved protection and independent recovery |
| shared/ui/markdown and code-preview | Paging, incremental work and wrapping |
| shared/lib/image-preview | Derived pixels/decode budgets/URL lifetime |

- Check accepted work/unsaved drafts across reconnect, auth expiry, lazy failures and restored pages.
- Cover hidden approvals/completion/queues and virtual focus/drag lifetime. Units: bun run --cwd webui test.
- Playwright builds the Go fixture once; each case owns a temporary home, mock model, server and cleanup. Create expensive inputs only for cases using them.

```sh
sh scripts/build-ui.sh
bun run --cwd webui playwright install --no-shell chromium
bun run --cwd webui test:e2e:smoke
bun run --cwd webui test:e2e --project=chromium
```

- @smoke is release-required; missing server/mandatory skips fail. Install Firefox/WebKit and select their projects for portable coverage.
- TLS/HTTP2: MECA_UI_TLS=1 plus absolute MECA_UI_CERTIFICATE/MECA_UI_KEY test paths.
- test:performance collects INP/CLS/LCP and cold login/cold restoration/warm transfer. Focus uses browser event timing; readiness uses test observation. Missing vitals fail.
- Resource-lifetime profiling measures post-GC heap, DOM/listeners, Highlights and object URLs after streaming, repeated settings/editor transitions and image removal. Reduced motion excludes transient animation DOM; verify highlight creation/release. MECA_UI_HEAP_SNAPSHOTS=1 adds warm/cycled snapshots.
- Distinguish V8 code/browser cache growth from retained app objects; browser heap is not process RSS.
- Live provider checks require MECA_LMSTUDIO_URL/MECA_LMSTUDIO_MODEL and test:live-provider; documentation changes do not require model runs.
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
