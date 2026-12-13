# Releases

Download a [release](https://github.com/keonho-kim/m.e.ca/releases/latest) for your platform. Check its SHA-256 against `checksums.txt` before extraction. Follow the [installation, upgrade and removal guide](cli.md#installation-upgrade-and-removal).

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

Each archive contains `meca` and its notices. The full distribution includes WebUI notices. macOS binaries are unsigned by Apple Developer ID and are not notarized.

## Version rules

Tags use `v<major>.<minor>.<YYYYMMDD>`. The [version file](../.release-version) sets the major and minor numbers. Automatic publication uses the date in Asia/Seoul. A same-day release refreshes that tag and its assets.

## Automatic publication

1. Update [release notes](release-notes.md) for the current capabilities and operating constraints. Check the diff, upstream branch and existing release.
2. Run the [applicable checks](development.md#change-verification). A push to `main` starts the serialized [release workflow](../.github/workflows/release.yml). Use manual dispatch only when necessary.
3. Monitor [contracts](../.github/workflows/contracts.yml), [integration](../.github/workflows/integration.yml), build and publication. Keep every required gate enabled.
4. Verify the public release, tag commit and notes. Confirm four archives per distribution, all 12 archives in total, and the shared `checksums.txt`. Check the [archive verification](../scripts/release/artifacts.sh) result.
5. On failure, inspect the failed job and any partial tag or asset changes before retrying. Confirm the published commit includes the intended changes before removing merged branches.

## Local verification

- Use the [pinned development tools](../devtools/go.mod) from the repository root.

```sh
go tool -modfile=devtools/go.mod goreleaser check
sh scripts/build-ui.sh
go tool -modfile=devtools/go.mod goreleaser release --snapshot --clean
```

- Snapshot output is local `dist/` with no GitHub publication. `--clean` deletes existing outputs. Move anything required first.

Use the [publication script](../scripts/release/publish.sh) and workflow as the authoritative implementation. Test failure recovery with `go test ./scripts/release -run TestPublishRelease`.
