# 스킬

[문서 목록](README.md) · [기본 스킬](builtin-skills.md) · [서버 API](server.md)

스킬은 에이전트가 읽고 적용하는 `SKILL.md` 작업 지침이다. tui·server·full에서 같은 탐색·읽기·승인 정책을 사용한다. 서버 클라이언트는 `listSkills`·`suggestSkills`·`getSkill`·`readSkillFile`을 사용하고, 명시적 호출은 `start.text`에 `#스킬명`으로 전달한다. [공통 명령](server.md#공통-명령)

## 빠른 사용

```text
!skills
#review 변경 사항을 검토해줘.
```

`!skills`로 탐색하고 `#스킬명`으로 요청에 지정한다. `review`는 아래 예시의 사용자 스킬이다. [배포 기본 스킬](builtin-skills.md)

## 탐색 위치

| 우선순위 | 경로 |
| --- | --- |
| 1 | `<project_root>/.agents/skills/<name>/SKILL.md` |
| 2 | `~/.meca/skills/<name>/SKILL.md` |
| 3 | `~/.agents/skills/<name>/SKILL.md` |

- 기준: 세션의 고정된 `project_root`. 셸 `cd`와 독립.
- 탐색: 각 루트의 직접 하위 스킬 디렉터리.
- 중복 제거: 같은 실제 디렉터리를 가리키는 링크. 내용이 같아도 다른 디렉터리는 별도 스킬.

## 스킬 추가하기

1. 위 경로 중 용도에 맞는 위치에 `<name>/` 폴더 생성.
2. `SKILL.md`에 사용 상황·지침 작성. 긴 자료는 참고 파일로 나누고 상대 링크 연결.
3. `!skills`에서 목록·진단·본문 확인 후 실제 요청에 사용.

```sh
mkdir -p .agents/skills/review
```

### 파일 형식

```text
.agents/skills/review/
  SKILL.md
  references/checklist.md
  scripts/check.sh
  assets/example.png
```

```markdown
---
name: review
description: 변경한 코드의 정확성과 실패 경로를 검토할 때 사용한다.
---
변경 목적과 호출자를 확인한 뒤 references/checklist.md를 읽는다.
관찰한 결과와 확인하지 못한 부분을 구분해 보고한다.
```

| 필드·정책 | 조건 |
| --- | --- |
| `name` | 실제 디렉터리 이름과 동일, 1~64자 소문자 영숫자·하이픈. 처음·마지막·연속 하이픈 금지 |
| `description` | 비어 있지 않은 문자열, 최대 1024자 |
| `compatibility` | 선택 문자열, 최대 500자. 목록·본문·API의 환경 요구사항과 revision에 반영 |
| `disable-model-invocation: true` | 자동 본문 로드 제한 |
| `agents/openai.yaml`의 `policy.allow_implicit_invocation: false` | 자동 본문 로드 제한 |

- 파일명은 `SKILL.md`, `name`·`description`은 필수 YAML frontmatter.
- 중복 키·잘못된 타입·과도한 중첩·alias·잘못된 UTF-8 거부.
- 잘못된 파일은 목록 진단에 표시하고 정상 스킬은 계속 조회.
- 자동 로드 제한 스킬도 사용자 명시 지정·미리보기 허용.
- `hooks`·`context`·`allowed-tools` 실행 확장은 warnings로 안내. 스킬이 승인·접근 권한을 확대하지 않음.

## 사용자 호출과 호스트 함수

- TUI: `!skills` 목록 → `Enter` 미리보기 → `PgUp/PgDn` 이동.
- `#` 자동완성: `Enter`·`Tab`으로 이름 삽입. WebUI `+`에서도 선택 가능.
- `#review`: 우선순위로 선택한 본문을 첫 모델 판단 전에 로드. 읽기 실패 시 작업 시작 전 오류.
- 출처 지정: `#project:review`, `#meca:review`, `#shared:review`. 숫자 이름은 출처 필수.
- 코드·인용·URL·이스케이프·이슈 번호 `#123`은 호출에서 제외.
- symlink의 설치 폴더명과 실제 이름이 달라도 목록의 `name`으로 호출. 이후 읽기는 반환한 `id` 사용.

아래 함수는 `codemode` 본문에서 객체 인자로 호출한다.

| 호스트 함수 | 역할 |
| --- | --- |
| `tools.list_skills` | 이름·설명·환경 요구사항·출처·manual_only·warnings 조회. cursor·limit으로 다음 페이지 읽기 |
| `tools.load_skill` | id 또는 스킬 디렉터리/SKILL.md path 중 하나로 본문 읽기 |
| `tools.read_skill_file` | id와 스킬 루트 기준 상대 path로 참고 자료 읽기. 첫 페이지의 revision과 next_offset을 다음 offset·revision으로 전달 |

```javascript
return await tools.list_skills({limit: 16});
```

목록에서 선택한 스킬은 다음 코드 호출에서 읽는다.

```javascript
await tools.load_skill({id: "meca:development"});
```

- 경로로 읽기: `tools.load_skill({path: "..."})`. 상대경로는 `project_root`, `~/`는 실행 계정 홈 기준.
- 본문·참고 텍스트·지원 이미지는 `needs_model` 경계로 전달. 확인 후 후속 코드 작성.
- 호출 간 변수 공유 없음. 다음 호출에 확인한 ID·경로를 명시.
- 이미 제공된 지침은 재사용. 지침 선택·적용은 현재 요청 범위 안에서 모델이 수행.
- 스크립트는 `tools.execute_command`로 실행. 읽기만으로 실행되지 않으며 필요한 Python·Node 환경은 별도 준비.

참고 파일의 상대 링크는 해당 문서의 디렉터리에서 해석한 뒤 스킬 루트 기준으로 전달한다. 예: `references/ui.md`의 `ui/layout-map.md` → `references/ui/layout-map.md`.

| 읽기 상태 | 처리 |
| --- | --- |
| 목록 첫 페이지 | 새 메타데이터 스냅샷 생성 |
| 후속 목록 페이지 | 읽기 범위·마스킹 revision에 묶인 cursor 사용 |
| cursor 만료·회수 | 빈 cursor로 재시작. `!skills`는 한 번 자동 재조회 |
| 본문·참고 파일 | 현재 파일·접근 정책 재확인 |
| 경로 기반 ID 회수 | 원래 경로로 `load_skill` 재등록 |
| manual-only 참고 파일 | 명시적으로 지정한 해당 요청에서 허용 |
| 비전 미지원·기타 바이너리·서버 참고 파일 조회 | 메타데이터만 반환 |

텍스트 페이지 읽기:

1. `offset: 0`, revision 없이 첫 페이지 요청.
2. `next_offset > 0`이면 같은 ID·path에 그 offset과 **참고 파일 결과의 revision** 전달.
3. `next_offset`이 0 또는 없으면 종료.
4. 파일 정체성·크기·수정/변경 시각·마스킹 revision 변경 시 첫 페이지부터 재시작.

`load_skill`의 문서 revision과 참고 파일 revision은 별개다. revision은 API가 생성하며 스킬 파일에 작성하지 않는다.

[Code Mode](codemode.md) · [도구 스키마](tools.md#코어-등록과-실행) · [페이지 구현](optimization-strategies.md#스킬-목록과-참고-파일)

## 문맥과 기록

- 본문은 메시지·도구 결과·이벤트 기록에 보존.
- 현재 요청에서 읽은 지침은 압축 후에도 유지. 원래 결과가 문맥에 남아 있으면 사본 추가 없음.
- 스킬 ID별 최신 읽기 한 건 유지. 같은 ID·revision은 재사용, 새 revision은 교체.
- 참고 텍스트는 파일·revision·offset별 보존. 파일 revision 변경 시 이전 페이지 제거.
- 보존 예산 초과 자동 읽기는 도구 실패. 감사 원본 이력은 별도 보존.
- 새 요청에 별도 지침 상태 자동 이월 없음.
- 팀의 명시 스킬은 같은 읽기 결과 공유. 자동 선택은 참여자별 수행.
- 파일 변경은 이미 읽은 결과에 영향 없음. 재조회 시 반영.
- 공개 읽기 기록: ID·이름·출처·버전. 사용자 API `getSkill`, 모델 `tools.load_skill`로 현재 본문 조회.
- 스킬 참고 디렉터리 전체는 대화 기록의 백업 대상이 아님.

## 한도와 보안

| 대상 | 한도 |
| --- | --- |
| frontmatter·선택적 호출 정책 파일 | 각각 64KiB |
| SKILL.md 전체 | 256KiB |
| 목록 페이지 | 32건·약 16KiB, 진단은 제한된 크기로 제공 |
| 탐색 | 전체 루트 합계 4096개 디렉터리 항목·메타데이터 예산 8MiB |
| 참고 텍스트 페이지 | 64KiB. 원문 바이트 기준 next_offset 사용 |
| 경로 기반 등록 | reader당 128개·경로 합계 512KiB |
| 목록 스냅샷 보관 | Reader당 최대 8건·합계 8MiB, 커서 64바이트·2분 유효 |
| 현재 요청의 지침·참고 텍스트 보존 | 합계 8MiB |

- 실제 모델 문맥 예산도 적용. 초과는 오류.
- 페이지 경계에 걸친 인증정보도 마스킹.
- 스킬 디렉터리 링크 공유 허용. 참고 파일은 검증된 실제 루트 안에서만 읽기.
- 보호 경로 우회·특수 파일·루트 밖 참조 거부.
- 개인 상태 접근 허용은 스킬 조회에 한정.
- 개인 스킬은 필요 시 별도 백업. [실행 경계](execution-boundary.md) · [삭제 범위](cli.md#삭제)
