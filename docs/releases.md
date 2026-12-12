# Releases

MECA ships `tui`, `server` and `full` archives for macOS/Linux on amd64/arm64.

- [Latest release](https://github.com/keonho-kim/m.e.ca/releases/latest) · [Development](development.md).

## Version rules

- Tags: `v<major>.<minor>.<YYYYMMDD>`; major/minor live in [.release-version](../.release-version).
- Automatic release dates use the current day in Asia/Seoul. Same-day publication refreshes that tag/assets to the latest verified commit.

## Automatic publication

- The upstream `main` push or manual [Release workflow](../.github/workflows/release.yml) publishes serially.

1. Run the shared contract workflow: documentation/script checks, product race checks, development-tool tests, parser/codec fuzzing and server-tag source checks.
2. Run native browser and embedded UI integration on Linux/macOS, plus isolated Linux clipboard and installation-recovery checks. Linux also checks WebUI units, reference-host replay, asset budgets and Astryx Doctor against the integration build.
3. Verify tui/server boundaries before UI generation, build the embedded UI and check source, CLI installation/upgrade and required Chromium scenarios.
4. Build 12 archives and verify checksums, contents, distribution tags, OS/CPU and `CGO_ENABLED=0` metadata.
5. Check remote `main`/tag and publish. New releases upload as drafts before publication; same-day replacement confirms new assets before cleanup.

- Preflight failure stops before remote-tag mutation. Publication failure requires inspecting partial tag/asset effects in Actions before retry.
- Use `GITHUB_TOKEN` with `contents: write`; same-day refresh needs mutable releases.
- [Contract workflow](../.github/workflows/contracts.yml) · [Integration workflow](../.github/workflows/integration.yml) · [Archive checks](../scripts/release/artifacts.sh) · [Publication](../scripts/release/publish.sh).

## Release archives

- [.goreleaser.yaml](../.goreleaser.yaml) produces 12 `meca_<version>_<variant>_<platform>.tar.gz` archives plus `checksums.txt`.

| Variant | Features |
| --- | --- |
| `tui` | TUI/CLI and all providers, tools, skills and teams |
| `server` | HTTP JSON/SSE/WebSocket/gRPC API and all providers, tools, skills and teams |
| `full` | TUI/CLI, API and embedded WebUI |

| Suffix | Platform |
| --- | --- |
| `macos_arm64.tar.gz` | Apple Silicon Mac |
| `macos_amd64.tar.gz` | Intel Mac |
| `linux_arm64.tar.gz` | Linux arm64 |
| `linux_amd64.tar.gz` | Linux/WSL x86-64 |

- Every executable is named `meca` and shares installation/state/storage paths. Switching distribution replaces the executable.
- Common commands: help, develop, install, upgrade, uninstall. The first help line identifies the kind.
- `server` starts with `meca [path] --server`; it excludes conversation CLI/TUI, WebUI assets, cookies and UI-only routes. [Command matrix](cli.md#supported-commands).
- Archives include the executable and notices; `full` adds `WEBUI_THIRD_PARTY_NOTICES.txt`.
- Build with `CGO_ENABLED=0`, `godbus_no_tcp`, and the variant's optional `tui` or `server` tag. Combining both tags is invalid.
- macOS binaries have no Apple Developer ID signature/notarization.
- [Build boundaries](development.md#distribution-build-boundaries).

## Download and installation

1. Download the matching variant/OS/CPU from the latest release.
2. Extract and run `./meca install --migrate-sessions` when replacing an installed release. [Options](cli.md#installation).

### Optional checksum verification

- Compare the archive's SHA-256 with the matching filename in the same release's `checksums.txt` before extraction.

```sh
# macOS
shasum -a 256 meca_<version>_tui_macos_arm64.tar.gz

# Linux
sha256sum meca_<version>_full_linux_amd64.tar.gz
```

## Source installation and removal

```sh
git clone https://github.com/keonho-kim/m.e.ca.git
cd m.e.ca
./install.sh          # full
```

- `./install.sh`: build/install full; requires Bun 1.4.4 or later.
- `./install.sh tui`: build/install TUI/CLI. `./install.sh server`: API only, without Bun.
- Without Go, use a temporary, checksum-verified official SDK; downloads need curl, tar and sha256sum or shasum.
- Remove with `meca uninstall`. [Backup/mount/permission handling](cli.md#uninstall) · [Builds](development.md#source-builds).

## Upgrade

- `meca upgrade` installs the latest stable matching variant/platform after checksum verification. [Switching, authentication and manual updates](cli.md#upgrade).

## Local verification

- Use the [pinned development tools](../devtools/go.mod) from the repository root.

```sh
go tool -modfile=devtools/go.mod goreleaser check
sh scripts/build-ui.sh
go tool -modfile=devtools/go.mod goreleaser release --snapshot --clean
```

- Snapshot output is local `dist/` with no GitHub publication. `--clean` deletes existing outputs; move anything required first.
- Check all 12 archives, checksums, notices, variant/platform metadata, host help and isolated-home install/uninstall.
- For server, check non-TTY startup, authentication, absent UI routes, shutdown and upgrade variant retention.
- Native execution requires the actual OS; cross-compilation establishes build compatibility only.
- Publication failure/replacement/cleanup tests: `go test ./scripts/release -run TestPublishRelease`.
- [Behavior and platform checks](development.md#change-verification).

## GitHub publication

- Inspect Actions after `main` pushes. Manual publication uses Run workflow or:

```sh
gh workflow run release.yml --ref main
```

- Body: [current release features](release-notes.md). Title/tag come from the workflow.
- Confirm tag commit, four archives per variant and shared `checksums.txt`.
