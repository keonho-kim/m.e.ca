# 서버 API

[문서 목록](README.md) · [제품 구조](../SYSTEM.md) · [WebUI 연동](webui-api.md)

**API 서버는 server·full 배포본, 내장 WebUI는 full 배포본에서 제공한다.** TTY 없이 실행하며 MECA의 작업공간·세션·작업·승인·이벤트 API를 사용한다. 배포 종류는 `meca --help` 첫 줄에서 확인한다.

## 기동

server 배포본도 `--server`를 명시한다. 인자 없는 대화형 시작, `resume`, `--print`, `--mode json`, `--export`, `--diagnose`, `--ui`는 설정·저장소 초기화 전에 거절한다. 모델 진단·이력·이미지·파일·팀·도구는 공통 API로 사용한다. `install`, `uninstall`, `upgrade`, `develop`, `--help`는 제공한다.

```sh
meca --server                         # SSE, 127.0.0.1:8787
meca --server --ui                    # full 전용, 내장 WebUI /ui/
meca --server --concurrency 4
meca /path/to/project --server --protocol socket
meca /path/to/project --server --protocol grpc --listen 127.0.0.1:8788
meca --server --session session_XXXXXXXXXXXXXXXXXXXXXXXXXX
```

| 시작 옵션 | 기본값·의미 |
| --- | --- |
| `--server` | 시작 프로젝트와 등록한 작업공간을 서비스 |
| `--ui` | 내장 WebUI·브라우저 접속 인증 제공. full의 --server에서만 사용 |
| `--protocol sse\|socket\|grpc` | 기본 `sse`; native 전송 하나 선택 |
| `--listen IP:port` | `127.0.0.1:8787` |
| `--session ID` | 현재 프로젝트의 지정 대화 선택 |
| `--token-file PATH` | 기본 `~/.meca/server.token` |
| `--tls-cert PATH`, `--tls-key PATH` | 함께 지정. loopback 외에는 필수 |
| `--allow-host authority` | 정확한 HTTP Host 추가. 반복 가능 |
| `--allow-origin scheme://host:port` | 브라우저 Origin 추가. 반복 가능 |
| `--concurrency N` | 동시 작업 수. 기본 1, 양의 정수. 제품 고정 상한 없음 |

- `socket`: WebSocket. `grpc`: gRPC·gRPC-Web·Connect.
- 모든 전송에서 공통 HTTP 제어·이벤트·첨부·승인 경로 제공.
- `--ui`: 같은 서버 `/ui/` 사용. 대화형 loopback은 브라우저 자동 열기, 그 외는 출력 주소로 접속.
- 정규화한 같은 프로젝트는 서버 한 프로세스만 소유. 다른 TUI·서버가 연 대화는 세션 잠금으로 거절.
- 모든 작업공간은 실행 슬롯·첨부·이벤트·효과 게이트 공유. 세션당 활성 작업 하나.
- 실행 슬롯 부족은 `429 resource_exhausted`. 이미 접수된 같은 키는 원래 작업 반환.
- `concurrency`는 작업 수 상한이며 자원 사전 할당량이 아님. HTTP·연결·메모리·저장 예산은 별도.
- 팀 에이전트는 해당 사용자 작업의 실행 루프·예산 사용.
- 편집·폴더·이름 변경·삭제는 canonical 경로를 잠금 전후 확인. 겹친 경로·상하위 경로만 FIFO 직렬화, 취소 시 대기 제거.
- 범위 미확정 셸·에이전트 효과는 실행과 살아 있는 하위 프로세스가 전체 범위 점유. 둘 다 끝나면 모델 응답 대기 중에도 다른 작업 접근 가능.

[WebUI 시작](webui-design.md#사용-시작) · [호스트 실행 경계](execution-boundary.md)

## 인증과 네트워크

서버 토큰은 모델 Provider API Key와 별도다.

| 토큰 수명 | 동작 |
| --- | --- |
| 기본 파일 | `~/.meca/server.token` |
| 시작 | 새 토큰 준비, 리스너 성공 후 private 파일 원자적 교체 |
| 기존 파일 | 현재 사용자 소유의 private 일반 파일 필요. 형식 오류는 원본 보존·시작 거부 |
| 리스너 실패 | 기존 토큰 유지 |
| 실행 중 | 인증·마스킹에 같은 메모리 토큰 사용 |
| 재시작 | 이전 토큰·브라우저 쿠키 무효화 |
| 경로 소유 | 서버 하나만 사용. 병렬 서버는 별도 `--token-file` 지정, 상위 폴더 사전 생성 |
| 종료 | 소유권 해제, 옆의 `.lock` 파일 유지 |

- 준비 성공 후 `Server token: …`를 stdout에 한 번 출력. 출력 실패 시 서버 종료·오류 반환.
- 토큰은 운영 로그·이벤트·URL에서 제외.
- HTTP·SSE·RPC: `Authorization: Bearer <token>`.
- WebUI(full의 `--server --ui`): `POST /v1/ui/login`으로 같은 토큰을 제출해 HttpOnly·SameSite=Strict 쿠키 발급.
- server 배포본은 쿠키를 발급·인증하지 않으며 `/ui/`·`/v1/ui/*`를 등록하지 않는다. 인증된 UI 경로 요청은 404로 응답한다.
- 쿠키 변경 요청: 정확한 동일 Origin과 `X-Meca-UI: 1` 필수.
- 종료 시작 시 첫 HTTP 헤더 대기 연결을 닫고, 진행 응답은 종료 제한 시간 내 마무리.

외부 `/v1/socket`은 연결 후 첫 텍스트 프레임으로 인증한다.

```json
{"authenticate":"<token>"}
```

- 제한: 5초, 연결당 인증 한 번. 인증 전 명령·시간 초과는 연결 종료.
- 성공: `{"reply":{"id":"authenticate","ok":{}}}`. 이후 제어·구독 가능.
- `/v1/ui/events`는 별도 [동일 출처 쿠키 인증](webui-api.md#내장-브라우저-인증).

| 네트워크 항목 | 조건 |
| --- | --- |
| 기본 Host | 실제 listen 주소. loopback은 같은 포트의 localhost·127.0.0.1·[::1]도 허용 |
| `--allow-host` | 프록시의 정확한 authority. 포트를 보내는 Host는 `meca.example:8787`, 생략하면 `meca.example` |
| `--allow-origin` | 정확한 `scheme://host:port`. 반복 가능, 와일드카드 금지 |
| CORS | 동일 origin 또는 `--allow-origin`의 정확한 일치만 허용. 허용한 요청 origin에 CORS 헤더 응답 |
| loopback 외 바인딩 | TLS 인증서·키 모두 필수, 최소 TLS 1.2 |
| loopback | 평문 HTTP 허용. grpc는 평문 HTTP/2도 제공 |
| HTTPS 프록시 | loopback upstream 구성 가능. 인증서 발급·CA 설치는 별도 |

```sh
meca --server --protocol grpc --listen 0.0.0.0:8787 \
  --tls-cert /private/server.crt --tls-key /private/server.key \
  --allow-host meca.example:8787 --allow-origin https://frontend.example
```

## 공통 명령

[Protobuf 원본](../api/meca/v1/service.proto)을 기준으로 요청은 `Command.operation` 하나, 응답은 `Reply.result` 하나를 사용한다.

- JSON: lowerCamelCase, `int64`·`uint64`는 문자열, `bytes`는 Base64.
- 알 수 없는 필드·중복 operation 거부.
- `Command.workspaceId` 생략 시 시작 프로젝트 사용. 잘못된 ID를 다른 프로젝트로 대체하지 않음.
- `id`: 응답 상관관계. 실제 실행 중복 방지는 `start.key`.

| operation | 입력과 결과 |
| --- | --- |
| `listWorkspaces` | `{}` → `workspaces:{items,defaultId}`. id·path·name·activeTasks·pendingApprovals·error |
| `addWorkspace` | `path` → 작업공간 등록·전역 설정 저장 후 목록과 `workspaces.selectedId`. 실제 경로 기준 중복 제거 |
| `browseFolders` | `path`, `offset` → 서버 폴더 선택용 directory. 한 번에 200개 항목을 읽고 폴더만 반환 |
| `createFolder` | 부모 `path`, 단일 `name` → 생성한 폴더의 directory.path·parent. 보호 경로 검사와 공통 파일 효과 잠금 적용 |
| `mutateFile` | 고유 `key`, `path`, 원본 목록 `revision`, 현재 `sessionId`, `name`·`folder`·`remove:true` 중 하나 → 접수 키·상태·결과 경로·확정 참조·부분 실패 코드 |
| `lookupMutation` | `sessionId`, `key` → 저장된 파일 작업 결과; 파일 효과 재실행 없음 |
| `editorProbe` | `path`, 읽기·저장 응답의 `watchRevision` → 변경 여부·내용 revision; 본문 전송 없음 |
| `sessionUsage` | `sessionId` → 저장된 누적 입출력 토큰과 보고된 비용 |
| `deleteSession` | `sessionId` → 대화와 소유 팀 내부 파일 삭제. 활성 작업·다른 소유자 잠금 거절 |
| `commandCatalog` | `{}` → 브라우저 지원 명령·설명 |
| `parseInput` | `text` → 공통 파서의 action·argument. !new·!quit·:q 거절 |
| `suggestSkills` | `prefix` → 전체 메타데이터에서 최대 32개 이름-prefix 후보. 본문은 읽지 않음 |
| `lookupRequest` | `sessionId`, `key` → 기존 접수 조회. 새 작업·효과를 실행하지 않음 |
| `diagnoseModel` | 선택적 `sessionId`, provider·endpoint·credential·model → 연결·응답 진단. 설정과 키를 저장하지 않음 |
| `editorRead` | `path` → 전체 UTF-8 text·revision·editable·reason. 편집 상한 2MiB |
| `editorSave` | `path`, `text`, `revision` → 현재 원본 재검사와 원자적 교체, 본문을 제외한 새 revision |
| `listSkills` | `cursor`, `limit` → `skills:{items,nextCursor,diagnostics,diagnosticsTruncated}`. 기본·최대 32건 |
| `getSkill` | `id` → `skill:{skill,revision,body}`. 본문 미리보기이며 모델 작업을 시작하지 않음 |
| `readSkillFile` | `id`, 스킬 루트 기준 `path`, `offset`, `limit`, 선택적 `revision` → `skillFile:{revision,text,mediaType,offset,nextOffset,totalBytes,binary}`. offset이 0보다 크면 첫 페이지의 revision 필수 |
| `listSessions` | 선택적 `cursor`, `limit` → 현재 프로젝트의 목록 페이지와 `nextCursor`. 기본 50건, 최대 100건. 미지원 DB는 `unavailable`에 사유를 표시 |
| `selectSession` | `{"create":true}` 또는 `{"sessionId":"…"}` → 상태 |
| `closeSession` | `sessionId` → 해당 세션 자원 해제. 작업 중에는 거부하고 이미 닫힌 자원은 성공 처리. DB는 삭제하지 않음 |
| `state` | 선택적 `sessionId`, `taskId`, `afterTask`, `limit` → 상태 페이지. 기본 32건·최대 100건. `defaultModel:true`는 전역 기본 모델만 읽음 |
| `history` | `before`, `limit`, 선택적 `sessionId` → 현재 프로젝트의 지정 대화 시간순 페이지. 메모리에 없는 대화는 읽기 전용으로 열며 생략 시 native 선택 |
| `searchHistory` | `sessionId`, UTF-8 1~256바이트 `query`, 선택적 `cursor` → 저장 메시지·추론의 일치 위치와 후속 커서. 마스킹 후 검색하며 도구 원문은 제외 |
| `detail` | 원문 source 하나와 `offset`, `limit`, `revision`, 선택적 `sessionId`·`view` → UTF-8 JSON 또는 텍스트 조각 `text`와 바이트 기준 nextOffset. 후속 페이지는 revision 필수 |
| `setModel` | `sessionId` 또는 `defaultModel:true`, `provider`, `endpoint`, `model`, 선택적 `credential`, `thinking`, `reasoningEffort` → 상태. `remember`는 대화별 모델 저장에서 사용 |
| `setSettings` | `permission`, `team`, `language` 중 하나 → 상태. team은 `sessionId` 필수, language는 전역 UI 언어 |
| `start` | `sessionId`, `key`, `text`, 선택적 `attachmentIds`, `paths` → 즉시 작업 ID와 상태. 이미지 전용 요청 허용 |
| `capabilities` | `{}` → API 버전·기능 목록·이미지/상태/상세 한도·동시성·언어·접수 기록 할당량 |
| `providers` | `{}` → provider ID·이름·기본 endpoint |
| `discoverModels` | 선택적 `sessionId`, `provider`, 선택적 endpoint·credential·model → 모델 목록 또는 해당 모델의 이미지·추론 옵션·context·진단 notice. 설정과 Key를 저장하지 않음 |
| `directory` | `path`, `offset`, `limit` → 파일 목록과 다음 offset. 기본 100건 |
| `previewFile` | `path`, `offset`, `limit`, `revision` → 마스킹한 UTF-8 파일 페이지. 기본/최대 64KiB. 후속 페이지에는 revision 필수 |
| `fileSelections` | `sessionId` → 저장된 참조 경로 |
| `selectFile` | `sessionId`, `path`, `selected` → 참조 선택 저장 |
| `historyImage` | `sessionId`, 메시지 `sequence`, 0부터 시작하는 `index` → 첨부 메타데이터. 픽셀은 별도 인증 GET |
| `draft` | `taskId`, `agent`, `generation`, `offset`, `limit`, 선택적 `thinking`, 후속 페이지의 `revision` → 실행 중 원문 페이지. generation 변경은 conflict |
| `commands` | `taskId` → 현재 실행 중인 단일/팀 명령의 ID·agent·상태·경과/마지막 출력 시간. 작업을 실행하지 않는 메타데이터 조회 |
| `resources` | `{}` → 현재 서버 프로세스 RSS 또는 읽기 오류 코드 |
| `listTasks` | 선택적 `sessionId`, `cursor`, `limit` → 영속 작업 목록과 대화 제목 `sessionSummary`. 기본 32·최대 100건, `nextCursor`. 제목은 해당 페이지의 세션 메타데이터만 조회하며 본문은 적재하지 않음 |
| `taskStatus` | `taskId` → 상태 |
| `approve` | `taskId`, `approvalId`, `allow` → 처리 결과 |
| `steer` | `taskId`, `text`, 선택적 `paths` → 다음 안전한 판단 경계에 전달 |
| `cancel` | `taskId` → 취소 요청. 실제 종료는 `request_finished`로 확인 |

모델·설정:

- 세션 모델 우선. 미지정 세션은 요청 접수 시 현재 전역 기본값 적용.
- `setModel`의 같은 연결에서 credential 생략 시 저장된 참조 사용.
- `defaultModel:true`: 전역 저장. 대화별 `remember`: 전역 기본값도 저장.
- 세션 저장 후 전역 저장만 실패하면 세션 모델 유지·부분 완료 오류 반환.
- 저장 모델의 연결은 첫 작업 접수 전에 준비. 연결 실패 중에도 이력 조회·모델 재설정 가능.
- 실행 중 세션 모델 변경 거절. 팀 변경은 다음 요청부터 적용.
- 전역 permission은 활성 작업이 하나라도 있으면 변경 거절. 값은 `default`·`all_mighty`.
- 팀은 세션별, 언어·승인 모드는 전역. WebUI 탭 이동은 전역 선택 변경 없이 sessionId 사용.
- 세션·설정·접수 준비는 직렬 예약, 네트워크·DB I/O는 상태 잠금 밖에서 처리. state·이벤트·취소는 계속 응답.

공통 HTTP 경로:

| 경로 | 계약 |
| --- | --- |
| `POST /v1/command` | Command → Reply |
| `GET /v1/events` | Notification 스트림 |
| `POST /v1/attachments` | 압축 이미지 업로드 |
| `GET /v1/tasks/{taskId}` | task Reply |
| `GET /v1/tasks/{taskId}/approvals` | 해당 작업의 승인만 담은 state Reply |
| `POST /v1/tasks/{taskId}/approvals/{approvalId}` | `{"allow":true}` 또는 false. 생략·타입 오류 거부 |
| `POST /v1/tasks/{taskId}/cancel` | 취소 요청 |

- server·full의 공통 HTTP API는 Bearer 인증. full의 `--server --ui`는 같은 API에 쿠키 인증도 제공하며 `/ui/`에 정적 접속 화면을 등록한다.
- 스킬 조회는 세션 선택 전에도 가능. 첫 목록 스냅샷과 후속 커서 사용, 변경·만료 시 처음부터 조회.
- `getSkill`은 ID, `readSkillFile`은 검증된 루트 상대경로. `start.text`의 `#스킬명`은 명시 호출.
- [이미지 업로드](images.md#사용자-이미지-첨부) · [스킬 페이지](skills.md#사용자-호출과-호스트-함수)

오류는 `Reply.error:{code,message}`로 반환한다.

| 상황 | 응답 |
| --- | --- |
| 잘못된 ID·모델 설정 | `invalid_argument` |
| 없는 세션·원문 | `not_found` |
| 취소된 제어·조회 | `canceled`, HTTP 409 |
| 관찰 마감 | HTTP 504 |
| 용량 초과 | `resource_exhausted`, HTTP 429 |

- HTTP는 오류에 맞는 4xx/5xx 사용. 이미 쓰기 시작한 응답 뒤에 오류 JSON을 추가하지 않음.
- RPC는 애플리케이션 오류 Reply와 인증·프레이밍·스트림의 RPC 상태를 모두 확인.
- 저장·용량 오류는 취소로 덮지 않음. 세션 변경으로 읽기가 취소되면 최신 상태 확인 후 필요한 부분만 재조회.

## 요청 상태와 복원

**`start.key`는 같은 논리 요청의 실행을 한 번으로 묶는다.**

- 키 길이: 8~128바이트. 같은 세션·키·본문 재전송은 기존 작업 반환, 다른 본문은 conflict.
- 입력 digest: native 텍스트·첨부 ID 순서·참조 경로. 첨부 만료·해제 후에도 같은 요청 조회 가능.
- 접수 DB: `~/.meca/server-requests/<project-scope>/requests.db`. project-scope는 정규화 경로 SHA-256.
- 저장 내용: 본문 대신 해시·작업 식별·상태. 실행 전에 접수, 완료 후 종료 상태 확정.
- 현재 프로세스가 소유한 접수는 accepted/running/canceling. 이전 프로세스의 미완료 접수는 interrupted·uncertain.
- 응답 유실은 `lookupRequest`로 확인. 새 키 재실행 전 실제 부분 효과 확인.

| `Task.persistence` | 의미 |
| --- | --- |
| `pending` | 현재 프로세스가 접수·실행 소유 |
| `confirmed` | 종료 상태 저장 확인 |
| `uncertain` | 종료 저장·효과 확인 불가 |

- 완료 쓰기 실패는 취소와 독립된 읽기로 저장 여부 확인.
- 확인 불가: `code=completion_not_saved`, `persistence=uncertain`, 해당 프로세스의 새 접수 차단.
- 실행·쓰기 자동 재시도 없음. 지원하지 않는 저장 형식은 원본 보존·열기 거절.
- `start.text="!compact"`: 유휴 세션, 이미지·참조 없이 접수. cancel 가능, 완료 시 요약·알림 저장. [압축](configuration.md#프롬프트와-compaction)

승인:

- 서버 발급 approval ID와 task ID에 일회성 바인딩.
- 재사용·다른 작업·종료된 승인: conflict.
- All Mighty: `approval_required` 생략, 출처 `all_mighty` 기록.
- 실행 시 대상·버전·사용자 지시 재확인. 잘린 근거는 `detail.approvalId`로 조회.
- 거절·취소·실행기 마감·승인 대기 5분은 해당 승인 종료.

실행·원문 식별:

- 내부 도구 `tool.parentExecutionId`는 부모 Code Mode, `tool.executionId`는 개별 실행, `batchId`는 병렬 묶음.
- `statistics.codeExecutions`·`toolExecutions`: 코드·시작한 내부 도구 실행 수, JSON 정수 문자열.
- Code Mode의 `status`·`result`·`return_status`·`fallback`·`observations`는 도구 결과 본문. `detail.view=TOOL_RESULT`로 부모·내부 결과 각각 조회.
- 모델용 자동 전달 잘림과 저장 원문·API 상세 한도는 별도.
- 모델용 JSON 표현은 모델 문맥에만 적용. `history`·`detail`은 저장 기록을 기준으로 조회. [표현과 원문](model-connections.md#모델용-무손실-표현)
- `execution.statistics`: 완료 사용량·최신 진행 표본. `startedAt`·`measuredMillis`로 처리량 계산.
- `activity`: 제한된 도구·팀·진행·재시도 상태. 확정 원문은 history/detail.
- 모델·스킬·세션/작업 목록·파일 탐색의 조회 입장: 4건, 부족하면 즉시 `resource_exhausted`.
- `commands`: 동기화된 실행 메타데이터, 긴 명령은 `truncated` 접두부. `resources`: 서버 RSS.

[Code Mode 결과](codemode.md#반환과-실행-기록) · [WebUI 복원](webui-api.md#상태와-스트림-복원)

## SSE

- `POST /v1/command`: application/json Command → Reply.
- `GET /v1/events`: SSE Notification. 재개는 `Last-Event-ID` 우선, 다음으로 `cursor`.
- 본문 필터: `workspace_id`·`session_id`. 생략 시 전체 사건, 작업·승인·generation 전이는 전역 수신.
- `task_id`: 작업 한정.

```sh
curl --no-buffer -H "Authorization: Bearer $(cat ~/.meca/server.token)" \
  http://127.0.0.1:8787/v1/events
```

```json
{"id":"new-session","selectSession":{"create":true}}
```

```json
{"id":"submit","start":{"sessionId":"<returned-session-id>","key":"<stable-request-key>","text":"README를 검토해줘"}}
```

- event: `snapshot` 또는 `event`. id: Notification 커서. data: JSON 한 줄.
- 필터로 본문을 생략한 구간: `event: cursor`와 id. 본문·heartbeat로 렌더링하지 않음.
- 작업이 없어도 구독 유지. [heartbeat](#스트리밍과-heartbeat)

## WebSocket

`/v1/socket`에 ws/wss로 접속하고 첫 프레임 인증 후 명령·구독을 주고받는다.

```json
{"command":{"id":"read-state","state":{}}}
```

```json
{"watch":{"cursor":"<last-cursor-or-empty>"}}
```

```json
{"unwatch":{}}
```

- 명령 id: 1~128바이트. 응답·이벤트는 Notification oneof와 Reply.id로 구분.
- 연결당 구독 하나. 새 watch는 이전 구독 정리 후 교체.
- 작업 한정: `watch:{cursor,taskId}`.
- unwatch·연결 종료는 작업 실행을 취소하지 않음.

## gRPC·gRPC-Web·Connect

grpc 모드는 [Connect-Go](https://connectrpc.com/docs/go/grpc-compatibility/)로 세 wire protocol을 제공한다.

- `/meca.v1.MecaService/Call`: Command → Reply.
- `/meca.v1.MecaService/WatchEvents`: WatchRequest → server-streaming Notification.
- native gRPC: HTTP/2 필수. TLS 또는 loopback 평문 HTTP/2.
- 프록시는 HTTP/2·스트림·trailer 유지 필요.
- 브라우저는 gRPC-Web·Connect의 같은 schema 사용. 명령·관찰은 별도 호출.
- 재접속: WatchEvents 취소 후 같은 cursor·taskId로 구독.
- 일반 빌드·설치는 포함된 Go 바인딩 사용. 다른 언어는 `.proto`로 생성.

## 스트리밍과 heartbeat

| 항목 | 동작 |
| --- | --- |
| heartbeat | 마지막 애플리케이션 출력 5초 후, 다음 출력까지 1초마다 |
| SSE | `: heartbeat` 주석·빈 줄 flush |
| 외부 WebSocket·RPC | `event.kind="heartbeat"` Notification |
| 내장 UI 관찰 | `event:"heartbeat", payload:{}` |

- heartbeat는 cursor·이력·재생 로그·사용량에서 제외. 마지막 커서를 덮지 않음.
- task 필터가 있으면 다른 작업의 활동은 해당 heartbeat 유예에 영향 없음.
- SSE 첫 출력·첫 델타·제어·완료·heartbeat는 즉시 flush.
- 연속 델타는 받은 묶음 끝 또는 약 64KiB에서 flush. 별도 대기 타이머·큐 없음.
- 구독 취소·쓰기 실패 시 관찰자 대기·타이머 종료.
- 파일 `FileChange`는 변경·재조회 알림만 제공.

## 이벤트·재접속·수명

- 커서: 프로세스 epoch + 단조 증가 번호. 재시작은 새 epoch, 선택 세션 변경은 유지.
- 사건: 실제 workspace·session·task·agent·run·generation, 작업별 sequence, occurredAt·가능한 errorCode.
- 첫 구독·만료/다른 epoch cursor: snapshot. 보관 cursor: 이후 사건 재생.
- snapshot 적용 후 저장 이력은 history로 별도 조회. 다음 과거 페이지는 `before`, 빈 페이지에서 종료.
- 기본 snapshot의 session·model·team은 native 선택, tasks·executions는 활성 작업 첫 페이지. `state.afterTask=nextTask`로 후속 조회.
- task 필터는 해당 작업의 상태만 구성. 단일 task/execution은 선택 세션 또는 대표 작업. approvals·drafts는 taskId로 구분.
- 초안 키: task·agent·generation. `assistant_delta`는 추가, `draft_reset`은 교체. progress·response·thinking은 완성 본문.
- `committed`는 generation 출력의 이력 저장 상태. 새 history 확인 전 초안 유지, 이후 중복 표시 해제.
- 원문 조회는 `draft`; 완료 후 `historySequence` 또는 도구 참조로 `detail` 조회. generation/reset/revision 변경은 이전 페이지 폐기.
- 저장 이력과 일치한 메모리 초안은 회수하고 같은 generation 읽기를 이력에 연결. 큰 임시 파일 원문은 종료·다음 generation까지 조회 가능.

상세 JSON은 내부 Go·DB 구조체와 독립된 공개 문서다.

| kind | 공개 본문 |
| --- | --- |
| `tool` | `event`: 완전한 표시 이벤트 |
| `message` | `sequence`, `message:{id,role,content,incomplete}` |
| `event` | `sequence`, `event`: 완전한 표시 이벤트 |
| `approval` | `approval:{preview,command}`. command는 directory와 findings의 command·reasons·targets |

- event: kind·agent·final·runId·text·thinking·callId·approvalSource·changePreview와 존재하는 call·output·operation·reference·usage·statistics·team.
- call: executionId·parentExecutionId·id·name·arguments. reference: sessionId·sequence.
- arguments·output은 원래 JSON. 원본 숫자도 유지. sequence·토큰·시간·순서·revision의 64비트 정수는 문자열.
- operation은 실행·상태·명령·결과·실패·프로세스·파일 변경의 공개 관측만 포함.
- checkpoint·Provider continuation·캡처·실행 판정 대상은 제외.

```json
{"kind":"tool","event":{"kind":"tool_succeeded","call":{"id":"write","name":"write_file","arguments":{"reason":"Save verified result","path":"result.txt","content":"written"}},"output":{"ok":true}}}
```

- detail view: `DOCUMENT` 기본 JSON, `TOOL_REQUEST`·`TOOL_RESULT` 인자/결과 JSON, `TEXT`·`THINKING` 이력 본문. 승인 원문은 DOCUMENT만 허용.
- `text`는 UTF-8 조각. 같은 revision의 `nextOffset`으로 조립. 서버·원문·마스킹·view 변경은 conflict.
- [페이지·검색 계약](webui-api.md#의미-단위-원문과-검색) · [공개 표시 사건](#공개-이력과-표시-사건)

### 입력과 연결 한도

| 대상 | 한도 |
| --- | --- |
| 제어 요청 / 요청 텍스트 | 17MiB / 16MiB |
| 입력 예약 | 합계 32MiB, 실제 읽기를 32KiB 단위 예약 |
| 이미지 업로드 예약 | 별도 합계 128MiB |
| TCP 연결 | 64개, HTTP·TLS 해석 전 적용·유휴 포함 |
| 일반 HTTP / 관찰 스트림 / 작업 제어 | 32 / 16 / 4개 |
| HTTP/2 연결별 스트림 | 37개: 일반 32·제어 4·거절 여유 1 |
| 헤더 / 본문·프레임 읽기 / 쓰기 | 5초 / 30초 / 15초 |
| WebSocket 인증 | 5초 |
| HTTP JSON 응답 인코딩 | 합계 32MiB, 전송 완료까지 유지 |

- 해석한 명령은 처리·응답까지 디코딩 크기의 예약 유지. 압축 RPC는 해제 전 17MiB 예약 후 실제 크기로 조정.
- 입력을 다 읽으면 읽기 마감 해제. 완료 명령 예약은 다음 소켓 프레임 대기 전에 반환.
- 초과 연결은 즉시 닫고 용량 부족 입력은 작업 접수 전에 거절.
- `/v1/tasks/`·작업공간 namespace의 승인·취소는 별도 제어 입장 사용.
- 큰 JSON 응답만 협상된 gzip 적용. 자원 부족 오류도 상관관계 ID 크기 제한.

### 조회와 캐시 한도

| 대상 | 한도 |
| --- | --- |
| 세션 목록 | 1~100건, 기본 50 |
| 세션 목록 snapshot | 2분, 8건·합계 8MiB, 개별 2MiB. ID·정렬 시각 보관 |
| 이력 페이지 | 1~100건, 기본 32 |
| 이력 표시 / 상세 원문 복원 | 32MiB / 512MiB. 큰 복원은 동시 1건 |
| 상세 페이지 | 1~65536바이트, 기본 65536 |
| 상세·파일 캐시 | 문서 4건, 문서별 메모리 64KiB, 압축 파일 합계 64MiB |
| 캐시 블록 | 독립 압축 64KiB. 필요한 페이지만 복원 |
| 공용 payload 예약 | 원문 조회·journal 변환 합계 512MiB |
| 원문 작업 입장 | 가중 예산 8: 작은 history·이미지 메타데이터 1, 편집·미리보기·detail 2, 이미지 복원·축소 5 |

- 목록 cursor는 프로젝트·정렬 경계·프로세스에 바인딩. 변경·만료·재시작은 처음부터 재조회.
- 후속 목록은 저장 ID·시각에 해당하는 DB만 조회. 변경·삭제 세션은 건너뛰고 새 목록에서 확인.
- 미리보기는 작은 scratch로 전체 무결성 검사. 원문 크기만으로 표시 거절하지 않음.
- 큰 원문·입장·payload 예산 부족은 대기열 없이 `resource_exhausted`, 예약 반환. 원본 삭제·잘림 없음.
- 캐시 한도·디스크 여유 부족은 캐시 없이 페이지 수집. 세션 export는 이 API 읽기 한도와 별도.
- 이미지 메타데이터 예약은 픽셀 작업 대기 전에 반환. 디코딩·원본 바이트 예산도 적용.
- 논리적인 읽기·변환 예약과 OS RSS는 별도.

### 이벤트·초안·이미지 한도

| 대상 | 한도 |
| --- | --- |
| 공통 이벤트 보관 | 2048건·8MiB 중 먼저 도달한 값 |
| 이벤트 본문·Thinking | 각각 16KiB, 큰 델타 분할 |
| snapshot 초안 | 출처별 본문·Thinking 각각 4KiB, 합계 512KiB. `truncated`·`textBytes`·`thinkingBytes` 제공 |
| 초안 메모리 | 원문·미리보기 합계 16MiB, 메모리 원문 필드당 128KiB |
| 초안 임시 파일 | 프로세스 합계 512MiB. reset·종료 시 해제 |
| 방향 수정 대기열 | 16건·합계 1MiB |
| native 작업 오류 | 4KiB, 읽기 전 필드 크기 검사 |
| 임시 이미지 | 16개·합계 256MiB·5분 |
| 이미지 입력 | 한 장 64MiB·67108864픽셀, 요청당 8개·128MiB |
| 공용 이미지 디코딩 | 768MiB |
| 저장 이미지 썸네일 | 최대 변 256px PNG, 캐시 32개·4MiB |
| 관찰자 공유 사건·JSON | 128개·1MiB, 동시 관찰 중에만 유지 |

- 임시 이미지는 불변 바이트 대여. 서버 종료 시 만료 타이머 취소·합류.
- 저장 이미지: `/v1/sessions/{sessionId}/images/{sequence}/{index}`. 선택 여부와 무관하게 인증·세션 접근 검사.
- `?thumbnail=1`: JPEG·PNG·WebP EXIF 방향 반영, 같은 원본의 동시 변환 병합.
- 썸네일 적중에도 원본 메타데이터·DB/WAL·접근 확인, 전송까지 읽기 대여. 원본·썸네일 모두 no-store.
- 공유 사건 캐시는 마스킹 변경·공유 관찰 종료 시 회수.

### 저장과 종료

| 대상 | 한도 |
| --- | --- |
| 프로젝트 대화 할당 | 4096개 |
| 서버 접수 기록 | 100000개 |
| 세션 DB | 페이지 상한 512MiB. 기존 초과 DB는 보존·추가 성장 차단 |
| 새 저장 할당·캡처 증가 | 파일시스템 여유 1GiB 확인 |
| 실행기 재조회 로그·결과 | 256MiB·256건 |

- WAL은 checkpoint로 정리하되 활성 reader 동안 별도 공간 사용 가능.
- 확정적으로 게시 전 실패한 예약은 한 번 반환. 게시·커밋 시도 또는 결과 불확실 예약은 유지.
- 90%부터 `storage_capacity_low` 기록. 한도 도달 시 새 할당만 거절, 기존 조회·중복 확인·완료 기록 유지.
- 기존 DB·접수 기록 자동 삭제·불확실 counter 초기화 없음. OS 디스크 quota와 별도.
- 재조회 로그는 DB 확정된 오래된 결과부터 회수. 미확정 결과를 보존하며 공간 부족은 오류.
- 원자적 교체는 쓰는 파일 한 개만큼 추가 공간 사용 가능. 임시 파일 만료는 DB·export에 영향 없음.
- 느린 관찰자·쓰기 실패는 해당 연결만 종료. 접수 작업은 서버 context에서 계속 실행.
- 정상 종료: 새 접수 차단 → 모델·도구·승인 취소/합류 → 실행기·클라이언트·DB·잠금 해제.
- 강제 종료 후 실제 저장·부분 효과 확인. 불확실한 도구 효과 재생 없음.

## 개발과 생성

| 모듈 | 기능 |
| --- | --- |
| `internal/commands/server` | 작업·선택/실행 세션·승인·이벤트·원문 읽기 대여 |
| `internal/serverapi` | 인증·전송·공개 투영 |
| `internal/serverapi/eventstream` | heartbeat·SSE 작성 |
| `internal/serverapi/detail` | 원문 마스킹·페이지 캐시 |
| `internal/storage/serverrequests` | native 접수·종료 저장 |

일반 제품 빌드는 포함된 생성 코드를 사용한다. 재생성은 `protoc`와 고정된 Go generator를 사용한다.

```sh
go build -modfile=devtools/go.mod -o bin/devtools/ \
  google.golang.org/protobuf/cmd/protoc-gen-go \
  connectrpc.com/connect/v2/cmd/protoc-gen-connect-go
PATH="$PWD/bin/devtools:$PATH" protoc -I api \
  --go_out=internal/serverapi/gen --go_opt=module=github.com/keonho-kim/meca/internal/serverapi/gen \
  --connect-go_out=internal/serverapi/gen --connect-go_opt=module=github.com/keonho-kim/meca/internal/serverapi/gen \
  api/meca/v1/*.proto
```

`api/meca/v1/*.proto`를 수정하고 descriptor·메시지·RPC 바인딩을 함께 생성한다. 생성 파일은 직접 편집·수동 분할하지 않으며 350줄 제한에서 제외한다.

## 동시 읽기와 세션 귀속

- state의 sessionId·taskId는 같은 대화에 속해야 함. 불일치는 `invalid_argument`.
- 세션 지정 응답은 해당 대화의 작업만 포함. 팀 설정 이벤트도 실제 대상 sessionId 사용.
- task 한 건 조회는 전체 목록 정렬·복사 생략.
- 명시 세션의 history/detail은 읽기 대여 사용. 닫는 세션의 읽기는 취소·합류.
- 세션 교체 정리 실패 시 snapshot/state 재조회.
- 팀원 재참여에도 generation 증가. 이전 페이지는 conflict.
- 초안 임시 저장 실패는 해당 파일·예약을 반환하고 모델 작업은 유지.
- `selectFile:{selected:false}`는 저장된 경로를 정확히 지정. 실제 파일 삭제·이동 후 또는 이미 해제된 선택도 처리 가능.
- 없는 저장 이미지 sequence는 HTTP 404/not_found.

## 작업공간 자원과 파일 감시

- 작업공간은 전역 `workspaces`에 실제 절대경로로 저장, 사용 시 런타임 개방.
- 기본 작업공간·활성 대여/실행/업로드·불확실 저장을 제외하고 idle 4개 유지.
- 닫는 중 재개방은 대기, 종료는 모든 정리 완료 확인.
- `GET /v1/files/events`, RPC `WatchFiles`: 활성 디렉터리 한 개의 변경 알림. 공통 관찰 한도 적용.
- 감시 취소 시 watcher·작업공간 대여 반환.
- 파일 작업 접수 DB: 작업공간별 100000건, 본문·처리 중 예약 합계 32MiB, DB 64MiB.
- 결과 저장 공간 확보 후 파일 효과 실행. 재시작 뒤 완료 불명은 `uncertain`.

[파일 변경·접수](webui-api.md#화면과-api의-대응) · [UI 관찰](webui-api.md#내장-ui-관찰과-복구)

## 공개 이력과 표시 사건

| 형식 | 본문 |
| --- | --- |
| `HistoryItem` | sequence·truncated와 message/event/completion 중 하나 |
| `message` | 사용자·에이전트 본문·이미지 메타데이터 |
| `completion` | COMPLETED·FAILED·INTERRUPTED·DENIED·EXHAUSTED 상태와 statistics |
| 공개 `Event` | message/work/notice/tool/completion 중 하나 |
| 팀 발언 / 기여 | message / work.summary·work.details |
| `notice` | RETRYING·COMPACTION_STARTED·COMPACTION_FINISHED·SKILL_READ와 스킬 메타데이터 |

- 입·퇴장·작업·사용량·승인 전이는 표시 본문 없는 제어 사건.
- notice·completion에 임의 답변 본문을 넣지 않음. 종료 사유는 해당 history sequence의 detail로 조회.
- `request_finished.historyThrough`·`Task.historyThrough`: 확정된 표시 이력 경계.
- `HistoryPage.through`가 경계에 도달하면 live 완료 출력 해제 가능.
- `historySequence`: 공개 저장 위치. `originalReference`: 원본 소유 대화·순서. 네트워크 cursor와 별도.
- `request_finished.outcome`·`HistoryItem.completion`: 실행 결과. 접수 DB의 answered는 종료 저장 상태이며 결과 미확인 시 outcome 생략.
