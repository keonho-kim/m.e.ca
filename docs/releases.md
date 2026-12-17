# Releases

Download a [release](https://github.com/keonho-kim/m.e.ca/releases/latest) for your platform. Check its SHA-256 against `checksums.txt` before extraction. Follow the [installation, upgrade and removal guide](cli.md#installation-upgrade-and-removal).

## Release archives

Every archive contains the platform compiler inside `meca` and includes `TYPESCRIPT_LICENSE` and `TYPESCRIPT_NOTICE.txt` alongside MECA’s notices.

[GoReleaser](../.goreleaser.yaml) produces `meca_<version>_<variant>_<platform>.tar.gz` for each distribution and platform. Download the matching archive and `checksums.txt`. Signed releases also include `checksums.txt.minisig`.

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

Each archive contains `meca` and its notices. The full distribution includes WebUI notices. macOS binaries are unsigned by Apple Developer ID and are not notarized.

## Signed checksums

To require signatures, configure the repository variable `MECA_RELEASE_PUBLIC_KEY` with the single-line Minisign public key and the secrets `MECA_RELEASE_PRIVATE_KEY` and `MECA_RELEASE_PASSWORD` with the encrypted signing key and passphrase. The builder pins the public key in each executable. The publication job signs `checksums.txt` and verifies `checksums.txt.minisig` against the same key before upload.

A pinned updater rejects missing or invalid signatures before extracting any archive. Builds without a configured key verify SHA-256 only. Keep the signing key available for all updates consumed by pinned clients.

## Version rules

Tags use `v<major>.<minor>.<YYYYMMDD>`. The [version file](../.release-version) sets the major and minor numbers. Automatic publication uses the date in Asia/Seoul. A same-day release refreshes that tag and its assets.

## Automatic publication

1. Update [release notes](release-notes.md) for the current capabilities and operating constraints. Check the diff, upstream branch and existing release.
2. Run the [applicable checks](development.md#change-verification). A push to `main` starts the serialized [release workflow](../.github/workflows/release.yml). Use manual dispatch only when necessary.
3. Monitor [contracts](../.github/workflows/contracts.yml), [integration](../.github/workflows/integration.yml), build and publication. Keep every required gate enabled.
4. Verify public visibility, tag commit and notes. Confirm 12 archives, four per distribution, and `checksums.txt`. For signed builds, verify `checksums.txt.minisig` is present. Check the [archive verification](../scripts/release/artifacts.sh) result.
5. If publication stops, inspect the workflow, remote tag, draft and uploaded assets before retrying. A superseded run can skip publication. Verify that the public commit includes the intended changes before removing merged branches.

## Local verification

- Use the [pinned development tools](../devtools/go.mod) from the repository root.

```sh
go tool -modfile=devtools/go.mod goreleaser check
go -C devtools run ./cmd/tsbundle -all
sh scripts/build-ui.sh
go tool -modfile=devtools/go.mod goreleaser release --snapshot --clean
```

- Snapshot output is local `dist/` with no GitHub publication. `--clean` deletes existing outputs. Move anything required first.

Use the [publication script](../scripts/release/publish.sh) and workflow as the authoritative implementation. Test failure recovery with `go test ./scripts/release -run TestPublishRelease`.
