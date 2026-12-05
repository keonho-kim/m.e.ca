# 개발 가이드

[문서 목록](README.md) · [제품 구조](../SYSTEM.md) · [기여 정책](../CONTRIBUTING.md)

제품은 하나의 Go 모듈과 `cmd/meca` 진입점에서 `tui`·`server`·`full`을 빌드한다. 공통 실행기는 공유하고 빌드 제약으로 화면·서버 어댑터를 선택한다. WebUI는 full 바이너리에 포함되는 정적 SPA다.

## 책임과 의존성

| 위치 | 책임 |
| --- | --- |
| `cmd/meca` | 배포별 CLI 분기, 의존성 조립과 프로세스 수명 |
| `internal/distribution` | tui·server·full 식별값·유효 종류·빌드 선택 |
| `internal/agent` | 모델 요청, Code Mode와 내부 호출 조율, 문맥·압축, 실행 순서와 팀 협업 |
| `internal/commands` | 사용자 명령, 설정·대화·서버 작업의 사용 사례 |
| `internal/provider` | 모델 탐색·연결, Provider별 요청·스트림 변환 |
| `internal/tools` | 도구 카탈로그, 후보 준비, 실행 어댑터와 결과 수집 |
| `internal/tools/codemode` | 내장 TS 변환·JS 실행, Promise 호출 묶음과 JSON 경계 |
| `internal/tools/browser` · `browser/runtime` | 설치 확인·준비, 브라우저 세션·관찰 페이지, 관리형 Chrome 갱신 |
| `internal/policy` | 경로·명령·승인 판단 |
| `internal/storage` | 대화·접수 기록·자격 증명의 영속 저장 |
| `internal/config` | 설정·초기화·프롬프트·기본 스킬 |
| `internal/skills` | 스킬 탐색·읽기·출처·참고 자료 접근 |
| `internal/diagnostics` | 공통 오류 분류·메시지·운영 로그 |
| `internal/serverapi` · `api/meca/v1` | 인증·전송·공개 API 계약과 데이터 투영 |
| `internal/tui` | 터미널 이벤트 루프·입력·화면 상태 |
| `internal/webui` · `webui/` | 정적 자산 전송과 브라우저 앱 |
| `devtools/` | 제품에 포함하지 않는 개발 도구와 고정 의존성 |

- 생성·조립은 진입점, 변경·취소·정리는 상태와 자원을 보유한 모듈에서 처리.
- 소비자는 담당 패키지를 직접 호출. 인터페이스는 실제 I/O·교체·테스트 경계에 한정.
- SQL·전송 형식·터미널 타입은 어댑터 경계에 유지.

## 변경 기준

- 호출부·계약·관련 테스트와 상태·자원·실패 경로 확인.
- 함수·언어 기본 기능 우선. 추상화·캐시·동시성·의존성은 실제 소비자와 요구에 한정.
- 외부 입력은 경계에서 해석. 실행 직전 승인 대상 재확인, 불확실한 효과 재실행 금지.
- 취소 가능한 I/O에는 `context.Context`, 비동기 자원에는 종료·회수 경로 적용.
- 오류·로그는 `internal/diagnostics`의 등록된 코드·문구 사용.
- 동작 변경은 재현 검사, 문서·문구·기계적 변경은 diff·참조 검사.
- 작성 코드·스크립트는 책임별 350줄 이내, `Purpose`·`Pattern`·`Usage`·`Related` 헤더 사용. 생성·외부 소스는 별도 조건 적용.
- 비밀값·사용자 원문은 테스트 산출물·로그·스크린샷·커밋에서 제외. 미지원 저장 형식은 원본 보존·열기 거절.

## 의존성과 배포

| 대상 | 버전·구성 |
| --- | --- |
| 제품 Go | [go.mod](../go.mod) |
| 개발 도구 | [devtools/go.mod](../devtools/go.mod) |
| WebUI | [package.json](../webui/package.json), `bun.lock` |
| 브라우저 도우미 | `internal/tools/browser/runtime/assets.go`의 버전·SHA-256·플랫폼 경로 |
| 관리 Chrome | 같은 패키지의 `stable.go`·`managed.go` |
| 외부 소스·패치 | [클립보드](../third_party/clipboard/MECA.md) · [WebUI 패치](../webui/patches/README.md) · [고지 입력](../webui/licenses/README.md) |

- 직접 의존성 버전 고정, 제품·개발 도구 의존성 분리.
- 갱신 시 유지보수·라이선스·실행 비용·플랫폼과 배포 고지 확인.
- Code Mode는 `modernc.org/quickjs`·esbuild Go API 내장. 파일·모듈 해석과 OS 도우미 없이 실행.
- 요청의 직렬 소유자가 결과 저장·JS 재개, 작업자는 준비된 도구 실행 담당.
- 호스트 이름·객체 인자·효과는 로컬·팀 카탈로그, 자동 전달은 `internal/agent/run`에서 구성.

[Code Mode 계약](codemode.md) · [도구 확장](tools.md#도구-추가와-검증) · [저장 구현](optimization-strategies.md#대화-저장과-sqlite)

### 소스 빌드

**Go 1.27.4 이상**, full UI 빌드는 **Bun 1.4.4 이상**이 필요하다. 저장소 루트에서 실행한다.

```sh
# tui
go build -tags=godbus_no_tcp,tui -trimpath -o bin/meca ./cmd/meca

# server: Bun·UI 산출물 불필요
go build -tags=godbus_no_tcp,server -trimpath -o bin/meca ./cmd/meca

# full
sh scripts/build-ui.sh
go build -tags=godbus_no_tcp -trimpath -o bin/meca ./cmd/meca
```

- 설치: `./bin/meca install`.
- `godbus_no_tcp`: Linux 폴더 선택기의 D-Bus `tcp:`·`nonce-tcp:` 전송 제외.
- API Key: 로컬 암호화 저장소 사용. [설정·복구](configuration.md#api-key-암호화와-복구)
- 산출물·생성 UI 자산·로컬 상태는 Git에서 제외.

### 배포 종류와 빌드 경계

`tui` 태그는 서버 조립부·WebUI를 제외한다. `server` 태그는 TUI·비대화형 대화 CLI·클립보드·데스크톱 폴더 선택·브라우저 자동 열기·WebUI 자산과 전용 인증·경로를 제외한다. 태그 없는 빌드는 full이며 `tui,server` 동시 지정은 허용하지 않는다. Provider·도구·팀·스킬·저장 형식은 세 종류에 공통이다.

`cmd/meca/execution_local.go`와 `execution_server.go`가 실행 조립을 선택하고, `internal/serverapi/ui_policy.go`·`ui_disabled.go`가 브라우저 경계를 선택한다. UI 쿠키·관찰 상태는 full 전용 `uiState`가 소유한다. 공통 Bearer·첫 WebSocket 프레임 인증과 TLS·Host·Origin 정책은 API 전송 계층에 둔다.

```sh
GOFLAGS='-tags=tui,godbus_no_tcp' go test -short ./cmd/meca ./internal/commands/startup
GOFLAGS='-tags=tui,godbus_no_tcp' go test ./cmd/meca -run '^TestTUIExecutable$'
go list -tags=tui,godbus_no_tcp -deps ./cmd/meca
GOFLAGS='-tags=server,godbus_no_tcp' go test ./cmd/meca ./internal/commands/startup ./internal/serverapi ./internal/commands/upgrade
sh scripts/release/distributions.sh tui
sh scripts/release/distributions.sh server
```

배포 경계 검사는 UI 빌드 전과 후 모두 실행한다. 이전에 생성한 번들이 있어도 tui·server 실행 파일에 포함되지 않아야 한다. 생성 번들에도 `!tui && !server` 제약을 둔다.

[버전·아카이브·게시](releases.md)

### 개발 도구

저장소 루트에서 `go tool -modfile=devtools/go.mod`로 실행한다.

| 도구 | 범위 |
| --- | --- |
| Staticcheck · `go vet` | 코드 오류·API 오용·불필요한 연산 |
| govulncheck | 의존성 취약점과 실제 호출 경로 |
| deadcode | 실행·테스트 진입점과 플랫폼별 도달 가능성 |
| diagnosticscheck | 중앙 오류·로그 계약의 우회 |
| benchstat | 성능 변경 검증 |
| GoReleaser · nFPM | 배포 산출물과 패키지 구성 |

- 결과는 호출부·플랫폼·테스트와 대조. 자동 삭제·일괄 억제 없음.
- 다른 OS 분석: 호스트용 도구를 먼저 빌드하고 분석 대상에만 `GOOS`·`GOARCH` 적용.

## 변경 검증

변경 패키지부터 확인하고 공통 계약 변경은 범위를 넓힌다.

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

| 변경 | 추가 확인 |
| --- | --- |
| 동시성·취소·자원 수명 | 관련 패키지 race 검사 |
| 의존성 | `go tool -modfile=devtools/go.mod govulncheck ./...` |
| CLI·설치·배포·모델 도구 | 생략 없는 테스트와 각 배포 태그로 `./cmd/meca ./internal/commands/startup` 전체 검사, server는 `./internal/serverapi ./internal/commands/upgrade`도 검사 |
| 서버 계약 | `api/meca/v1` 원본·Go/TS 바인딩 함께 갱신. [생성 명령](server.md#개발과-생성) |
| 프롬프트 | 실제 시스템·프로젝트·Code Mode·스킬·오류 피드백 입력 확인, 통제된 출력과 격리된 실제 모델 대화 비교 |
| Code Mode | 초기화 취소·UTF-8 반환 한도·완료별 후속 실행·충돌·승인 거부·저장 실패 뒤 효과 차단 |
| 자동 전달 | 명시적 null/반환 누락·잘림·마스킹·완료 순서·저장 불확실 |
| 문서 | diff·로컬 경로·앵커·예제 확인 |

- `go test ./...`: 기능·API·실제 CLI 파일 작업·내보내기·설치·업그레이드.
- `-short`: 실행 파일·일부 설치 검사 생략, 반복 개발용.
- fixture·`t.TempDir`·`httptest` 사용. 실제 자격 증명·사용자 프로젝트·유료 호출 제외.
- 실패·취소·저장 불확실·중복 요청·보존도 기능 계약으로 검사.
- Provider 재시도는 가상 시간, 스트림 순서·연결 수명은 로컬 HTTP 사용.
- 프롬프트는 같은 후속 발화의 문맥별 의도·응답 범위·실제 파일 효과 확인.
- 삭제된 기능의 부재·내부 계산식·고정 개수만 확인하는 테스트는 제외.

| 테스트 자료 | 위치 |
| --- | --- |
| 모델 실행 fixture | `internal/agent/modeltest` |
| Provider 전송 fixture | 각 프로토콜 패키지 |
| 공통 의존성 / 성능 측정 | `*_fixture_test.go` / `*_bench_test.go` |
| 프론트 단위 테스트 | 해당 상태·API·이력 모듈 옆 |
| 브라우저 흐름 | `webui/e2e` |

## 플랫폼 실행 검증

| 경계 | 실제 OS에서 확인할 항목 |
| --- | --- |
| 터미널 | 키·IME·마우스·크기 변경·종료 후 복원 |
| 클립보드 | 격리된 이미지/파일 fixture·빈 값·초과 크기·취소 |
| WSL | 상호운용·WSLg 유무·Windows PATH 미반영 |
| 자격 증명 | 권한·소유권·symlink 거부·설치 저장·재설치·동시 저장·키 교체·백업/복구·삭제 |
| 설치·삭제 | 일반 폴더·직접/하위 마운트·읽기 전용·권한 복구 후 재시도 |

- Linux 볼륨·비루트 검사: `sh scripts/install/test-linux.sh`. Docker 사용, 필수 검사 생략 시 실패.
- full PTY·CLI 설치·업그레이드: UI 빌드 후 `GOFLAGS=-tags=godbus_no_tcp go test ./cmd/meca ./internal/commands/upgrade`.
- 소스 설치 스크립트: `go test ./scripts/install`.
- 실제 실행·교차 빌드·모의 검사를 구분하고 미실행 환경은 미검증으로 보고.

## 성능과 장시간 수명

자원 확보·반환·재사용 무효화는 해당 기능 모듈에서 관리한다. [기능별 구현](optimization-strategies.md)

### 성능 변경 시 고려사항

- 입력·실행·저장·표시 예산 분리.
- 캐시의 생성·무효화·회수 주체와 상한 확인.
- 같은 입력·환경에서 최초 실행·재사용·종료 측정. 자원 절감과 재조회 비용 비교.
- 누적 할당·잔류 힙·RSS·I/O·응답 지연을 별도 기록. 함수 측정을 모델 TPS로 환산하지 않음.
- [본문 한도](configuration.md#본문-한도) · [서버 한도](server.md#이벤트재접속수명)

### PGO 빌드 책임

- `scripts/performance/pgo.sh`: `engineworkload` 부하 프로파일 생성·임시 자료 정리.
- 부하 실행: `go test -tags=godbus_no_tcp,engineworkload ./cmd/meca -run '^TestEngineWorkload$'`.
- 프로파일은 소스·도구 체인·플랫폼·부하에 종속. 대표성·효과 확인 후 빌드에 사용, Git 제외.

### 모델 입력 표현 검증

`scripts/contexteval`은 로컬 LM Studio 모델에 합성 과제를 보내 원문과 모델용 표현을 비교하는 개발 명령이다. Code Mode는 계산과 원문 JSON의 메모리 읽기만 수행하며 프로젝트 파일·네트워크·자격 증명에 접근하지 않는다.

```sh
lms load ternary-bonsai-2.5-27b --context-length 262144 --parallel 1 --yes
go run ./scripts/contexteval -count-only
go run ./scripts/contexteval -repeats 3 -output .local/context-eval.json
go run ./scripts/contexteval -case jsx_log -cold-prefix -repeats 3 -output .local/context-cold.json
go test ./internal/agent/context/representation -run '^$' -fuzz '^FuzzRepresentation$' -fuzztime 30s
go test ./internal/agent/context/representation -run '^$' -fuzz '^FuzzJSONStrings$' -fuzztime 30s
go test ./internal/agent/context/representation -run '^$' -bench 'BenchmarkRepresentation|BenchmarkSelectorUnavailable' -benchmem
```

- 평가 명령은 로드 context 262,144를 확인하고 출력 상한 16,384·temperature 0·Thinking OFF로 실행한다. 로드 설정을 자동 변경하지 않는다. 이 값은 평가 조건이며 제품 기본 설정과 별도다.
- 실제 실행과 같은 선택기를 사용한다. 원문/표현본 순서를 번갈아 비교하며, 표현이 바뀌지 않는 입력은 쌍별 추론을 생략한다.
- 과제는 행 조회·실패 항목·합계·빈 값과 null 구분·Unicode·로그·HTML/JSX를 확인한다. 데이터 보존은 값 디코더를 사용하는 fuzz와 순서·숫자 표기의 기대 결과로 검사한다.
- 모델 입력은 Provider 보고값을 호출별로 저장한다. 재시도는 별도 시도로 합산하며 한 호출이라도 사용량이 없으면 측정 실패다. 본문 토크나이저 수치를 전체 요청 사용량으로 대신하지 않는다.
- `elapsed_ms`는 요청 구성·변환·토큰 RPC·후속 도구/모델 호출을 포함한다. `preparation_ms`·`tokenizer_ms`를 별도로 기록한다. 모델 설정 조회·과제 선별·보고서 쓰기는 비교 구간에서 제외한다.
- `request_bytes`는 인코딩한 모델 요청 본문 합계다. `tokenizer_text_bytes`는 비교 RPC의 원문/후보 텍스트 크기이며 인증·WebSocket 프레임을 포함한 총 통신량은 아니다.
- `-cold-prefix`는 비교 쌍마다 같은 새 태그를 추가한다. 과제 SHA-256·태그·호출별 기록으로 입력을 대조하고, 첫 실행과 재사용 조건을 나눠 평가한다.
- JSON 값·정답·누적 토큰·호출 수·준비 비용·전체 시간을 함께 확인한다. 실패·출력 한도·취소를 성공 표본으로 포함하지 않으며, 개별 과제의 퇴행을 평균으로 가리지 않는다.
- 벤치마크는 같은 환경에서 수행한다. 작은 값이 많은 배열·넓은 객체·긴 문자열·원문 통과·실패 이후 처리를 포함하고, 논리 예약·할당·잔류 힙·RSS를 구분한다.
- 보고서·모델 응답은 Git에서 제외하는 `.local/`에 보관한다. 합성 과제의 절감률이나 특정 모델의 결과를 일반 프로젝트 전체의 품질·속도·통신량 보장으로 해석하지 않는다.

## 내장 WebUI

- React·Astryx·TypeScript·Bun·Vite의 정적 SPA. FSD 계층·공개 API 사용.
- `internal/webui`가 자산 전송. 배포 실행에 JS 서버 불필요.
- 테마 원본: `webui/src/app/styles/theme.ts`. 생성 테마·아이콘·번들은 직접 수정하지 않음.
- [UI 디자인](../webui/DESIGN.md) · [의존성 패치](../webui/patches/README.md)

```sh
bun run --cwd webui verify
bun run --cwd webui build
bun run --cwd webui astryx doctor --built dist
bun run --cwd webui astryx doctor --built .
bun run --cwd webui bundle:budget
```

| 검사 | 범위 |
| --- | --- |
| `verify` | TypeScript·Biome·Oxlint·Knip·Steiger·단위 테스트 |
| `bundle:budget` | 초기 load/preload gzip 640KiB, 전체 gzip 1536KiB |
| `analyze` | 초기·지연 청크 구성 |
| Doctor props | TypeScript 7 환경에서 `@typescript/typescript6` 컴파일러 API 사용 |

앱 타입 검사는 고정된 `typescript` 버전을 사용한다. 의존성 갱신 시 lockfile·라이선스·패치를 확인한다. [번들 예산 구현](../webui/scripts/bundle-budget.ts)

### Astryx 검사

- Core·Neutral·CLI는 같은 정식 버전으로 고정.
- 갱신: `astryx upgrade --from <version> --path .` 확인 후 `--apply`, 수동 조치·생성물 검토.
- `doctor --built dist`: 배포 자산·CSS. `doctor --built .`: 소스 스타일·아이콘.
- 경고는 공개 컴포넌트·토큰·등록 용도·실제 화면과 대조.
- Vite 청크 안내는 압축 전 단일 JS 크기. 초기 gzip·지연 로딩 경계와 함께 확인.
- 빌드·타입·동작 실패를 해결하고 경고는 일괄 억제하지 않음.

### 브라우저 성능·복구 책임

| 소유 모듈 | 범위 |
| --- | --- |
| `shared/api` | native HTTP, 응답 검사, 읽기 마감, 인증 수명과 큰 요청 인코딩 |
| `pages/workspace/api/observer` | 작업·파일 구독을 합친 WebSocket, 재접속과 페이지 복원 |
| `pages/workspace/model` | 접수 확인·후속 예약·입력 예산·파일 편집·저장 이력 인계 |
| `shared/lib/reload` · `shared/ui/recovery` | 미저장 변경 보호와 독립된 로딩 실패 복구 |
| `shared/ui/markdown` · `code-preview` | 페이지별 표현·증분 계산·줄바꿈 |
| `shared/lib/image-preview` | 원본과 분리된 파생 이미지·디코딩 예산·URL 수명 |

- 재연결·인증 만료·모듈 실패·페이지 복원: 접수 작업·미저장 초안 보존 확인.
- 숨은 화면의 승인·완료·예약, 가상화 행의 포커스·드래그 수명 확인.
- 단위 검사: `bun run --cwd webui test`.
- Playwright: Go fixture 한 번 빌드, 테스트별 임시 홈·모의 모델·서버 생성·종료.

```sh
sh scripts/build-ui.sh
bun run --cwd webui playwright install --no-shell chromium
bun run --cwd webui test:e2e:smoke
bun run --cwd webui test:e2e --project=chromium
```

- 릴리스 필수: `@smoke`. 서버 미준비·필수 시나리오 생략 시 실패.
- Firefox·WebKit: `bun run --cwd webui playwright install firefox webkit`, 해당 `--project`로 실행.
- HTTPS/HTTP2: `MECA_UI_TLS=1`, `MECA_UI_CERTIFICATE`, `MECA_UI_KEY`에 테스트 인증서·키 절대경로.
- 성능: `bun run --cwd webui test:performance`로 실제 INP·CLS·LCP 수집. 미수집 지표는 실패.
- 실제 모델: `MECA_LMSTUDIO_URL`·`MECA_LMSTUDIO_MODEL` 설정 후 `test:live-provider`.
- Playwright CLI: 화면·입력·네트워크, 좁은 화면·키보드·forced colors·축소 모션 확인.
- 실제 Safari IME·스크린리더·HTTP/1·HTTP/2·bfcache는 각 실행 범위 구분.
- 연결 파일·쿠키·trace·캡처·로그는 로컬 산출물.

## 저장소에 포함하는 파일

| 분류 | Git 정책 |
| --- | --- |
| `README.md`, `SYSTEM.md`, `CONTRIBUTING.md`, `SECURITY.md`, `docs/` | 현재 사용·계약·개발 문서 유지 |
| `LICENSE`, `NOTICE`, `THIRD_PARTY_NOTICES.md`, 외부 소스 고지 | 배포에 필요한 라이선스·출처 유지 |
| `cmd/`, `internal/`, `api/`, `webui/src/`, 테스트와 fixture | 제품·검증 소스 유지 |
| `internal/serverapi/gen/`, `webui/src/shared/api/gen/` | 재현 가능한 빌드 입력인 API 바인딩 유지 |
| `internal/config/bootstrap/defaults/` | 배포되는 스킬·예시·미디어·고지 유지 |
| `webui/DESIGN.md`, `webui/patches/`, `webui/licenses/` | UI 제작·패치·고지 입력 유지 |
| Go/Bun 의존성 파일, 빌드 스크립트·워크플로 | 재현성과 배포에 필요한 구성 유지 |
| `bin/`, `dist/`, `webui/dist/`, 생성 UI 번들·테마·아이콘 | 빌드 산출물로 제외 |
| `.cache/`, `.local/`, 테스트 보고서·브라우저 인증 상태 | 로컬 작업 자료로 제외 |
| `AGENTS.md`, 로컬 에이전트·IDE·디자인 도구 상태 | 개인 환경으로 제외 |
| 환경변수·토큰·키·실행 DB·로그 | 비공개 실행 상태로 제외 |

- 의도한 fixture·스킬 에셋·API 바인딩은 추적 유지.
- `.gitignore`는 기존 추적 파일·이력을 제거하지 않음. 추적 제외는 대상 확인 후 별도 처리.
- 공개된 자격 증명은 발급처에서 폐기·교체.
- [Git ignore](https://git-scm.com/docs/gitignore)
