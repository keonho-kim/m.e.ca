# 도구 목록과 코어 연동

[문서 목록](README.md) · [런타임](runtime.md) · [실행·승인](execution-boundary.md)

모델은 `codemode` 안에서 `tools.*`를 호출한다. `tui`·`server`·`full`의 모든 실행 경로·Provider에 같은 인자 검사·승인·실행·기록 계약을 적용한다.

## 도구 목록

모델 기능·설치 상태에 맞는 공통 함수와 팀 모드의 협업 함수를 제공한다.

| 호스트 함수 | 역할과 사용 조건 |
| --- | --- |
| `tools.execute_command` | `command`에 담긴 명령을 호스트 셸에서 실행한다. 파일 조회·검색·빌드·테스트·패키지 작업과 이동·삭제에 사용한다. |
| `tools.list_command_runs` | 현재 실행기가 소유한 명령의 상태·진행 시간·미수집 결과를 조회한다. |
| `tools.wait_command` | `command_id`로 완료를 기다리거나 현재 상태와 출력 발췌를 가져온다. |
| `tools.cancel_command` | `command_id`로 실행한 프로세스 그룹을 취소하고 관찰한 종료 상태와 부분 출력을 받는다. |
| `tools.create_directory` | `paths`에 지정한 디렉터리와 빠진 상위 폴더를 만든다. |
| `tools.write_file` | 전체 UTF-8 본문으로 파일을 만들거나 교체한다. 빈 본문도 허용한다. |
| `tools.edit_file` | 한 파일의 `edits`를 같은 원본에 대조해 부분 변경한다. 각 `old_text`는 정확히 한 번 일치해야 한다. |
| `tools.view_image` | 래스터 이미지의 현재 원본과 메타데이터를 읽는다. 이미지 입력이 확인된 연결에서 제공한다. [지원 형식과 한도](images.md#view_image) |
| `tools.list_skills` | 스킬 이름·설명·출처·환경 요구사항과 목록 커서를 가져온다. |
| `tools.load_skill` | ID 또는 경로로 `SKILL.md`를 읽어 지침과 읽기 버전을 가져온다. |
| `tools.read_skill_file` | 검증한 스킬 루트 안에서 참고 자료를 읽는다. [스킬 읽기 계약](skills.md#사용자-호출과-호스트-함수) |
| `tools.browser_action` | 전용 브라우저에서 페이지를 열고 이동·클릭·입력 등을 수행한다. Chrome·Chromium과 `agent-browser`가 필요하다. |
| `tools.browser_inspect` | 열린 브라우저의 스냅샷·본문·오류·스크린샷을 얻거나 보관한 관찰을 이어 읽는다. `browser_action`과 같은 실행 환경을 사용한다. |
| `tools.web_fetch` | HTTP(S) URL의 HTML·Markdown·텍스트 문서 한 건을 읽는다. 설치된 Chrome·Chromium과 MECA의 문서 전송 어댑터를 사용한다. |
| `tools.add_team_member` | 독립 작업의 공용 `domain` 키와 `message`를 전달해 한 명을 초대한다. `work_ref`로 기존 공용 제안을 참조하고 `member_name`으로 종료한 세션을 복구할 수 있다. [초대 기준](team.md#시작과-참여) |
| `tools.list_team_members` | 참여 상태, 초대·담당 도메인과 공용 제안, 작업 경로·기여 요약을 조회한다. |
| `tools.read_team_messages` | 팀 공용 대화를 `after` 순번 이후부터 페이지로 읽는다. |
| `tools.set_work` | 합의한 기여, 파일 경로와 현재 맡은 `domains`를 기록한다. 빈 `paths`로 파일 범위를, 빈 `domains`로 업무 담당을 해제한다. |
| `tools.discuss` | 제안·질문·답변·검토 결과를 팀 공용 대화에 게시한다. `reply_to`와 `mentions`로 관련 발언과 동료를 지정한다. |
| `tools.leave_team` | 팀에 작업 결과를 남기고 현재 참여자 세션을 종료한다. 마지막 참가자는 사용자에게 직접 결과를 보고한다. |

[공통 카탈로그](../internal/tools/local/catalog/) · [팀 카탈로그](../internal/tools/team/catalog/catalog.go) · [사용자 명령](usage.md#내부-명령과-키보드) · [서버 명령](server.md#공통-명령)

## 코어 등록과 실행

1. 로컬·팀 카탈로그에서 이름·설명·객체 인자·효과 선택.
2. `internal/tools/codemode`가 TypeScript 명세 생성, Provider에는 `codemode`만 등록.
3. Provider가 완성된 코드 호출 전달, 내장 변환기·실행기가 JS·TS 본문 처리.
4. `internal/agent/run`이 인자 검증 → `Prepare` → 승인 → 대상 재확인 → 실행.
5. 원본 결과·상태 저장 후 코드 Promise에 반환. 모델에는 `result`·자동 전달·`needs_model` 계약 적용.

스크립트는 별도 승인 없이 실행한다. 셸 AST는 실제 명령 문자열을 검사하고, 병렬 호출은 실행 중 작업과 충돌을 확인한다.

[Code Mode](codemode.md) · [도구 계약](../internal/agent/tool/) · [후보 준비](../internal/tools/local/prepare.go) · [실행기](../internal/agent/run/execute.go)

## 도구 추가와 검증

| 변경 대상 | 구현 위치 |
| --- | --- |
| 이름·설명·인자·효과 | [로컬 카탈로그](../internal/tools/local/catalog/catalog.go) 또는 팀 카탈로그 |
| Code Mode 명세·인자 검증 | 같은 카탈로그 스키마 사용. [인자 파싱](../internal/tools/local/catalog/arguments.go) |
| 로컬 효과·후보 | `internal/tools/local`·개별 어댑터·`Prepare` |
| 협업 동작 | [팀 실행기](../internal/tools/team/executor.go) |
| Provider 전송 형식 | 해당 Provider 어댑터 |

검증 항목: 요청별 제공 여부, 잘못된 인자, 승인 후 대상 변경, 호출/결과 연결, 실패·취소와 자원 반환. [검증 명령](development.md#변경-검증)

## 셸과 파일 작업

| 항목 | 계약 |
| --- | --- |
| `reason` | `execute_command`·`write_file`·`edit_file` 필수. 목적을 보이는 문자 포함 한 줄, 최대 64자 |
| `execute_command` | 기본 관측 30초. 계속 실행 중이면 `command_id`·상태·출력 반환 |
| `wait_command` | 기본 대기 180초. 만료 뒤 같은 ID로 계속 조회 |
| `cancel_command` | 실제 프로세스 그룹 취소 |
| 명령 수 | 에이전트당 대기·실행·마무리 합계 16개 |
| 파일 경로 | 세션 `project_root` 기준 상대경로 또는 일반 절대경로 |
| `write_file` | 전체 UTF-8 본문 저장 |
| `edit_file` | 겹치지 않는 변경을 같은 원본에서 검증 후 적용. `old_text`는 정확히 한 번 일치 |
| `format_policy` | 기본 `preserve`: 줄바꿈·EOF 보존. `literal`: 지정 본문 형식 사용 |

- 호출당 `reason` 하나. JSON 키 순서는 무관하며 백그라운드 완료 기록에도 유지.
- 실행기는 프로세스 그룹·출력 파이프를 소유. 최종 보고 전 활성 명령·미수집 결과 확인. 분리된 daemon은 호스트 관리.
- 명령 결과 필드는 대소문자 구분: `command_id`, `Status`, `Stdout`, `Stderr`, `ExitCode`, `Truncated`, `StdoutPath`, `StderrPath`.
- 종료 상태 확인 후 종료 코드 해석. 모델 판단에 필요한 결과를 명시적으로 반환.
- 시작 여부·출력·종료 상태·부분 효과 보존. 긴 출력은 발췌와 실행기 수명의 재조회 로그 제공.
- 개발 자료: `meca develop`으로 검색 후 같은 스킬 ID의 `tools.read_skill_file`로 읽기.

[명령 인자](../internal/tools/local/catalog/commands.go) · [명령 등록부](../internal/tools/local/process/registry.go) · [출력 한도](usage.md#긴-출력) · [실행 경계](execution-boundary.md) · [개발 검색](cli.md#개발-자료-검색)

## 브라우저 연동

| 경로 | 실행 방식 |
| --- | --- |
| `browser_action`·`browser_inspect` | 구조화한 인자를 `agent-browser`에 전달 |
| `web_fetch` | Go HTTP 전송 + 독립 Chromium DevTools 파이프 |

- 실행 위치: MECA 호스트. 서버 모드는 서버 호스트에서 접속·렌더링. `server`에서도 브라우저 자동화·WebFetch 도구를 제공하며, 내장 WebUI와 별도로 설치·실행한다.
- 조작 세션: 첫 `open`에 시작. 전용 이름·임시 설정·소켓 사용, 팀 참여자별 독립.
- `close`: 조작 세션·관찰 정리. 작업 종료·취소: 남은 WebFetch 결과도 회수.
- 사용자 브라우저 탭·개인 프로필은 연결 대상으로 받지 않음.
- 입장 슬롯: 조작 세션·HTML 렌더링 합계 기본 3개. `MECA_BROWSER_MAX_SESSIONS` 양의 정수로 변경.
- 새 브라우저 차단: macOS 메모리 압박 경고/위험, Linux·WSL의 가용량·cgroup v2 반영 잔여량 512MiB 미만, 측정 실패.

[가용성](../internal/tools/browser/runtime/availability.go) · [세션 수명](../internal/tools/browser/session.go) · [입장 관리](../internal/tools/browser/admission.go) · [관찰 구현](optimization-strategies.md#브라우저-관찰과-세션)

### 설치와 갱신

```sh
./meca install --ext browser
```

- 기존 설치는 MECA 종료 후 `meca install --ext browser` 실행.
- 서버·컨테이너는 실제 MECA 실행 계정으로 설치.
- 도우미 위치: `~/.meca/browser/runtime/`. 기존 Chrome·Chromium 또는 관리형 Chrome for Testing Stable 선택.
- 설치 검증: 빈 페이지 열기·스냅샷·종료, 실행 경로 출력. 실패 원인 해결 후 재실행.
- 별도 브라우저: `MECA_BROWSER_EXECUTABLE`에 절대경로 지정.
- 플랫폼: macOS·Linux·WSL amd64·arm64. Linux·WSL에는 Chrome 시스템 라이브러리 필요.
- Docker는 `--init` 등 자식 회수 init 사용. 도우미 설정에 따라 Chrome 샌드박스가 비활성화될 수 있음.
- 관리형 조작 세션은 마지막 확인 후 24시간이 지나면 Stable 조회. 검증 실패 시 기존 설치본 사용.
- 사용 중 버전은 세션 반환까지 보존, 현재·직전 버전 유지. WebFetch는 설치된 경로 사용.
- 도우미·Chrome 고지 함께 보관.

[설치](../internal/tools/browser/runtime/install.go) · [관리형 버전](../internal/tools/browser/runtime/managed.go) · [고지](../THIRD_PARTY_NOTICES.md)

### 브라우저 조작

- 동작: 열기·앞/뒤 이동·새로고침·클릭·입력·키·호버·선택/체크·스크롤·대기·뷰포트·닫기.
- 대상: 현재 스냅샷의 요소 참조 또는 확인한 선택자.
- URL: HTTP(S)만 허용, 포함된 인증정보 거부.
- 인자: 구조화된 필드 사용. [스키마](../internal/tools/local/catalog/browser.go) · [승인 조건](execution-boundary.md#브라우저-조작-승인)

| `browser_inspect` | 결과 |
| --- | --- |
| `snapshot` | 요소 참조·본문·상태. 기본 깊이 5, `selector`로 범위 지정 |
| `text` | 페이지·영역 텍스트 |
| `errors` | 브라우저 오류 |
| `screenshot` | 현재 뷰포트 PNG. 비전 지원 필요, 최대 4096000픽셀 |

스크린샷은 크기·픽셀·메모리 예산 검사 후 디코딩하고 모델 호출 동안 원본을 유지한다. [이미지 한도](images.md#자원과-저장)

### 웹 문서 조회

`web_fetch`는 HTTP(S) 문서 한 건을 읽는다. 첫 호출에 `url`을 전달하며 최종 주소(쿼리·fragment 제외)·제목·본문 첫 페이지를 받는다.

- HTML: 전용 Chromium에서 JavaScript 실행 → 본문 DOM 선택 → 제목·목록·표·코드를 Markdown으로 변환.
- Markdown·텍스트: 직접 읽기.
- 공개 주소: 작업에 필요한 URL 접속. 로컬·사설망: 현재 사용자 요청의 URL과 일치해야 함.
- DNS 검증 IP만 연결. 메타데이터·링크 로컬·특수 주소·공개/사설 혼합 응답 거부.
- 리다이렉트: 공개 URL은 공개 주소, 내부 URL은 같은 출처.
- HTTPS: 호스트·인증서 체인을 실행 호스트의 신뢰 저장소로 오프라인 검증.
- 렌더링 리소스: 최종 문서와 같은 출처의 스크립트·스타일·Fetch/XHR용 GET·HEAD만 검증한 연결로 조회.
- 독립 프로필·DevTools 요청 가로채기·거절 프록시 사용. 개인 쿠키·인증 헤더·Referer·다른 출처 리소스·쓰기 요청 차단.
- 본문 추출·페이지 구성은 MECA 내부에서 수행.

| 자원 | 한도 |
| --- | ---: |
| 압축 해제 문서·렌더링 HTML·변환 본문 | 각각 2MiB |
| 렌더링 리소스 | 48건·응답 합계 4MiB |
| 이어 읽기 중 문서 | 요청당 8개 |

[문서 읽기](../internal/tools/browser/webfetch/document.go) · [목적지 검증](../internal/tools/browser/webfetch/destination.go) · [리소스 처리](../internal/tools/browser/chromium/resources.go) · [전송](../internal/tools/browser/webfetch/client.go) · [네트워크 범위](../SYSTEM.md#네트워크-사용과-데이터-전송)

### 관찰 결과와 이어 읽기

| 항목 | 동작·한도 |
| --- | --- |
| 같은 출처의 동일 관찰 | `unchanged:true`와 기존 결과 참조 |
| 첫 텍스트·웹 문서 페이지 | 기본 2KiB |
| 이어 읽기 | 기본 8KiB, 페이지 최대 16KiB |
| WebFetch 페이지 | 남은 모델 문맥·같은 응답의 페이지 수에 맞춰 조정 |
| 조작 관찰 원문 | 한 건 4MiB, 세션당 16개·32MiB |

- 다음 페이지: 같은 `result_id`·`revision`, `offset=next_offset`.
- 현재 커서만 허용. 읽은 블록은 회수하고 지난 위치·건너뛴 위치는 오류.
- 조작 관찰 만료: close·용량 회수·작업 종료. 문서 커서 만료: 결과 회수·작업 종료.
- 본문은 외부 입력. 스크린샷 사용·공유는 사용자 요청 범위 적용.
- 유효한 모델 판단에서 읽은 페이지·스크린샷은 다음 문맥에서 열람 표시로 교체. 전달 원문은 이력 보존.
- 압축은 미열람 관찰·연결 호출을 보존하고 활성 커서를 전달.

[관찰 저장](../internal/tools/browser/paging.go) · [페이지 예산](../internal/agent/run/webfetch_budget.go) · [문맥 처리](../internal/agent/run/observation_pages.go)
