# 기능별 최적화

[문서 목록](README.md) · [개발·측정](development.md#성능과-장시간-수명)

문맥·저장·표시 예산을 분리하고 변경되지 않은 결과를 재사용한다. 원문은 보존하며 파생 결과는 소유 작업·화면·캐시의 수명에 맞춰 해제한다.

## 모델 문맥과 Provider

- 선택 복원: SQLite에서 필드 크기를 확인한 뒤 요청 예산 안의 본문만 복원. 비전 미지원이면 이미지 본문 대신 안내 사용. [복원](../internal/storage/sqlite/context.go) · [예약](../internal/agent/run/context_memory.go)
- 압축: 최근 native 호출/결과·미열람 관찰 보존, 요약을 새 revision으로 확정. [컨트롤러](../internal/agent/compact/controller.go)
- 문맥 투영: 같은 실행의 변화 없는 메시지 재사용. 모델·마스킹·호출/결과 관계 변경 시 해당 구간 재구성. [투영](../internal/agent/context/projection.go)
- 인코딩: 변경 없는 앞부분을 제한된 캐시에 보관. 미열람 브라우저 관찰 앞에서 재사용 종료, 실행 종료 시 해제. [원문 인코딩](../internal/provider/protocol/source_history.go)
- 도구 명세: 같은 호스트 함수 집합의 Code Mode 정의·직렬화 스키마 공유. vLLM 토큰화·Claude 문맥 식별에도 같은 바이트 사용. [카탈로그](../internal/tools/codemode/catalog.go) · [스키마](../internal/provider/protocol/tool_snapshot.go)
- 로컬 인자: 같은 카탈로그의 파싱 결과를 검증·계획·준비에 공유. [인자 캐시](../internal/tools/local/argument_cache.go)
- vLLM 토큰화: 제한된 응답 스트림에서 입력 수·창 크기만 추출, 토큰 ID 배열 건너뛰기. [응답 읽기](../internal/provider/httpclient/context.go)
- 압축 자료: 마스킹·발췌한 레코드를 직렬화 전에 마지막 선택과 비교. 원래 순서·사용자 지시 유지. [원본 선택](../internal/agent/compact/source.go)

### 모델용 무손실 표현

완료된 Code Mode 결과의 JSON 공백·선택적 문자열 이스케이프를 정리한다. 객체·배열·값·자료형·순서·숫자 표기를 유지하고, 렌더링한 결과를 독립 JSON 토큰 비교로 확인한다. 문자열 내부의 빈 줄·들여쓰기·개행과 리터럴 이스케이프는 보존한다.

| 항목 | 처리 |
| --- | --- |
| 범위 | native 호출과 짝을 이룬 완료된 `codemode` 결과. 마스킹 후 모델용 본문에 적용 |
| 선택 | 지원 모델에서 후보 본문이 원문보다 32토큰 이상 작을 때 채택. [모델·적용 조건](model-connections.md#모델용-무손실-표현) |
| 변환 한도 | 본문 1KiB~1MiB, 깊이 32, 값 32,768개 |
| 임시 공간 | 본문 크기 × 32 + 64KiB를 공용 context 예산에 예약하고 호출 종료에 반환 |
| 토큰 비교 | 설정한 origin·자격 증명 사용, 2초 한도, 두 RPC 전송 후 호출 ID로 응답 구분 |
| 실패 | 원문 사용. 첫 측정 실패 이후 같은 실행의 후속 변환·측정 생략 |
| 보존 | 저장 원문·JavaScript 계산·승인 대상 유지. 출력 캡처·자동 전달 발췌는 별도 |

전체 트리 없이 표준 `jsontext` 토큰을 순서대로 읽고 쓴다. 중복 이름은 입력 디코더에서 검사한다. 이미 간결하고 선택적 이스케이프가 없는 본문은 할당·예약·토큰 RPC를 건너뛴다.

선택기는 한 실행이 소유하며 원문·후보를 별도 캐시로 보관하지 않는다. 채택한 표현은 문맥 투영에서 재사용하고 모델·원문·마스킹 변경 시 재구성한다. 대화 재개·요약 후에는 저장 원문을 사용한다. 논리 예약·누적 할당·잔류 힙·RSS는 구분해 측정한다.

[변환·비교](../internal/agent/context/representation/) · [선택기](../internal/agent/context/representation/selector.go) · [실행 조립](../internal/agent/run/context_representation.go) · [토큰 측정](../internal/provider/httpclient/text_tokens.go) · [진단](diagnostics.md#운영-로그) · [검증](development.md#모델-입력-표현-검증)

## 대화 저장과 SQLite

- 인코딩은 준비 버퍼 안에서 쓰기 트랜잭션 전에 수행. [쓰기 준비](../internal/storage/sqlite/prepare.go)
- 큰 본문·공유 결과는 페이로드 참조 사용. 본문과 참조 기록을 같은 트랜잭션으로 확정. [본문 분리](../internal/storage/content/pack.go)
- 브라우저 모델용 문자열·화면 JSON은 같은 본문 공유. 복원 시 참조·길이·무결성 검사. [코덱](../internal/storage/sqlite/record_codec.go)
- 문맥·화면·원문은 필요한 필드만 읽고 메타데이터로 예산 먼저 확인. [이력 투영](../internal/storage/sqlite/timeline.go)
- 같은 이력 페이지의 반복 본문은 제한된 캐시로 공유하고 마지막 참조 뒤 해제. [페이지 복원](../internal/storage/sqlite/page_payloads.go)
- 단일 본문 메시지는 길이·해시·참조 위치 확인 후 직접 복원. [메시지 복원](../internal/storage/sqlite/context_record.go)
- Code Mode 반환 JSON의 payload codec 5는 같은 DB의 codec 0·1·2 원문 참조와 리터럴 조각 사용. 트랜잭션에서 참조 재확인, 복원 시 순환·중첩·다른 세션 참조 거부. 탐색은 8단계·128후보, 반복 원문은 마지막 사용까지 최대 2MiB 재사용. 전체 길이·해시·JSON 검증 후 반환.

## 팀 실행과 공용 기록

- 공용 대화·사용자 이미지는 방에 한 번 저장. 개인 DB는 원본 식별·검증 참조 보유. [본문 복원](../internal/storage/sqlite/team_context_page.go) · [이미지 복원](../internal/storage/sqlite/team_images.go)
- 같은 페이지의 참조를 묶어 읽고 출처·무결성 검사. 개인 문맥·승인 상태는 참여자 실행에 보관.
- 독립 작업은 요청 예산 내 병렬 실행. 겹친 변경 범위는 예약·실행 직전 재확인. [경로 조율](../internal/tools/team/workspace/)
- 출력 복원·Provider 인코딩 캐시 예산은 팀 전체 공유. 실행 종료 시 예약 반환. [출력 예산](../internal/tools/local/process/projection.go) · [인코딩 캐시](../internal/commands/teamrequest/peer.go)
- 초대는 작업·첫 호출 예약 후 멤버십 잠금 밖에서 개인 세션 준비, 공용 순서에 맞춰 합류. [초대 수명](../internal/agent/team/invitation.go)
- 요약은 공유 현황·읽은 기록 재사용. UTF-8 256KiB 안에 팀원·업무·명령 우선 배치. [요약 예산](../internal/agent/team/overview_budget.go)
- 스냅샷·팀원별 요약은 필요한 시점에 한 번 생성하고 유휴 진입 시 회수. 공용 원문은 수신 예산으로 페이지를 정한 뒤 복원. [요약 투영](../internal/agent/team/context_projection.go) · [수신](../internal/agent/team/inbox.go)

## 셸과 파일 작업

- 반환 누락용 결과: 저장 확정 후 직렬 소유자가 JSON 512KiB 안에서 구성. 전체 결과 버퍼 생성 전 크기 확인, 초과분만 이스케이프 길이에 맞춰 발췌. 추가 DB 조회 없이 코드 종료 시 해제. [자동 전달](../internal/agent/run/code_fallback.go) · [결과 확정](../internal/agent/run/action_result.go)
- 명령 출력: 제한된 캡처·임시 디스크 사용, 실행 중 바뀐 구간만 읽기. 완료 원문은 같은 캡처로 저널에 확정. [캡처](../internal/tools/local/process/capture_file.go) · [완료 원문](../internal/tools/local/command_capture.go)
- 독립 도구: 저장 직후 Promise 반환. 후속 호출은 진행 작업과 충돌·승인·대상 재확인. [병렬 준비](../internal/tools/local/parallel.go)
- 디렉터리 감시: 활성 구독끼리 공유, 마지막 구독에서 해제. [감시 풀](../internal/fileview/watch_pool.go)
- 편집 변경 확인: 같은 감시 revision은 메타데이터만 조회, 변경 시 내용 revision 비교. 저장 시 원본 재검사. [변경 확인](../internal/fileview/editor_probe.go)

## 스킬 목록과 참고 파일

- 배포: 디렉터리 잠금·내장 경로 충돌 검사. 일반 시작은 누락 파일 공개, 디렉터리 동기화는 묶음 처리. [초기화](../internal/config/bootstrap/skills.go)
- 갱신: 배포 크기 안에서 비교하고 내용·권한이 다른 정규 파일만 원자적 교체. 배포 목록 밖 파일 유지. [갱신](../internal/config/bootstrap/refresh_skills.go) · [파일 공개](../internal/config/statefs/files.go)
- 목록·자동완성: 메타데이터 1초 재사용, 루트 변경·교체 시 재탐색. 스냅샷은 마스킹·수명·용량 기준 회수. [조회](../internal/skills/catalog.go) · [보관](../internal/skills/catalog_retention.go)
- 참고 파일: 검증한 같은 핸들로 형식·부분 읽기, UTF-8 경계 정렬. 이미지 처리 때만 디코딩 슬롯 사용. [부분 읽기](../internal/skills/resources.go)
- 지침 문맥: 현재 실행이 보존. 원래 결과가 있으면 재삽입 생략, 압축 후 필요한 지침만 연결. [문맥](../internal/agent/context/skill_reads.go)

## 브라우저 관찰과 세션

- 스냅샷 재사용: 도우미의 변경 없음, 기준 revision·조건·주소·마스킹이 모두 일치하면 기존 ID·커서 반환. 변경분만 받았거나 기준 불일치면 전체 조회. [관찰](../internal/tools/browser/inspect.go)
- 텍스트·오류·스크린샷과 현재 주소를 한 호출로 조회.
- UTF-8 임시 블록·현재 커서는 세션 소유. 읽은 블록 회수, 완료된 판단의 관찰은 다음 문맥에서 열람 표시로 교체. [페이지](../internal/tools/browser/paging.go) · [문맥](../internal/agent/run/observation_pages.go)
- SQLite도 본문 복원 전에 같은 관찰 경계 적용. [저장 관찰](../internal/storage/sqlite/observation_context.go)
- 카탈로그 구성은 설치 표시·실행 경로만 확인. 세션 시작 시 도우미 무결성 검사. [가용성](../internal/tools/browser/runtime/availability.go) · [세션](../internal/tools/browser/session.go)
- 관리 Chrome은 다운로드·버전 선택 잠금 분리. 사용 중 버전은 세션 종료까지 보존. [관리형 버전](../internal/tools/browser/runtime/managed.go) · [사용 기록](../internal/tools/browser/runtime/chrome_use.go)

### 웹 문서 조회

- DNS 검증 IP를 같은 출처의 연결·리소스에 재사용. [HTTP 전송](../internal/tools/browser/webfetch/client.go)
- HTML은 임시 Chromium, DOM 파싱 한 번으로 Markdown 변환. 텍스트·Markdown·기존 커서는 직접 읽기. [Chromium 수명](../internal/tools/browser/chromium/process_unix.go) · [문서](../internal/tools/browser/webfetch/document.go)
- 문서 처리 후 연결·브라우저 반환. 응답·리소스·프로세스 예산 적용.
- 호출 묶음은 남은 모델 문맥으로 페이지 예산 배분. 미열람 블록과 전달 페이지의 수명 분리. [페이지 예산](../internal/agent/run/webfetch_budget.go)
- 브라우저와 같은 블록 저장·회수 구현 사용. [블록 수명](../internal/tools/observation/body.go) · [조회 계약](tools.md#웹-문서-조회)

## 이미지와 미리보기

- 헤더로 크기·형식 확인 후 디코딩 예산 확보. 원본은 불변 스냅샷 유지. [디코딩](../internal/media/imagefile/decode.go) · [예약](../internal/processmemory/)
- 지원 형식은 압축 바이트 직접 전달, 나머지는 대표 이미지 변환. [형식·한도](images.md#view_image)
- WebUI의 작은 첨부는 직렬 로컬 축소, 나머지는 제한된 서버 썸네일 사용. 원본은 모델 요청까지 보존. [브라우저 축소](../webui/src/shared/lib/image-preview/)
- 카드 제거 시 미리보기 URL 해제. 저장 썸네일은 접근·원본 상태 확인 후 조회하고 같은 원본의 동시 변환 병합. [썸네일 캐시](../internal/serverapi/thumbnail.go)

## 서버 이벤트와 원문 조회

- 작업·구독 수명 분리. 순서 있는 변경분·제한된 스냅샷 전송. [스트림 투영](../internal/commands/server/stream_projection.go)
- 동시 관찰자가 있는 동안 정제된 사건·JSON 공유. [이벤트 캐시](../internal/serverapi/event_cache.go)
- WebUI는 작업·파일 구독을 한 WebSocket에 결합, ACK 창으로 미확인 프레임 제한. 재접속 시 커서·스냅샷 복원. [관찰](../internal/serverapi/ui_observer.go)
- 원문은 권한·마스킹 확인 후 UTF-8 페이지 조회. 같은 세션·원본·revision은 재사용, 세션 종료 시 해제. [상세 캐시](../internal/serverapi/detail/cache.go) · [입장 예산](../internal/serverapi/admission/budget.go)

## TUI 입력과 표시

- 입력: grapheme 경계 기준점을 보관해 가까운 위치부터 탐색. 편집된 뒷부분만 무효화. [편집 경계](../internal/tui/input/boundaries.go)
- Markdown: 확정 블록 재사용·가변 끝부분 파싱. 문법·너비 변경 시 관련 배치 갱신. [증분 파서](../internal/tui/markdown/stream.go)
- 뷰포트: 희소 줄 위치로 표시 구간 탐색. 원문·탐색 인덱스와 표시 캐시 수명 분리. [인덱스](../internal/tui/viewport/markdown_index.go) · [공유 표시 예산](../internal/tui/viewport/cache_budget.go)
- 프레임: 높이 계산 결과를 한도 안에서 보관하고 표시 구간 선택 후 숨은 결과 회수. [측정 재사용](../internal/tui/viewport/prepared.go)
- 완료: 원문·표시 조건이 일치하면 파싱 결과를 이력으로 이전하고 작업용 상태 해제. [완료 인계](../internal/tui/viewport/completion.go)
- 추론 접기: 원문 높이 인덱스만 보존. 펼침·너비 변경 시 조건 재확인. 응답 여백은 표시 속성 사용. [접기](../internal/tui/viewport/folding.go)
- 키맵: 프레임당 한 번 정렬·측정해 높이·그리기에 공유. [키맵](../internal/tui/view/keymap.go)
- 입력 분류: 편집 revision 변경 시 갱신, 실제 제출은 재검증. 초안 복원도 새 revision 사용. [명령 분류](../internal/tui/session/input_command.go)
- 추론·본문 단계: 스냅샷 수신 시 판정. [스트림 상태](../internal/tui/session/chat_state.go)
- 팀 출력: 최신 텍스트 병합, 사용량·모델 상태 동시 갱신. 승인·퇴장·완료 순서 고정, 저장된 응답은 취소 뒤에도 전달. [이벤트 전달](../internal/tui/session/request_delivery.go)
- 화면 갱신: 사용량·모델 활동만 바뀌면 헤더, 본문·재시도·제어 변화는 해당 대화 영역 갱신. [이벤트 루프](../internal/tui/session/event_loop.go)

## WebUI 상태와 렌더링

- 상태: 서버 데이터는 TanStack Query, 초안·선택·실시간 표시는 Zustand. 비활성 조회는 개수·바이트 기준 회수. [캐시 정책](../webui/src/pages/workspace/api/cache-policy.ts)
- 이력 인계: 저장 이력의 완료 경계 확인 후 live 교체. [인계](../webui/src/pages/workspace/model/history-handoff.ts)
- 숨은 화면: 본문 갱신 중지, 승인·완료·예약 계속 처리. [표시 수명](../webui/src/pages/workspace/model/presentation.ts)
- 가상화: 보이는 대화·파일 구간만 렌더링, 포커스·드래그 행 보존. [대화](../webui/src/pages/workspace/ui/chat/use-history-viewport.ts) · [파일](../webui/src/pages/workspace/ui/files/directory-column.tsx)
- Markdown: 별도 표시 예산. 일반 문법은 확정 노드 재사용·끝부분 최종 파싱, 문법 확장은 전체 최종 파싱. 완료 후 증분 작업 캐시 해제. 다른 노드 형식은 요청한 API에서만 변환. [표시 예산](../webui/src/shared/ui/markdown/render-budget.ts) · [파서 패치](../webui/patches/README.md#streaming-markdown)
- 컴포저: 확인된 변경 범위의 UTF-8 차이 적용, IME·붙여넣기 등 불확실한 범위는 전체 검산. [입력 변경](../webui/src/pages/workspace/model/use-input-edit.ts)
- 코드 강조: 별도 예산의 CSS Highlight 사용. 편집·미리보기·닫기에서 이전 범위 해제, 예산 초과는 일반 텍스트 편집. [문법 강조](../webui/src/shared/ui/code-editor/syntax.ts) · [편집기](../webui/src/shared/ui/code-editor/index.tsx)

## 빌드와 정적 자산

- Vite·React Compiler: 초기 의존성과 지연 화면 분리. [빌드](../webui/vite.config.ts)
- 압축 자산: 같은 내용의 gzip 결과 검증·재사용. full 바이너리에서 사전 압축 자산 제공. [생성](../devtools/cmd/uiassets/compression.go) · [전송](../internal/webui/assets.go)
- HTTP 캐시: 해시 경로 장기 캐시, 진입 HTML·favicon·빌드 ID 재검증.
- 테마: Neutral 상속 스타일을 포함한 생성 MECA CSS만 로드.
- tui: 서버·WebUI 의존성 제외. server: TUI·비대화형 대화 CLI·데스크톱 UI·WebUI 자산·쿠키 인증 구현 제외. full: 세 실행 경로와 내장 자산 포함.
- 제외 경계는 UI 빌드 전후 `scripts/release/distributions.sh`로 검사. 소스 빌드에서 tui·server는 Bun·프론트 산출물 불필요. [빌드 경계](development.md#배포-종류와-빌드-경계) · [번들 예산](development.md#내장-webui)

## 운영 로그

- 제한된 큐·단일 writer, 경고 슬롯 분리.
- 반복 경고는 필드 인코딩 전 집계, 포화는 생략 수 보고.
- 종료 시 큐 배출·writer 회수. 작업 이벤트 순서는 실행 경로에서 유지.
- [로그 한도](diagnostics.md#수명과-보관) · [큐·집계](../internal/diagnostics/logger.go) · [writer](../internal/diagnostics/writer.go)
