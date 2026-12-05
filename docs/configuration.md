# 설정과 대화 보존

[문서 목록](README.md) · [모델 연결](model-connections.md) · [서버 API](server.md)

**설정·대화·스킬·모델 인증정보는 `~/.meca`에 저장하며 tui·server·full이 공유한다.** 서버 전용 파일은 해당 기능을 사용할 때 생성한다.

| 경로 (`~/.meca` 기준) | 내용 |
| --- | --- |
| `config.toml` | 언어·승인 모드·기본 모델·역할별 추론·실행/압축 예산·TUI 설정 |
| `prompts/single/`, `prompts/team/` | 실행 프로필별 지침 |
| `sessions/` | 프로젝트별 사용자 대화와 팀 개인 DB |
| `credentials.db` | 암호화한 모델 API Key |
| `credential-keys/keys.db` | 버전별 암호화 키 |
| `server.token` | 기본 서버 인증 토큰. 별도 경로는 `--token-file` |
| `server-requests/<project-scope>/requests.db` | native 작업 접수 digest·세션·종료 상태 |
| `logs/` | 진단 로그. 레벨은 `MECA_LOG_LEVEL` |
| `skills/<name>/SKILL.md` | 개인 스킬 |

- 설정 저장은 최신 파일에서 선택한 항목만 수정한다.
- 서버의 listen·protocol·TLS·Host·Origin은 [시작 옵션](server.md#기동)으로 전달한다.
- server도 같은 설정 파일을 사용한다. TUI의 `[ui]` 설정은 보존되지만 서버 화면에는 적용되지 않는다. API의 `setModel`·`setSettings`로 모델·승인·언어·대화의 팀 선택을 변경한다.
- [로그](diagnostics.md) · [스킬 탐색](skills.md) · [기본 스킬 배포](builtin-skills.md#배포와-초기화)

## 화면 언어

- `language`: `"auto"`(기본), `"ko"`, `"en"`. 그 외 값은 오류.
- `ko`·`en`: 시스템 로캘보다 우선.
- TUI `!language`에서 저장: 현재 TUI와 이후 대화 선택 화면에 적용. 서버·WebUI는 `setSettings.language`로 저장하며 이후 API 상태에도 반영한다.
- 파일 직접 수정: 재시작 후 적용.
- 모델 응답 언어: 사용자 요청을 따름.

[자동 선택 기준과 조작](usage.md#화면-언어)

## TUI 추론 표시

```toml
[ui]
auto_collapse_thinking = false
```

- 완료된 추론의 자동 접기 설정. 기본값 `false`.
- `Ctrl+G`로 전환하고 이 필드만 전역 설정에 저장.
- 새 대화·복원·재시작에서 저장값 사용. Thinking 생성과 원문 저장은 별도.
- [표시와 단축키](usage.md#thinking)

## 모델 연결 재사용

- 세션 선택이 전역 기본값보다 우선한다.
- 전역 `[model]`: `provider`, `endpoint`, `name`(서빙 ID), `credential_ref`, 선택적 `thinking`·`reasoning_effort`.
- API Key 본문은 `credentials.db`에만 암호화해 저장한다.
- TUI `!model`: 현재 대화 또는 모든 대화의 기본값으로 저장.
- WebUI 설정 → 모델: 전역 기본값 저장. 개별 선택이 없는 대화의 다음 요청부터 적용.
- 연결 복원: 모델 식별·기능·추론 강도를 서버 정보로 재확인. Thinking 생략 시 서버 기본값 사용.

| 모델 저장 결과 | 연결 처리 |
| --- | --- |
| 저장 완료 확인 | 취소 요청이 있어도 저장된 연결 적용 |
| 저장 거부 확인 | 기존 연결 유지 |
| 저장 여부 확인 불가 | 현재 연결 해제 후 재연결 요구 |
| 세션 저장 성공·전역 기본값 저장 실패 | 세션 연결 유지, 전역 저장 오류 표시 |

[모델 연결](model-connections.md)

### API Key 암호화와 복구

- 암호화: `credentials.db`에 AES-256-GCM 적용.
- 키 보관: `credential-keys/keys.db`의 버전별 레코드. 4096바이트 페이지, 최대 16MiB.
- 설치 검사: 실제 저장 어댑터의 원자적 생성·저장·조회·권한 검증.
- 지원 환경: macOS·Linux·WSL·SSH·컨테이너에서 같은 로컬 저장 방식.
- 권한: `~/.meca`·키 디렉터리 `0700`, 두 DB `0600`, 실행 계정 소유.
- 접근 범위: 키 DB에는 복호화 키 원문이 있으므로 상태 디렉터리 전체에 접근할 수 있는 사용자·프로세스는 API Key 복호화 가능.

**백업은 MECA 종료 후 두 DB를 함께 복사한다.** `~/.meca` 전체 백업은 다른 장치에서도 복원할 수 있다.

| 상황 | 처리 |
| --- | --- |
| 백업 복원 | 두 DB·권한·소유권 복원 |
| 암호화 키 교체 | 이전 키 레코드 보존; 과거 백업 복호화에 사용 |
| 필요한 키와 백업 모두 분실 | API Key 재입력 |
| 권한·소유권 오류 | 오류에 표시된 디렉터리·DB 확인 |
| 저장 실패 | 디스크 공간·권한·파일시스템 지원 확인 |
| 키 DB 쓰기 중 프로세스 종료 | 다음 접근에서 SQLite 저널 복구 |

`meca uninstall`은 API Key와 암호화 키를 포함한 로컬 데이터를 제거한다. [삭제·마운트 오류 복구](cli.md#삭제)

## 메인 에이전트와 보조 역할의 추론 설정

역할별 설정은 `[agent]`·`[compaction]`·`[diagnostics]`에 둔다. 누락된 필드는 기본값을 사용하고, 직접 수정한 값은 재시작 후 적용한다.

```toml
language = "auto"
permission = "default"
context_length = 262144
# thinking = true 또는 false: 전역 Thinking 기본값. 생략 시 서버 기본값.

[agent]
thinking = "inherit"
temperature = 1.0
max_output_tokens = 0

[compaction]
thinking = "off_if_supported"
temperature = 0.2
max_output_tokens = 0
keep_recent_tokens = 20000
max_summary_bytes = 16777216
max_input_bytes = 16777216

[diagnostics]
thinking = "inherit"
temperature = 0.2
max_output_tokens = 12800
```

| 역할 | 용도 | temperature | 기본 출력 상한 |
| --- | --- | ---: | ---: |
| agent | 도구 실행·대화·최종 응답 | 1.0 | 유효 컨텍스트 창의 75% |
| compaction | 대화 요약 | 0.2 | 유효 컨텍스트 창의 7% |
| diagnostics | 연결·Thinking·effort 진단 | 0.2 | 12800토큰 |

- `temperature`: 유한한 0~2. 지원 Provider에는 명시한 `0`도 전송.
- 전송 필드: Ollama `options.temperature`, 호환 Chat·LM Studio Responses `temperature`, Gemini `generationConfig.temperature`.
- OpenAI·Claude: temperature를 보내지 않고 공급자 기본값 사용.
- `max_output_tokens`: 0~1073741824. 양수는 수동 상한. `0`은 compaction 7%, agent·diagnostics 75%를 내림한 값.
- 실제 출력에는 Provider 상한과 남은 컨텍스트 공간도 적용. 한도 초과는 오류로 보고.
- agent: 사용자 Thinking·effort 계승.
- compaction: OFF 규약이 확인된 연결은 Thinking을 끄고, 그 외에는 사용자 선택 유지.
- 진단: `!model`의 연결 진단 또는 `meca --diagnose`에서 실제 ON/OFF·effort 비교.

**생성 전 컨텍스트 용량 거절은 한 번 복구한다.** HTTP 400·422의 요청 토큰 예산 거절 또는 컨텍스트 초과 코드가 대상이다.

1. 해당 모델 결정을 중단하고 이전 이력을 압축한다.
2. 확인된 출력 예약량에 맞춰 최근 원문 보존량을 줄인다.
3. 요약과 최근 대화로 문맥을 다시 구성하고 원래 출력 설정으로 재개한다.
4. 연속 거절 또는 압축 가능한 이력 부재는 오류로 보고한다.

## 자동 승인과 실행 예산

| `permission` | 동작 |
| --- | --- |
| `"default"` | 기본값. 승인 대상 호출을 사용자에게 확인 |
| `"all_mighty"` | 외부 전송을 포함한 승인 대상 자동 승인 |

- TUI `!permission`·WebUI 설정·API `setSettings.permission`의 저장값은 이후 요청·새 대화·복원·비대화형 실행에 적용.
- 실행 중 요청은 시작 시 선택한 모드 유지. 기록에 사용자·자동 승인 출처 포함.
- 셸과 자식 프로그램은 호스트 사용자 권한으로 실행.
- 두 모드 모두 보호 경로·자격 증명·인자·파일 버전 검사 유지.
- [승인과 외부 전송](execution-boundary.md)

```toml
[loop]
max_model_calls = 1024
max_seconds = 14400
max_model_seconds = 600
max_context_bytes = 268435456
max_argument_bytes = 268435456
```

| 항목 | 적용 범위 |
| --- | --- |
| `max_model_calls` | 재시도·압축을 포함한 요청의 모델 호출 예산 |
| `max_seconds` | 전체 작업 시간. 도구에는 마감 시각 적용, 모델·압축 응답은 다음 작업 경계에서 확인 |
| `max_model_seconds` | 모델·압축 호출의 연속 무수신 대기 시간. 데이터 수신마다 초기화 |
| 도구 호출 수 | 실행 기록에 집계, 별도 횟수 상한 없음 |
| 팀 요청 | 참여자들이 모델 호출 수·마감 시각 공유 |

완료·예산 소진·오류·해결 불가 시 실제 수행 결과와 종료 이유를 기록한다. 미완료 작업은 장애와 필요한 사용자 입력을 답변에 포함한다.

## 프롬프트와 Compaction

```text
~/.meca/prompts/
  single/
    system.md
    compaction.md
  team/
    system.md
    compaction.md
```

- `system.md`: 사용자 의도·범위에 따른 응답·행동·완료 기준.
- `compaction.md`: 의도·합의·실제 결과·답변을 기다리는 결정 보존.
- 프로젝트 지침: 프로젝트 루트 `AGENTS.md`.
- 개발 지침: `~/.meca/skills/development/SKILL.md`와 참고 자료. 싱글·팀 공용.
- 협업 지침: 팀 시스템 프롬프트.
- 도구 명세: 카탈로그에서 생성한 [Code Mode 명세](codemode.md#코드와-도구-계약).

| 갱신 시점 | 파일 처리 |
| --- | --- |
| 일반 시작 | 누락된 배포 파일만 생성 |
| 다음 요청 | 수정된 프롬프트 다시 읽기 |
| `install`·`upgrade` | 사용자 수정 여부와 관계없이 배포 기본 프롬프트·스킬 파일 갱신 |

유지할 개인 지침은 프로젝트 `AGENTS.md` 또는 별도 스킬에 둔다. [기본 스킬 배포](builtin-skills.md#배포와-초기화)

완료된 도구 결과의 JSON 공백·이스케이프를 정리하는 [모델용 무손실 표현](model-connections.md#모델용-무손실-표현)은 아래 요약 압축과 별도다. 지원 조건에 따라 자동 적용하며 별도 설정 키는 없다. 모델의 로드 context와 출력 상한은 해당 모델 연결·추론 설정을 따른다.

**자동 압축은 다음 모델 호출의 입력이 유효 컨텍스트 창의 75%에 도달하면 실행한다.** 262144토큰 창의 발동선은 196608토큰이다.

- 현재 vLLM 텍스트 요청의 토큰 수를 확인할 수 있으면 해당 값과 서버 컨텍스트 창 사용.
- 확인할 수 없으면 마지막 사용량 또는 추정값에 이후 추가 문맥 추정치를 합산.
- 요약 저장 후 요약·경계 이후 원문으로 문맥 재구성.
- `keep_recent_tokens`: 최근 원문 보존량. `max_input_bytes`·`max_summary_bytes`: 압축 입력·요약의 바이트 예산.
- 생성 중 출력은 해당 호출에 배정된 출력 예산 사용.

**`!compact`는 유휴 대화를 수동 압축한다.** 자동 발동선·최근 원문 보존 예산 없이 요약 가능한 이력을 현재 모델로 압축한다.

- 다음 요청부터 저장한 요약 사용. 새 이력이 없으면 모델 호출 전 안내.
- 아직 모델이 읽지 않은 이미지·브라우저 관찰과 관련 도구 호출은 원문 보존.
- 팀 모드에서는 선택한 대화를 압축하고 팀원은 각자 문맥 관리.
- 최신 요청·실제 결과·도구 호출/결과 관계와 원본 DB 보존.
- 필수 내용이 예산을 넘거나 압축에 실패하면 원본 유지 후 오류 반환.
- 브라우저 관찰·웹 문서는 [최신 커서에서 이어 읽기](tools.md#관찰-결과와-이어-읽기).

## 세션 저장과 복원

- 사용자 대화: `sessions/<project-key>/<session-id>.db`.
- 팀 개인 기록: 같은 프로젝트의 `.team/<사용자 세션 ID>/`.
- 저장 내용: 대화·Thinking·도구 결과·사용량·재개 상태. 큰 원문은 압축·참조 저장.
- 백업: MECA 종료 후 팀 기록을 포함한 관련 세션 폴더 전체 복사. [자격 증명 백업](#api-key-암호화와-복구)은 두 DB를 함께 보존.
- 삭제: 해당 대화와 소유한 팀 기록 제거. 프로젝트 작업 파일 유지.
- 재개: 저장 상태와 실제 부분 효과 확인. 부작용 자동 재실행 금지.
- 지원하지 않는 저장 형식: 원본을 보존하고 열기 거절.

## 본문 한도

TOML은 정의된 키·타입·범위만 허용한다. 아래 값은 바이트 수용 상한이며, 모델 토큰 예산·화면 발췌·사전 메모리 할당량과는 별도다.

| 대상 | 상한 |
| --- | ---: |
| 프로젝트 지침·프롬프트·압축 입력·요약 | 각각 16MiB |
| 모델 응답·실행 문맥·인자 | 기본 256MiB |
| 중첩 JSON 저장 이벤트 | 512MiB |
| 서버 native 제어 / 입력 텍스트 | 17MiB / 16MiB |
| 이미지 한 장 | 64MiB·64M픽셀 |

- 모델 응답은 답변·Thinking·native 상태·완료 호출을 합산해 추가 전에 검사.
- OpenAI·Claude·Gemini 프레임과 continuation에도 256MiB 적용.
- 이미지 Base64만으로 요청 상한을 넘으면 변환 전에 거부.
- 경로·ID·열거값·배열 개수는 별도 제한.
- [서버 한도](server.md#이벤트재접속수명) · [이미지 입력](images.md)

## 이미지 입력 상태

연결·재연결 시 메타데이터 또는 작은 이미지 요청으로 비전 지원을 확인하고 근거를 세션 모델 선택에 저장한다. [상태·형식·한도](images.md)
