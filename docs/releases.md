# 릴리스

[문서 목록](README.md) · [최신 릴리스](https://github.com/keonho-kim/m.e.ca/releases/latest) · [개발](development.md)

MECA는 tui·server·full 각각 macOS·Linux의 amd64·arm64 배포본을 제공한다.

## 버전 규칙

- 태그: `v<major>.<minor>.<YYYYMMDD>`.
- major·minor: [.release-version](../.release-version)에서 관리.
- 자동 배포 날짜: 실행 당일, Asia/Seoul 기준.
- 당일 재배포: 같은 태그와 파일을 최신 검증 커밋으로 갱신.

## 자동 배포

원본 저장소의 `main` 푸시 또는 수동 실행으로 시작한다. 배포는 한 번에 하나씩 수행한다. [Release 워크플로](../.github/workflows/release.yml)

1. UI 빌드 전 tui·server 실행과 배포 종류별 의존성·컴파일 입력 검사.
2. full의 UI 빌드 후 tui·server 제외 경계 재검사, 프론트·Go 기능 검사, CLI 설치·업그레이드, Linux 볼륨 제거, 필수 Chromium 검사.
3. 아카이브 12개 빌드 후 SHA-256·파일 구성·종류별 태그·OS·CPU·`CGO_ENABLED=0` 메타데이터 검사.
4. 원격 `main`·태그 확인 후 게시. 새 릴리스는 초안 업로드 완료 후 공개하고, 당일 파일은 교체본 업로드 확인 후 정리.

- 사전 검사 실패: 원격 태그 변경 전 중단.
- 게시 중 실패: Actions에서 태그·파일의 부분 변경을 확인한 뒤 재실행.
- 게시 권한: `GITHUB_TOKEN`의 `contents: write`. 당일 갱신에 수정 가능한 릴리스 사용.
- [아카이브 검증](../scripts/release/artifacts.sh) · [게시](../scripts/release/publish.sh)

## 배포 파일

[.goreleaser.yaml](../.goreleaser.yaml)은 `meca_<version>_<variant>_<platform>.tar.gz` 12개와 `checksums.txt`를 생성한다.

| `<variant>` | 기능 |
| --- | --- |
| `tui` | TUI·CLI, 모든 Provider·도구·스킬·팀 |
| `server` | HTTP JSON·SSE·WebSocket·gRPC API 서버, 모든 Provider·도구·스킬·팀 |
| `full` | tui의 기능 + SSE·WebSocket·gRPC 서버·내장 WebUI |

| 파일 끝부분 | 대상 |
| --- | --- |
| `macos_arm64.tar.gz` | Apple Silicon Mac |
| `macos_amd64.tar.gz` | Intel Mac |
| `linux_arm64.tar.gz` | Linux arm64 |
| `linux_amd64.tar.gz` | Linux·WSL x86-64 |

- 실행 파일: 세 종류 모두 `meca`. 설치 위치·설정·저장 형식 공유. 같은 위치에 설치하므로 종류 전환은 실행 파일을 교체한다.
- 공통 관리: `--help`, `develop`, `install`, `upgrade`, `uninstall`. `meca --help` 첫 줄에 현재 종류 표시.
- server: `meca [path] --server`로 시작. TUI·비대화형 대화 명령·WebUI 자산·쿠키 인증·UI 전용 경로 제외. 명령별 범위는 [CLI 표](cli.md#지원-명령) 참조.
- 포함 파일: 실행 파일·라이선스 고지. full은 `WEBUI_THIRD_PARTY_NOTICES.txt` 추가.
- 빌드: `CGO_ENABLED=0`, `godbus_no_tcp`. tui는 `tui`, server는 `server` 태그 추가. 두 태그의 동시 지정은 빌드 오류.
- macOS: Apple Developer ID 서명·공증 미적용.
- [빌드 경계](development.md#배포-종류와-빌드-경계)

## 다운로드와 설치

1. [최신 릴리스](https://github.com/keonho-kim/m.e.ca/releases/latest)에서 배포 종류·OS·CPU에 맞는 아카이브 다운로드.
2. 압축 해제 후 `./meca install` 실행.

[설치 대상과 옵션](cli.md#설치)

### 체크섬 확인 (선택)

같은 릴리스의 `checksums.txt`를 받아 압축 해제 전에 동일 파일명의 SHA-256과 비교한다. `<version>`·플랫폼은 실제 파일명으로 바꾼다.

```sh
# macOS
shasum -a 256 meca_<version>_tui_macos_arm64.tar.gz

# Linux
sha256sum meca_<version>_full_linux_amd64.tar.gz
```

## 소스 설치와 삭제

```sh
git clone https://github.com/keonho-kim/m.e.ca.git
cd m.e.ca
./install.sh          # full
```

- `./install.sh`: full 빌드·설치. Bun 1.4.4 이상 필요.
- `./install.sh tui`: TUI·CLI 빌드·설치.
- `./install.sh server`: 순수 API 서버 빌드·설치. Bun 불필요.
- Go 미설치: 체크섬을 검증한 공식 SDK를 임시 사용. 다운로드에 `curl`·`tar`·`sha256sum` 또는 `shasum` 필요.
- 삭제: `meca uninstall`. [백업·마운트·권한 오류 처리](cli.md#삭제)
- [소스 빌드](development.md#소스-빌드)

## 업데이트

`meca upgrade`는 현재 종류·플랫폼에 맞는 최신 정식 배포본을 받아 체크섬 검증 후 설치한다. [종류 전환·인증·수동 업데이트](cli.md#업데이트)

## 로컬 검증

저장소 루트에서 [고정된 개발 도구](../devtools/go.mod)를 사용한다.

```sh
go tool -modfile=devtools/go.mod goreleaser check
sh scripts/build-ui.sh
go tool -modfile=devtools/go.mod goreleaser release --snapshot --clean
```

- 스냅샷 출력: `dist/`. GitHub 게시 없음.
- `--clean`: 기존 `dist/` 산출물 삭제. 보관할 파일은 실행 전에 이동.
- 확인 항목: 12개 아카이브 구성·SHA-256·필수 고지·종류/플랫폼 메타데이터·호스트 실행 파일의 `--help`·임시 HOME의 install/uninstall. server는 TTY 없는 시작·API 인증·UI 경로 미등록·정상 종료와 일반 업그레이드의 종류 유지도 확인.
- 플랫폼 실행: 해당 OS에서 확인. 교차 빌드는 빌드 검증에 해당.
- 게시 실패·파일 교체·정리 검사: `go test ./scripts/release -run TestPublishRelease`.
- [기능·보안·플랫폼 검증](development.md#변경-검증)

## GitHub 게시

`main` 푸시 후 Actions의 Release 결과를 확인한다. 수동 실행은 Actions의 Run workflow 또는 아래 명령을 사용한다.

```sh
gh workflow run release.yml --ref main
```

- 게시 본문: [릴리스 노트](release-notes.md).
- 버전 제목·태그: 워크플로에서 생성.
- 게시 확인: 태그의 커밋, tui/server/full 각 아카이브 4개, 공용 `checksums.txt`.
