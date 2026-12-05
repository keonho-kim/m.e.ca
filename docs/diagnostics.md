# 이벤트와 운영 로그

[문서 목록](README.md) · [CLI](cli.md) · [서버 API](server.md) · [런타임](runtime.md)

이벤트는 작업 기록, 운영 로그는 장애 진단이다. 같은 작업 ID로 연결하며 대화·도구 원문은 운영 로그에 복제하지 않는다.

## 이벤트

- 순서: 커서 기준. `occurredAt`은 표시 시각이며 누락 시 조회 시각으로 대체하지 않음.
- 식별: 사건 범위에 따라 `sessionId`, `taskId`, `agent`, `runId`, `generation`, `callId` 사용.
- 오류: 가능한 경우 `errorCode` 제공.
- 영속 사건: 저장 확정 후 전달. 토큰 델타·heartbeat는 연결 수명 메시지.
- 스킬 명시 호출: `notice.code=SKILL_READ`, `notice.skill`. `load_skill` 성공: `tool.skill`·도구 참조.
- 팀 발언·기여는 작성자 본문, 재시도·요약·스킬 읽기는 고정 코드 알림. 제어·완료 통계는 각각의 형식.
- Code Mode 내부 도구: `tool.parentExecutionId`로 부모 코드 실행 연결. 코드·호스트 실행 수 별도 집계.
- `return_status:undefined`: 반환 누락. 정상 종료의 `fallback.outputs`·잘림 표시 확인. 실패는 `status:error`로 구분.

[서버 커서·복원](server.md#이벤트재접속수명) · [WebUI 관찰](webui-api.md#내장-ui-관찰과-복구) · [공개 이력 형식](server.md#공개-이력과-표시-사건) · [Code Mode 결과](codemode.md#반환과-실행-기록)

## 운영 로그

| 항목 | 값 |
| --- | --- |
| 서버·CLI 출력 | stderr JSONL |
| TUI 출력 | `~/.meca/logs/run-<id>/current.jsonl` |
| 레벨 | `MECA_LOG_LEVEL=debug\|info\|warn\|error`, 기본 info |
| 공통 필드 | `time`, `level`, `msg`, `component`, `operation` |
| 작업 연결 | `request_id`, `session_id`, `task_id`, `run_id`, `agent`, `call_id` |
| 모델·오류 | `generation`, `attempt`, `duration_ms`, `error_code` |

- tui·full의 비대화형 대화 실행은 stdout에 최종 답변·JSON 이벤트·export를 쓴다. server·full의 서버 실행은 준비 성공 시 토큰을 stdout에 한 번 표시하며, 작업 결과·이벤트는 API 연결로 전달한다.
- `server_listening`: listen·protocol 기록. 서버 토큰은 준비 완료 시 stdout에 한 번만 표시.
- debug: 도구·저장·제어·스트림 종료, 작업·스킬·승인·느린 호출·실패·재시도 기록.
- 인증 헤더·API Key·요청/응답·Thinking·셸 출력·스킬 본문 제외.
- 허용 메타데이터만 인코딩·마스킹하고 필드 길이 제한. 본문은 세션 저장소에 보존.
- `error_code`는 분류값. Provider·OS·SQL 오류 전문과 HTTP TLS·panic 원문은 제외.

| 진단 사건 | 의미 |
| --- | --- |
| `team_invitation_phase` | `run_id`·`invitation_id`로 연결한 초대 단계의 `operation`·`duration_ms` |
| `invite_reserve` / `invite_prepare` / `invite_activate` | 예약 판단 / 개인 세션 준비 / 최종 합류 소요 시간 |
| `invite_first_model` | 초대 시작부터 첫 모델 호출까지 |
| `browser_launch_failed` | full의 WebUI 자동 열기 실패. 서버 접속은 유지 |
| `access_rejected` | 보호 API의 인증·Host·Origin 거절. 공개 접속 상태 조회는 제외 |
| `browser_runtime_cleanup_failed` | 관리형 Chrome 정리 실패. 선택된 버전은 계속 사용 |
| `storage_capacity_low` | 저장 할당 90% 이상. `count`·`limit`·`near_limit/full` 기록, 원본·백업 자동 삭제 없음 |
| `context_represented` | debug. 모델용 JSON 비교 후 `status:adopted/original`·준비 시간 기록. 원문 제외 |

`context_represented`의 채택 기록에서 `input_tokens`는 후보 본문 토큰, `input_source`는 `tokenizer`, `count`는 절감한 본문 토큰, `bytes`는 후보 크기다. 전체 요청 사용량·비용과 별도이며 화면 합계에 더하지 않는다. 변환이나 측정을 건너뛴 결과는 이 사건을 기록하지 않는다. [적용 조건](model-connections.md#모델용-무손실-표현)

`usage`·`generation_finished`의 성능 필드:

| 필드 | 의미 |
| --- | --- |
| `duration_ms` / `first_output_ms` | 시도 전체 시간 / 첫 출력까지 시간 |
| `input_tokens`, `input_source` | 입력 토큰 수와 출처 |
| `context_window`, `output_budget` | 적용된 토큰 예산 |
| `before_compact_tokens`, `before_compact_source` | 자동 압축 직전 입력·출처 |
| `rate_source`, `timed_tokens`, `timed_ns` | TPS 측정 출처·토큰·시간 |

- `input_source`: `usage`(Provider 보고), `tokenizer`(사전 실측), `estimate`(바이트 추정), `provider`(용량 거절 시 보고값), `watermark`(저장 점유량), `watermark_estimate`(추정 포함 점유량).
- `rate_source`: `provider`(서버 생성 시간), `received`(첫 출력 뒤 토큰 증가분·수신 간격).
- 호출별 수치는 export의 `generation`에서도 확인. [화면 집계](usage.md#화면과-사용량)

## 중앙 소유권과 오류

| 모듈 | 기능 |
| --- | --- |
| `internal/diagnostics/catalog` | 오류 코드·문구·복구 안내·사건·레벨·외부 상태 변환 |
| `diagnostics/fault` | 원인 연결·오류 분류 |
| `diagnostics.Log` | 제품 사건 기록. 내부 slog 구현 비공개 |
| `diagnostics/logfile` | private 파일·회전·보관 |
| `cmd/meca` | 배포 종류별 명령 검사·Bootstrap·유지보수 전 출력 구성 |

- 합쳐진 오류는 저장 무결성·완료 저장·용량·권한 실패가 취소보다 우선.
- SQLite busy·read-only·full·corrupt·I/O도 공통 분류. HTTP·WebSocket·RPC·로그에 같은 원인 사용.
- 미등록 내부 오류는 고정 공개 문구. 전송 실패와 접수 전/실행 중 취소를 구분.
- panic은 실행 소유 경계에서 내부 오류로 변환. 값은 로그·응답에서 제외.
- 실행 상태를 신뢰할 수 없으면 서버 새 접수 차단. 이미 시작했을 효과는 자동 재실행하지 않음.
- 중앙 선언을 우회한 오류·로거·임의 진단 필드는 개발 검사에서 거부.

## 수명과 보관

| 자원 | 한도·처리 |
| --- | --- |
| writer | 프로세스당 하나 |
| 출력 큐 | 256건·건당 4KiB, WARN/ERROR 슬롯 분리 |
| 반복 경고 | 64개 키·1초 창, 필드 인코딩 전 집계 |
| 배출 순서 | 높은 레벨 8건 뒤 대기 중 낮은 레벨 처리 |
| 집계 보고 | 생략·집계가 있으면 1분 주기·종료 시 `diagnostics_summary` |
| TUI 회전 | 프로세스별 private 디렉터리, 파일당 4MiB·3개 |
| 과거 실행 보관 | 시작 시 종료된 디렉터리 8개 유지 |

- 느린 출력은 실행 경로를 막지 않음. 포화 시 생략·`dropped` 집계.
- 출력 장애는 health로 전달. 파일 장애·reporter 누락은 준비된 stderr에 고정 사건을 한 번 시도; 실패한 stderr 재호출 없음.
- 종료 시 큐 배출·writer 합류. 2초 초과 시 소유 출력 interrupt 후 합류, 실패는 종료 결과에 반영.
- stderr는 상속 파일 속성을 유지하고 MECA 소유 비차단 파이프로 전송.
- 첫 쓰기에 전용 중계 프로세스 시작. TUI 파일 로그·쓰기 없는 실행에서는 미시작.
- 중계 프로세스에는 스트림·부모 ID만 전달. 종료 시 최대 2초 배출 후 필요하면 종료·합류. 부모 비정상 종료도 감지.
- 커스텀 Writer는 자체 종료 또는 Interrupt로 쓰기를 해제해야 함. 불확실한 부분 쓰기는 재생하지 않음.
- 로그 파일 순서는 경고 우선 배출로 달라질 수 있어 시각·작업 ID로 연결. 작업 이벤트 순서는 유지.
- 과거 디렉터리 정리는 MECA 파일만 있는 종료된 실행에 적용. 알 수 없는 파일·활성 실행은 보존하고 여유 공간 검사.
- 로그는 진단용이며 영속 실행 결과·접수 중복 방지 기록과 별도. 로그 실패로 작업을 재실행하지 않음.

[큐·집계·writer 구현](optimization-strategies.md#운영-로그)
