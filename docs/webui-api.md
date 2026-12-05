# WebUI 연결 가이드

[문서 목록](README.md) · [서버 API](server.md) · [화면 사용](webui-design.md)

이 문서는 full 배포본의 `meca [path] --server --ui`로 활성화한 내장 WebUI의 계약이다. `server` 배포본은 UI 자산·쿠키 인증·`/v1/ui/*`를 제공하지 않는다. 공통 HTTP·SSE·WebSocket·RPC 명령은 server·full에서 [서버 API](server.md)로 사용한다.

내장 WebUI는 동일 출처 HTTP JSON과 쿠키 인증 WebSocket으로 작업·조회·복구를 처리한다. 서버는 접수된 작업을, 브라우저는 미제출 초안·예약·선택·표시 상태를 보유한다.

## 화면과 API의 대응

| 화면 기능 | 서버 계약 |
| --- | --- |
| 작업공간 목록·폴더 선택·생성·등록 | `listWorkspaces`, `browseFolders`, `createFolder`, `addWorkspace` |
| 명령 후보·해석 | `commandCatalog`, `parseInput`; 브라우저에서 !new·!quit는 거절 |
| 시작·지원 기능·한도 확인 | `capabilities` |
| 전역 모델 설정 | `state:{defaultModel:true}`, `providers`, `discoverModels`, `diagnoseModel`, `setModel:{defaultModel:true,...}` |
| 대화 목록·새 대화 | `listSessions`, `selectSession:{create:true}` |
| 저장 대화 검색 | `searchHistory:{sessionId,query,cursor}`; 저장 메시지·추론의 일치 위치 조회 |
| 대화 열람 | `state:{sessionId}`, `history:{sessionId}`, `detail:{sessionId,...}` |
| 대화 삭제 | `deleteSession:{sessionId}`. 활성 작업을 거절하며 대화 DB·해당 팀 내부 데이터만 삭제 |
| 대화 자원 닫기 | `closeSession:{sessionId}`. 기록 삭제가 아님 |
| 권한·팀·언어 설정 | `setSettings`. 한 번에 항목 하나 |
| 파일 목록·미리보기·감시 | `directory`, `previewFile`, 내장 UI 관찰의 `/v1/files/events` 구독 |
| 파일·폴더 변경 | `mutateFile`, `lookupMutation`; 이름 변경·이동·삭제와 접수 결과 조회 |
| 전체 문서 편집 | `editorRead`, `editorSave`; 전체 UTF-8·revision 검사와 원자적 교체 |
| 선택 참조 보존·전송 | `fileSelections`, `selectFile`, `start.paths`, `steer.paths` |
| 이미지 붙여넣기·파일 첨부 | HTTP `/v1/attachments`, `start.attachmentIds` |
| 저장 첨부 표시 | `history.items[].message.images`, `historyImage`, 인증된 이미지 GET |
| 실행·추가 지시·취소 | `start`, `steer`, `cancel` |
| 승인 대화상자 | snapshot/event의 approval, `detail:{approvalId}`, `approve` |
| 단일·팀 스트리밍 | `/v1/ui/events`의 작업 구독 |
| 컴포저 상태 | `resources`의 서버 RSS, `sessionUsage:{sessionId}`의 누적 토큰, 스트림 실행 상태 |
| 작업 완료 확인 | `taskStatus` |
| 재접속·긴 실행 중 본문 | snapshot/state 페이지, `draft` |
| 사용량·시간·처리량 표시 | `execution.startedAt`·`execution.statistics`, usage 이벤트와 `HistoryItem.completion.statistics` |
| 스킬 탐색 | `listSkills`(최대 32), `suggestSkills`, `getSkill`, `readSkillFile` |

- 탭·선택·접기·스크롤·클립보드·예약 편집은 클라이언트 상태.
- 브라우저 종료 후에도 실행할 요청은 `start`로 접수. 관찰 종료는 작업 취소가 아님.
- 팀의 공개 응답·도구·승인은 스트리밍, 개인 Thinking은 개인 이력 보관.
- 명시적 스킬은 `start.text`의 `#스킬명`으로 전달.

파일 읽기·변경:

- 편집 가능한 파일은 `editorRead` 한 번으로 전체 조회. 편집 불가일 때만 `previewFile` 페이지 사용.
- Preview/Raw는 현재 초안의 표시 전환. 저장은 `editorSave`의 revision 확인 후 수행.
- `mutateFile`: 고유 key(8~128바이트), 부모 목록 revision, 현재 sessionId 전달. 효과 전에 영구 접수.
- 같은 키·의도는 기존 결과 조회, 다른 의도 재사용은 거절. 응답 유실은 `lookupMutation:{sessionId,key}` 사용.
- 상태: pending·applied·rejected·partial·uncertain. 완료 불명은 실제 파일 상태 확인.
- 영향을 받은 대화의 참조는 DB별 트랜잭션으로 갱신. `file_references_changed.mutationKey`를 받아 보유 입력의 참조 재조회.
- 응답 path는 이동 결과, paths는 현재 대화의 확정 참조. `referencesReady`일 때 전송에 반영.
- `errorCode`·`errorMessage`는 부분 완료도 확인. 파일시스템·여러 DB는 단일 트랜잭션이 아니므로 미확인 참조 전송 차단.
- 같은 이름의 별도 대상은 덮어쓰지 않음. 폴더 삭제 취소는 일부 삭제 가능.

`sessionUsage`는 저장된 모델 사용량의 합계다. 모델용 JSON 표현의 본문 토큰 비교는 합산하지 않는다. usage·완료·재연결 snapshot에서 갱신하고 대화 삭제 시 캐시를 제거한다. 전역 모델 폼은 기본 모델만 읽고 변경된 값만 저장한다.

## 대상과 동시성

- 작업공간: `listWorkspaces.id`, 명령 최상위 `workspaceId`. 생략 시 시작 프로젝트, 잘못된 ID는 오류.
- 대화: 생성 응답의 session.id. 조회·모델·팀·닫기·작업에 sessionId 명시.
- state의 taskId·sessionId는 같은 대화에 속해야 함.
- 모델 기본값: `defaultModel:true`. 승인·언어는 전역 설정.
- 탭 전환 시 전역 selectSession 호출 불필요. 미선택 대화도 sessionId로 조회·실행.
- `--concurrency`: 모든 작업공간을 합친 프로세스 상한.

```json
{"id":"models","discoverModels":{"provider":"ollama"}}
```

```json
{"id":"model-save","setModel":{"defaultModel":true,"provider":"ollama","model":"model-id"}}
```

```json
{"id":"start","start":{"sessionId":"session_XXXXXXXXXXXXXXXXXXXXXXXXXX","key":"client-generated-stable-key","text":"선택한 파일을 검토해 주세요","paths":["src/main.go"]}}
```

- 응답 유실: `lookupRequest:{sessionId,key}`로 기존 작업 확인.
- 같은 요청 재시도: 같은 키·입력 유지. 재업로드한 새 첨부 ID는 새 입력이므로 새 키 사용.
- 만료·해제된 첨부 ID도 이미 접수된 요청의 중복 확인에는 사용 가능.
- 모델 작업·파일 효과를 새 키로 무조건 재실행하지 않음.

## 내장 브라우저 인증

| API | 계약 |
| --- | --- |
| `GET /ui/` | 정적 접속 화면 |
| `POST /v1/ui/login` | 서버 토큰을 Bearer 헤더로 제출, 8시간 쿠키 발급 |
| `GET /v1/ui/session` | authenticated·buildId 반환. 인증 전에도 Host·Origin 검사 |
| `POST /v1/ui/logout` | 현재 쿠키 폐기·관찰 취소 |
| `GET /v1/ui/events` | 동일 출처 쿠키 인증 관찰 WebSocket |
| `POST /v1/ui/pick-folder` | 로컬 OS 폴더 선택창 |
| `POST /v1/ui/thumbnail` | 업로드 이미지의 임시 미리보기 생성 |

- 쿠키: HttpOnly·SameSite=Strict, TLS에서는 Secure. `/v1`에만 전송, 주소별 이름 사용.
- 서버 보관: 최대 64개 세션의 해시·만료·취소 상태.
- 로그아웃·쿠키 교체·만료·서버 종료: 해당 쿠키 관찰 취소. 접수된 엔진 작업·별도 Bearer 클라이언트 유지.
- 쿠키 POST·DELETE: 정확한 동일 Origin·`X-Meca-UI: 1` 필수, Host·TLS 검사 적용.
- 로그인 토큰은 URL·localStorage·HTML에 저장하지 않음. 재시작·만료 후 재로그인.

폴더 선택:

- 동일 출처 쿠키와 loopback Host·peer 필요. 동시에 하나, 추가 요청은 409.
- 성공: `{"path":"절대 경로"}`. 취소: `{"path":""}`.
- 데스크톱 미지원: 503, 서버 탐색 모달 사용. 원격 접속도 모달 사용.
- 실행 실패: 500. 2분 시간 초과: 504. 원시 OS 오류·경로 대신 `folder_selection_failed`·오류 코드 기록.
- 연결 해제·로그아웃·종료 시 선택 작업 취소.
- 선택 후 `addWorkspace`가 정책·중복·저장을 처리하고 `workspaces.selectedId` 반환.

업로드·해제·기본 작업 제어·이미지 HTTP는 `X-Meca-Workspace`를 지정할 수 있다. namespace URL은 경로의 작업공간을 사용한다. 파일 감시는 `/v1/files/events?workspace_id=...&path=...`; refresh 알림은 해당 폴더 재조회다.

## 내장 UI 관찰과 복구

`/v1/ui/events`는 full의 `--server --ui`에서 `--protocol`과 무관하게 제공하는 동일 출처·쿠키 인증 WebSocket이다. 한 페이지의 작업·파일 관찰을 한 연결로 결합하며 연결당 구독은 최대 두 개다.

| 프레임 | 동작 |
| --- | --- |
| `{"id":"observer_1","url":"/v1/events?workspace_id=...&session_id=...&cursor=..."}` | 작업 구독 |
| 같은 형식의 `/v1/files/events?workspace_id=...&path=...` | 파일 구독 |
| 같은 id의 새 url | 기존 구독 취소·합류 후 교체 |
| `{"id":"observer_1"}` | 구독 해제 |
| `{"id":"ack","ack":true}` | 처리 또는 해제된 프레임 폐기 후 확인 |

- 서버 봉투: `id`, `messages:[{event,payload}]`. event는 event·snapshot·heartbeat·error.
- payload는 native Notification·FileChange, error는 native Error.
- 미확인 프레임 최대 4개. 델타는 128건·약 256KiB 묶음, 제어는 즉시 전송.
- 단일 메시지가 목표 크기를 넘으면 원본 그대로 전송.
- 구독 해제·로그아웃·연결 종료 시 읽기·쓰기 취소·합류.
- 페이지 이탈·offline: 관찰 종료. pageshow·online: 인증 확인·새 snapshot.
- 재접속 대기: 1~5초 기준 ±25%. 일반 읽기 15초, 인증·handshake 10초.
- Query 네트워크 상태와 인증 상태 분리. 접수 명령 재제출 없음.

복구 화면:

- 실패한 JS 모듈을 import하지 않고 서버 buildId·번들 ID 비교 후 재로드 안내.
- 입력·미저장 파일이 있을 때만 이탈 경고.
- 미저장 파일 한 건을 메모리에 유지, 다운로드 또는 명시적 폐기 가능.
- 인증 만료 시 API Key 입력·보호 조회 캐시·관찰·진행 읽기 정리. 미전송 입력·편집 초안 유지.

## 상태와 스트림 복원

HTTP·스트림·snapshot의 본문 종류·통계·식별자를 검증한 뒤 적용한다.

1. 최초 snapshot의 cursor 확보. nextTask가 있으면 state.afterTask로 읽고 중간 이벤트를 task ID로 병합.
2. 작업 화면은 state.taskId·구독 taskId 필터 사용. 다른 작업의 초안·승인·모델 제외.
3. 순서는 cursor·작업별 sequence, 초안 식별은 taskId·agent·generation 사용. heartbeat는 cursor 유지.
4. truncated 초안은 draft로 조회. 기본·최대 64KiB, 같은 revision과 nextOffset 사용.
5. generation/reset 변경 시 기존 페이지 폐기. 종료와 겹치면 taskStatus·history/detail로 전환.
6. history.through가 historyThrough에 도달한 뒤 live 초안·활동 해제. 조회 시작 revision을 확인해 오래된 응답의 최신 초안 삭제 방지.

- 상태 페이지는 조회 시점별 값. 원자적 전체 작업 목록으로 취급하지 않음.
- draft의 textBytes·thinkingBytes는 실제 수신 길이. offset은 마스킹된 문자열 길이가 아닌 원문 바이트·nextOffset 기준.
- committed는 generation 출력 저장 완료. 새 history와 필요 시 historySequence까지 확인한 후 해제.
- progress·team_progress·tool_started도 이력 인계 경계. 공개 팀 사건은 historySequence, 스킬은 originalReference로 중복 제거.
- 완료 본문은 이력 확인 전까지 유지. 메모리 회수 snapshot은 같은 task·agent·presentation·historySequence의 공개 미리보기 사용 가능.
- 같은 epoch·대화 재연결은 미확인 완료 출력을 표시 한도 안에서 유지. 다른 epoch·대화에는 이월하지 않음.
- 선택한 팀원의 live 출력이 사라지면 전체 보기로 복귀.
- 이미 처리한 cursor·다른 epoch의 지연 프레임은 델타·캐시·예약 처리 전에 폐기. 새 snapshot은 수신 커서 교체.
- usage·usage_progress·request_finished의 마지막 통계는 live 정리 후에도 작은 값으로 유지.

도구와 표시 순서:

- `tool.batchId`: 같은 run·agent의 병렬 wave. 직렬 실행을 시각·이름으로 합치지 않음.
- 개별 실행은 runId·agent·executionId로 연결. Provider callId 재사용은 별도 실행.
- `tool.phase`: UNSPECIFIED·PENDING·RUNNING·SUCCEEDED·FAILED·INTERRUPTED·SKIPPED(`TOOL_PHASE_` 접두부).
- tool_succeeded여도 백그라운드 명령이 실행 중이면 phase는 RUNNING. 이름으로 성공 추정 금지.
- 같은 원본 참조의 sequence를 비교해 오래되거나 순서 불명인 관측이 확정 상태를 덮지 않게 처리.
- `presentation`: 요청 범위의 불투명 ID와 20자리 십진 순번을 점으로 연결. 팀이 순번 발급기 공유, 저장·완료·재연결에서도 유지.
- 같은 요청의 표시 순서는 presentation, 요청 간 순서는 대화 이력. 없는 기록은 이력 순서 유지.
- cursor·historySequence는 전달·조회·확정 확인용. 표시 순번과 별도.
- draft.startSequence·activity.sequence로 발행 순서 확인. 도구 완료는 시작 행 갱신.
- activityTruncated이면 작업 state로 좁혀 조회. 통계는 서버 execution.statistics 사용, 미보고 비용과 0 구분.

SSE 본문 범위는 workspace_id·session_id로 지정한다. 빈 session_id는 본문 미구독이다. 작업·승인·사용량·설정·삭제·generation·참조 전이는 전역 수신한다. 생략 구간의 `event: cursor`는 재접속 위치만 갱신한다. 내장 UI는 재연결마다 새 snapshot을 읽는다.

[공개 이력](server.md#공개-이력과-표시-사건) · [상태 응답](server.md#요청-상태와-복원)

## 파일·이미지 페이지

- 디렉터리: nextOffset·more와 첫 revision 사용. 목록 변경은 conflict·처음부터 재조회. 캐시 적중도 현재 정책·경로·항목 확인.
- 파일 감시 첫 refresh 후 목록 조회를 시작해 초기 중복 조회 방지.
- 미리보기: offset 0의 revision을 같은 path의 후속 페이지에 전달. 불변 캐시는 해당 원문 유지 가능.
- 캐시 부재·원문 변경·마스킹 변경은 conflict. 접근 정책은 캐시 적중에도 재검사.
- 참조 해제: fileSelections의 저장 경로와 selected:false. 실제 파일이 없어도 해제 가능.

이미지:

- 예약은 원본 File/Blob 보유, 실제 제출 직전에 업로드·ID 전달.
- expires_at·lifetime_seconds는 임시 업로드 참조 수명. 실행 대여·저장 첨부는 별도.
- `GET /v1/attachments/{id}`: 메타데이터만 반환.
- 저장 원본: `/v1/workspaces/{workspaceId}/sessions/{sessionId}/images/{sequence}/{index}`, 인증된 실제 MIME 바이너리.
- `?thumbnail=1`: 최대 변 256px PNG, 같은 접근 경계·no-store. query 생략 시 원본.
- 메타데이터는 픽셀 제외, 알 수 없는 bytes는 0.
- promptBytes·commandBytes는 단일 본문·전송 상한이며 전체 초안 보관 예산과 별도.

## 의미 단위 원문과 검색

**detail은 UTF-8 바이트 페이지다.** offset 0의 revision을 후속 요청에 전달하고 서버·source·마스킹 변경 시 기존 페이지를 폐기한다.

| view | source·결과 |
| --- | --- |
| 생략·`DOCUMENT` | 구조화된 JSON 문서. approval은 이 view만 허용 |
| `TOOL_REQUEST`·`TOOL_RESULT` | tool 참조 필수, 인자·결과 JSON 각각 조회 |
| `TEXT`·`THINKING` | historySequence 필수, 해당 본문을 text/plain으로 조회 |

- 응답: text·offset·nextOffset·totalBytes. nextOffset은 완전한 UTF-8 문자 끝.
- limit 안에서 진행 가능한 문자가 없으면 invalid_argument. 문자열 길이로 offset 계산 금지.
- view도 revision·캐시 키에 포함. 서로 다른 revision/view 페이지를 합치지 않음.
- 요청 조회는 결과 payload 복원 생략, 결과 조회는 인자 payload 복원 생략.
- JSON 페이지는 문서 조각이며 개별 페이지의 독립 JSON 파싱을 전제하지 않음.
- 내장 UI는 32KiB씩 읽기. 펼침·모달 닫기 시 요청 취소·캐시 해제. conflict는 첫 페이지부터 갱신.
- API 최대 페이지 64KiB·원문 복원 예산 적용.

JSON 필드 조회:

- `listFields:true`: TOOL_REQUEST/TOOL_RESULT의 최상위 필드명.
- `field`: 반환된 필드명 한 개만 페이지 조회. 문자열은 디코딩한 텍스트, 나머지는 JSON 텍스트로 반환.
- Content-Type: text/plain. field와 listFields 동시 사용 불가, field도 revision에 포함.
- 목록: 64개·이름 합계 4096바이트, 이름별 512바이트.
- 중복·마스킹 변경·표현 불가 키는 빈 목록 반환, 전체 문서 조회 사용.
- UI는 큰 결과에 필드 조회 적용, 동시에 펼친 필드 최대 4개.

`searchHistory`:

- 저장 메시지·추론의 대소문자 무시 부분 문자열 검색. 도구 원문 제외.
- query: UTF-8 1~256바이트. 요청당 16개 이력·512KiB 검사.
- 빈 결과여도 cursor가 있으면 계속 조회. cursor는 작업공간·대화·검색어·원문 revision에 바인딩.
- 마스킹 후 검색, 별도 색인 DB·원문 사본 없음.
- 결과 sequence·thinking·offset·revision을 detail에 전달해 미마운트 이력으로 이동.

## 승인과 운영 상태

- 승인 기본 표시: 작업명·대상·reasons. 최대 16개, 항목별 512바이트.
- 상세 명령·diff: detail.approvalId. 만료 표시는 expiresAt.
- approve는 taskId·approvalId에 바인딩, 이미 결정·만료된 요청은 conflict.
- approval_closed.status: approved·denied·expired·canceled·failed. 승인 성공과 파일 효과 완료는 별도.
- 원문 자원 부족은 즉시 resource_exhausted. 현재 읽기 우선, 화면 전환 시 이전 요청 취소.
- 제어는 별도 입장의 `/v1/workspaces/{workspaceId}/tasks/{taskId}/cancel`·`/approvals/{approvalId}` 사용.
- requestRecords·requestCapacity는 보수적인 접수 할당량. 90%부터 로그, 한도 도달은 새 할당만 거절.
- 기존 조회·중복 확인·완료 기록 유지. 백업에 세션·접수 DB·복구 자원 포함, counter·중복 기록 임의 삭제 금지.

## 완료·예약·편집

- 완료 표시는 HistoryItem.completion의 상태·통계 사용. 종료 사유는 해당 sequence의 detail.
- 후속 예약은 request_finished.outcome 또는 복원 작업 outcome의 성공 확인 후 제출. 확인 불가이면 예약 중지.
- Code Mode 그룹은 runId·agent·부모 실행 ID로 연결. 각 도구 상태는 자신의 executionId로 갱신.
- 부모 call ID는 Provider, 내부 call ID는 실행기가 발급. 시작·완료·백그라운드는 같은 실행 ID 사용.
- 부모 결과의 fallback.outputs와 개별 도구 원문은 별도.
- HTTP 결과는 명령의 단일 결과·요청·작업공간 식별자 검증 후 적용.

편집:

- `editorRead`: 전체 text·revision·editable·reason.
- `editorSave`: 전체 text·revision을 받아 실제 원본 재검사·원자적 교체. 같은 본문은 쓰기 생략, 응답은 새 revision만 반환.
- UTF-8 일반 파일 최대 2MiB. 마스킹·바이너리·잘못된 UTF-8은 저장 거절.
- 브라우저도 capabilities.editorBytes를 입력·붙여넣기 전에 검사. 미리보기 페이지를 편집 원본으로 저장하지 않음.
- FileChange.changedNames·rescan은 변경 힌트. 실제 충돌은 editorProbe의 path·watchRevision으로 확인.
- 같은 watchRevision은 본문 없이 확인, 변경 시 내용 revision 비교. 저장은 실제 바이트로 최종 검사.

[완료 계약](server.md#공개-이력과-표시-사건) · [실행 식별자](server.md#요청-상태와-복원)

## 첨부 미리보기와 정적 자산

- capabilities: imageTypes, imagePixels(64Mi픽셀), previewDecodePixels(8Mi픽셀), thumbnailEdge(256px).
- 헤더 검사 후 작은 이미지만 직렬 로컬 축소·디코딩.
- 큰/미지원 형식은 인증된 `POST /v1/ui/thumbnail`에 원본 바이너리 전송, 최대 256px PNG 수신. DB 저장 없음.
- 서버 픽셀·메모리 입장 적용. 애니메이션은 대표 프레임 표시, 모델용 원본 File 유지.
- 카드 제거 시 표시 URL 해제.
- `/ui/assets/`의 해시 자산만 immutable 캐시. index·favicon·build 메타데이터는 재검증.
- 보안 헤더: object-src 차단·동일 출처 CORP·기능별 Permissions-Policy. Trusted Types는 보고 전용.
- 외부 보고 endpoint·프롬프트·키·파일 내용 전송 없음. 쿠키/Origin·CSP와 외부 Bearer 계약은 독립.
