# CLI

[문서 목록](README.md) · [TUI 사용](usage.md) · [설정](configuration.md) · [배포 파일](releases.md)

`meca`는 프로젝트 대화·비대화형 작업·개발 자료 검색·설치 관리를 제공한다. TUI·비대화형 대화 명령은 `tui`·`full`, API 서버는 `server`·`full`, 내장 WebUI는 `full` 배포본에서 실행한다.

```sh
meca --help
```

## 지원 명령

| 명령·옵션 | `tui` | `server` | `full` |
| --- | --- | --- | --- |
| `meca [path]`, `resume` | TUI 시작 | 사용 불가 | TUI 시작 |
| `--print`, `--mode json`, `--export`, `--diagnose` | 비대화형 실행 | 사용 불가 | 비대화형 실행 |
| `meca [path] --server` | 사용 불가 | API 서버 | API 서버 |
| `--server --ui` | 사용 불가 | 사용 불가 | 내장 WebUI |
| `--help`, `develop`, `install`, `upgrade`, `uninstall` | 제공 | 제공 | 제공 |

`meca --help` 첫 줄에 현재 종류를 표시한다. server는 대화형·비대화형 대화 명령과 `--ui`를 설정·저장소 초기화 전에 거절한다. `--session`은 tui·full의 대화 복원과 server·full의 서버 시작에 사용한다. 세 종류의 도구·모델·팀·스킬은 같은 실행기를 사용한다.

## 프로젝트와 저장 대화

```sh
meca
meca /path/to/project
meca resume
meca /path/to/project --session SESSION_ID
```

- 경로 생략: 현재 디렉터리. 지정 경로는 실제 디렉터리인지 확인하고 심볼릭 링크 정규화.
- 일반 시작: 해당 프로젝트의 저장 대화 목록.
- `resume`: 모든 프로젝트의 저장 대화 목록.
- `--session`: 선택한 프로젝트의 대화를 직접 복원.
- 모델 선택: TUI `!model` 또는 WebUI 설정. 비대화형 실행은 세션 모델 또는 전역 기본 모델 사용.

[모델 연결](model-connections.md) · [대화 보존](configuration.md#세션-저장과-복원)

## 비대화형 실행

```sh
meca /path/to/project --print "이 변경 사항을 검토해줘"
meca /path/to/project --mode json "요청한 파일을 만들어줘"
meca /path/to/project --session SESSION_ID --print "이어서 수정해줘"
git diff | meca --print "입력한 변경 사항을 검토해줘"
```

| 옵션 | 동작 |
| --- | --- |
| `--print` | 한 요청의 최종 답변을 stdout에 출력 |
| `--mode json` | 시간순 실행 이벤트를 stdout에 JSONL로 출력 |
| `--session ID` | 저장 대화와 모델 선택을 복원 |

- 요청 입력: 명령 뒤의 텍스트와 파이프 stdin.
- 저장: 대화·도구 결과를 세션 DB에 기록.
- 승인: 저장된 모드 적용. 기본 모드에서 사용자 확인이 필요한 작업은 차단.

[실행과 승인](execution-boundary.md#자동-승인과-파일-도구)

### 대화 내보내기

```sh
meca /path/to/project --session SESSION_ID --export > conversation.jsonl
```

- 선택한 세션의 시간순 원본 기록과 수집된 긴 도구 출력을 JSONL로 출력.
- `--session` 필수. 요청 텍스트·`--diagnose`와 동시 지정 불가.
- [이벤트 형식](diagnostics.md)

### 모델 연결 진단

```sh
meca /path/to/project --diagnose
meca /path/to/project --session SESSION_ID --diagnose
```

- 실제 모델 연결로 응답·Thinking·추론 강도 진단.
- 요청 텍스트와 동시 지정 불가.
- [연결과 기본값](model-connections.md#연결과-기본값)

## 개발 자료 검색

설치된 `development` 스킬의 참고 자료를 모델 연결 없이 검색한다.

```sh
meca develop "delayed task queue"
meca develop "incremental parsing"
meca develop --help
```

- 검색어: 가이드에서 사용하는 구체적인 영어 키워드 2~5개. 하나의 문자열 또는 여러 인자로 전달.
- 일치: 공백으로 구분한 키워드를 대소문자 구분 없이 문자 그대로 검색.
- 순위: 일치 단어 수, 제목·경로 일치 순.
- 결과: 파일별로 가장 관련된 절의 경로·줄 번호·제목·일치 단어 수, 최대 10건.
- 편집 반영: 다음 검색부터 적용.

```text
references/algorithms/scheduling-and-streams.md:5: Delayed tasks and expiring entries [3/3 terms]
```

| 항목 | 경로·조건 |
| --- | --- |
| 실행 파일 | `~/.local/bin/meca` |
| 자료·검색 스크립트 | `~/.meca/skills/development/` |
| 실행 환경 | `/bin/sh`, `awk`, `find`, `sort`; 스킬 디렉터리 접근·파일 읽기 권한 |
| PATH 미등록 | `~/.local/bin/meca develop "검색어"` |
| 스킬 미설치 | `meca install` |
| 프로젝트·공유 스킬 | `sh <skill-root>/scripts/search.sh "keywords"` |

- 검색 중 공유 잠금으로 설치·제거를 차단한다. 취소 시 프로세스 그룹과 잠금을 정리한다.
- 에이전트 호출: `tools.load_skill`로 지침 확인 → 다음 코드 호출의 `tools.execute_command`로 검색 → 같은 스킬 ID의 `tools.read_skill_file`로 본문 읽기. 명령에는 현재 승인 정책 적용.

[개발 스킬](builtin-skills.md#개발-방향과-참고-자료) · [도구 계약](tools.md#셸과-파일-작업)

## 설치·업데이트·삭제

### 설치

받은 실행 파일이 있는 폴더에서 실행한다.

```sh
./meca install
./meca install --no-shell
./meca install --ext browser --no-shell
```

- 설치 대상: 현재 계정의 `~/.local/bin/meca`, PATH 등록, 기본 설정·프롬프트·스킬·로컬 암호화 키 저장소.
- 키 저장소: 실제 API Key 저장 어댑터로 생성·저장·조회·권한 검사.
- 데이터 보존: 설정·모델 연결·자격 증명·대화·배포 목록 밖의 개인 스킬과 추가 자료.
- 파일 갱신: 배포 기본 프롬프트와 스킬 파일. 개인 지침은 프로젝트 `AGENTS.md` 또는 별도 스킬에 보관.

| 옵션 | 동작 |
| --- | --- |
| `--no-shell` | 설치 후 로그인 셸 자동 시작 생략 |
| `--ext browser` | 기본 설치 후 브라우저 도구와 실행 환경 준비 |

tui·full의 대화형 설치는 PATH 적용이 필요하면 로그인 셸을 연다. server 설치는 셸 자동 실행 없이 실행 파일 경로와 `--server` 시작 방법을 출력한다. 자동화·비대화형 설치는 새 터미널 또는 `exec "$SHELL" -l`로 PATH를 반영한다. 브라우저 준비 실패는 완료된 기본 설치 상태와 함께 보고한다.

[브라우저 설치](tools.md#설치와-갱신) · [프롬프트](configuration.md#프롬프트와-compaction) · [기본 스킬 배포](builtin-skills.md#배포와-초기화)

### 업데이트

실행 중인 MECA를 종료한 뒤 실행한다.

```sh
meca upgrade
meca upgrade --tui
meca upgrade --server
meca upgrade --full
```

- 종류 생략: 현재 tui/server/full 유지. 종류 전환은 해당 옵션으로 지정한다.
- 대상: 최신 정식 릴리스의 해당 플랫폼 아카이브. SHA-256 검증 후 설치.
- 당일 재배포: 같은 날짜의 최신 파일 적용.
- GitHub 인증 순서: `GH_TOKEN` → `GITHUB_TOKEN` → 로그인된 `gh`.
- 수동 적용: [아카이브](releases.md#배포-파일)를 받아 압축 해제 후 `./meca install --no-shell` 실행.

### 삭제

**실행 중인 MECA를 종료하고 필요한 데이터를 백업한 뒤 실행한다.**

```sh
meca uninstall
```

- 삭제 대상: 설치 실행 파일, MECA의 PATH 등록, API Key·암호화 키를 포함한 `~/.meca` 전체.
- 실행 파일이 다른 프로그램으로 교체되었거나 PATH 등록이 수정된 경우 오류 반환.
- `~/.meca`가 볼륨 마운트 지점이면 내용을 제거하고 빈 디렉터리 유지.
- 읽기 전용·권한·하위 마운트 오류는 표시된 경로의 문제를 해결한 뒤 같은 명령으로 재시도.
- 제거 중 일반 시작과 설치 차단.

[백업과 복구](configuration.md#api-key-암호화와-복구)

## 서버와 내장 WebUI

API 서버는 `server`·`full`, 내장 WebUI는 `full` 배포본에서 실행한다.

```sh
meca /path/to/project --server --ui          # full
meca /path/to/project --server --protocol sse # server·full
meca /path/to/project --server --protocol socket
meca /path/to/project --server --protocol grpc
```

연결·인증 옵션: `--listen`, `--token-file`, TLS 인증서·키, Host·Origin 허용 목록, `--concurrency`. [서버 옵션](server.md#기동) · [WebUI 접속](webui-design.md#사용-시작)

## 종료 상태

| 코드 | 의미 |
| --- | --- |
| `0` | 명령 완료 |
| `1` | 입력·설정·실행·정리 오류 |
| `130` | 취소 |

- 오류 안내: stderr. `--mode json`·`--export`의 stdout: JSONL.
- 취소와 저장·정리 오류가 겹치면 오류를 우선 보고.
- [오류 분류](diagnostics.md#중앙-소유권과-오류)
