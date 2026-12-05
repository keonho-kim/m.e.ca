# 문서

[프로젝트 소개·빠른 시작](../README.md)

## 배포 선택

- `tui`: TUI·비대화형 CLI. [TUI 조작](usage.md) · [CLI 명령](cli.md#지원-명령).
- `server`: API 전용. `meca [path] --server`로 시작. [서버 기동·인증](server.md#기동).
- `full`: TUI·CLI·API·내장 WebUI. [WebUI 접속](webui-design.md#사용-시작).
- 세 종류는 Provider·도구·팀·스킬·설정·저장 형식을 공유한다. [설치·종류 전환·배포 파일](releases.md).

## 사용

| 문서 | 내용 |
| --- | --- |
| [CLI](cli.md) | 배포 종류별 명령·실행·자동화·검색·설치·업데이트·삭제 |
| [TUI](usage.md) | 단축키·파일 참조·예약·추론 표시 |
| [WebUI](webui-design.md) | 접속·대화·편집·설정 |
| [모델 연결](model-connections.md) | Provider·Thinking·연결 진단·모델용 결과 표현 |
| [이미지 입력](images.md) | 첨부·비전 지원·한도 |
| [팀 모드](team.md) | 협업·담당 범위·결과 |
| [스킬](skills.md) · [기본 스킬](builtin-skills.md) | 탐색·호출·작성·개발 참고 자료 |
| [설정·백업·복구](configuration.md) | 설정 파일·자격 증명·대화 보존 |

## 코어와 도구

| 문서 | 내용 |
| --- | --- |
| [런타임](runtime.md) | 요청·스트림·문맥·요약·복구·저장 |
| [Code Mode](codemode.md) | JS·TS 실행·반환·자동 전달·원문 보존·자원 한도 |
| [도구](tools.md) | 호스트 함수·셸·파일·브라우저·WebFetch |
| [실행과 승인](execution-boundary.md) | 호스트 권한·보호 경로·외부 전송 |
| [제품 구조](../SYSTEM.md) | 제품 범위·아키텍처 |

## 서버 연동과 운영

| 문서 | 내용 |
| --- | --- |
| [서버 API](server.md) | 기동·인증·명령·스트림·한도 |
| [WebUI 연동](webui-api.md) | 브라우저 인증·복구·원문 페이지 |
| [진단](diagnostics.md) | 이벤트·오류·운영 로그 |
| [배포](releases.md) | 다운로드·소스 설치·릴리스 절차 |
| [릴리스 노트](release-notes.md) · [최신 릴리스](https://github.com/keonho-kim/m.e.ca/releases/latest) | 배포 기능·파일 |

## 개발과 정책

| 문서 | 내용 |
| --- | --- |
| [개발](development.md) | 모듈·빌드·검증 |
| [최적화](optimization-strategies.md) | 모델 입력 표현·재사용·자원 한도·해제 조건·구현 위치 |
| [UI 디자인](../webui/DESIGN.md) · [의존성 패치](../webui/patches/README.md) | 프론트 제작·패치 계약 |
| [기여](../CONTRIBUTING.md) · [보안 제보](../SECURITY.md) | 제안·보고 경로 |
| [라이선스](../LICENSE) · [고지](../NOTICE) · [외부 소프트웨어](../THIRD_PARTY_NOTICES.md) | 사용·재배포 조건 |
