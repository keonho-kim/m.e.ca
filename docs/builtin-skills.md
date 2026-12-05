# 기본 스킬 안내

[문서 목록](README.md) · [스킬 사용과 형식](skills.md)

tui·server·full은 같은 기본 스킬을 `~/.meca/skills/`에 제공한다. `meca develop` 검색도 세 종류에서 사용할 수 있다. TUI·WebUI·API는 [스킬 계약](skills.md)에 따라 같은 파일을 탐색하고 읽는다.

| 호출 | 용도 | 배포 원본 |
| --- | --- | --- |
| `#development` | 개발 방향·설계 패턴·알고리즘·자료구조·최적화와 앱·UI·백엔드 구현 및 검증 | [SKILL.md](../internal/config/bootstrap/defaults/development/SKILL.md) |
| `#create-skill` | 스킬 작성·수정과 참고 자료 구성 | [SKILL.md](../internal/config/bootstrap/defaults/create-skill/SKILL.md) |

## 배포와 초기화

| 시점 | 처리 |
| --- | --- |
| 일반 시작 | 누락된 배포 파일만 생성 |
| 설치·업그레이드 | 배포 본문·참고 자료·스크립트·에셋 갱신. 직접 수정한 배포 파일도 교체 |
| 내용·권한 동일 | 쓰기 생략 |

- 배포 목록 밖의 개인 스킬·추가 자료 보존.
- 디렉터리 `0700`, 생성·갱신 파일 `0600`.
- 실제 디렉터리만 관리. 대상이 symlink·비정규 파일이면 오류.
- 파일별 원자적 교체.
- [초기화](../internal/config/bootstrap/skills.go) · [갱신](../internal/config/bootstrap/refresh_skills.go)

## 개발 방향과 참고 자료

`#development`는 설계·구현·검증에 필요한 공학적 판단을 안내한다. 설명·비교·사용자 직접 작업의 가이드·구현 수행 중 어떤 도움을 줄지는 요청 범위에 따른다. 싱글·팀이 같은 본문을 사용한다.

| 설계할 내용 | 담당 자료 |
| --- | --- |
| 책임 분리, 생성·구조·행동 패턴, 상태와 자원 소유권 | [설계 패턴](../internal/config/bootstrap/defaults/development/references/patterns.md) |
| DP·그래프·범위 질의·문자열 처리, 자료구조 선택, 측정과 최적화 | [알고리즘과 최적화](../internal/config/bootstrap/defaults/development/references/algorithms.md) |
| 앱별 사용자 흐름·레코드·권한·수락 조건 | [애플리케이션 흐름](../internal/config/bootstrap/defaults/development/references/applications.md) |
| 화면·컴포넌트·상호작용·접근성·모션과 브라우저 검증 | [UI 설계](../internal/config/bootstrap/defaults/development/references/ui.md) |
| DB·트랜잭션·API·진단·보안·검색·성능·복구 | [백엔드 설계](../internal/config/bootstrap/defaults/development/references/backend.md) |
| 팀의 도메인 경계·Spec 합의·통합 검증 | [팀 개발](../internal/config/bootstrap/defaults/development/references/team-workflow.md) |
| 요구 환경·기능·운영·수명·전달 경로의 검증 | [검증과 운영 가능성](../internal/config/bootstrap/defaults/development/references/serviceability.md) |

- 앱: 메신저·게시판·오프라인 기록·AI 작업·예약 등의 흐름, 레코드·권한·수락 조건.
- UI: 컴포넌트·레이아웃·시각 체계·모션·접근성·로컬 예제.
- 백엔드: 트랜잭션 명령·조회 모델·워크플로·장애·동시성 검증.
- 알고리즘: ID 조회·스냅샷 갱신·만료 작업·구간 집계·대용량 정렬·의존 실행·자원 배정·예산 선택·가변 높이 목록·증분 파싱.
- 각 자료는 적용 상황·구성·상태 소유권·갱신·비용·검증을 연결. 공통 개발 절차와 TDD는 스킬 본문에 포함.

[알고리즘 사례 선택](../internal/config/bootstrap/defaults/development/references/algorithms.md#start-from-the-observed-work)

## 시스템 지침과 읽기

- 시스템 지침은 사용자 요청에 필요한 전문 지식을 선택하도록 안내.
- 본문: `tools.load_skill({id: "meca:development"})`.
- 참고 자료: 반환된 같은 ID와 스킬 루트 기준 경로로 `tools.read_skill_file` 호출.
- 명시한 `#development`는 첫 모델 판단 전에 로드. 이미 받은 지침 재사용.
- 지침 확인 후 후속 작업 결정. 스킬 읽기는 사용자 요청 범위를 확대하지 않음.
- 검색: `meca develop` 또는 에이전트의 `tools.execute_command`. 찾은 경로를 같은 스킬 ID로 읽기.

[문맥·읽기 계약](skills.md#사용자-호출과-호스트-함수) · [검색 명령](cli.md#개발-자료-검색)

## 스킬 작성

`#create-skill 프로젝트 코드 리뷰용 스킬을 만들어줘`처럼 스킬 작성·수정 요청에 사용한다.

- Agent Skills 형식의 지침·예시·참고 자료 구성과 검증 안내.
- 경로 미지정 시 프로젝트 `.agents/skills/`에 작성.
- [배포 지침](../internal/config/bootstrap/defaults/create-skill/SKILL.md) · [파일 형식](skills.md#파일-형식)

## 배포 자료

- 탐색: 본문 → 분야 가이드 → 관련 지도 → 선택 자료, 최대 네 층.
- 같은 요청에서는 읽은 자료 재사용.
- 작성 한도: 설명 Markdown 파일별 8KiB, 코드·미디어 1MiB 이하(권장 512KiB 이하).
- 참고 파일의 실행 중 읽기 한도는 [스킬 API 한도](skills.md#한도와-보안) 적용.
- 로컬 예제·진단 스크립트·라이선스 고지 포함.
- [브라우저 검증 자료](../internal/config/bootstrap/defaults/development/references/ui/browser-tools.md) · [출처·고지](../internal/config/bootstrap/defaults/development/NOTICE.md)
