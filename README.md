<div align="center">

<img src="webui/public/favicon.svg" alt="MECA" width="96" height="96">

[설치](#설치) · [모델 연결](#지원-provider) · [사용법](#사용법) · [도구 실행](#도구-실행) · [팀 모드](#팀-모드) · [스킬](#스킬) · [서버·WebUI](#서버) · [문서](#문서)

</div>

**M.E.CA — Minimal Essentials Coding Agent**는 TUI·CLI·API 서버·내장 WebUI에서 설계·구현·검증을 지원하는 코딩 에이전트다.

- 사용자가 선택한 모델과 대화하고 파일·이미지를 참조한다.
- 실행 중 방향 수정, 후속 요청 예약, 팀 협업을 지원한다.
- 대화·실행 기록은 로컬에 저장한다. 모든 화면이 같은 도구·승인·저장 흐름을 사용한다.

## 설치

**macOS·Linux·WSL의 amd64·arm64**를 지원한다. 배포본은 Go·Bun·Node 설치 없이 실행한다.

| 배포본 | 포함 기능 |
| --- | --- |
| `tui` | TUI·CLI, 모든 Provider·도구·팀·스킬 |
| `server` | 순수 API 서버, 모든 Provider·도구·팀·스킬 |
| `full` | tui의 기능 + 서버 API·내장 WebUI |

[최신 릴리스](https://github.com/keonho-kim/m.e.ca/releases/latest)에서 배포 종류·플랫폼에 맞는 파일을 받아 압축을 푼 뒤 실행한다.

```sh
./meca install
```

- 실행 파일: `~/.local/bin/meca`
- 설정·프롬프트·기본 스킬·암호화 자격 증명: `~/.meca/`
- [설치 옵션](docs/cli.md#설치) · [배포 파일과 소스 설치](docs/releases.md)

### 업데이트

실행 중인 MECA를 종료한 뒤 실행한다.

```sh
meca upgrade           # 현재 tui/server/full 유지
meca upgrade --server  # API 서버 전용으로 전환
```

설정·모델 연결·자격 증명·대화·사용자 추가 자료는 보존한다. **배포 기본 프롬프트와 스킬 파일은 갱신**하므로 개인 지침은 프로젝트 `AGENTS.md`나 별도 스킬에 둔다. [업데이트](docs/cli.md#업데이트) · [삭제와 백업](docs/cli.md#삭제) · [릴리스 노트](docs/release-notes.md)

## 지원 Provider

Ollama · vLLM · SGLang · LM Studio · LiteLLM · OpenRouter · OpenAI · Claude · Gemini

- 연결: TUI `!model`, WebUI 설정 또는 서버 API의 `setModel`로 Provider·주소·모델 선택.
- 비대화형 실행: 저장된 세션 모델 또는 전역 기본 모델 사용.
- 도구 작업: 모델과 서버의 native tool calling 지원 필요.
- [모델 연결](docs/model-connections.md) · [이미지 지원](docs/images.md#지원-확인)

## 사용법

다음 대화형·비대화형 명령은 `tui`·`full`에서 제공한다. `server`는 [API 서버](#서버)로 시작한다.

```sh
meca                   # 현재 프로젝트
meca /path/to/project  # 지정한 프로젝트
meca resume            # 저장된 대화 선택
meca --print "이 변경 사항을 검토해줘"
meca --mode json "요청한 파일을 만들어줘"
```

- `!dir`: 파일·폴더 참조. 비전 모델에는 이미지 첨부 가능.
- 응답 중 `Enter`: 방향 수정. `Tab`: 후속 요청 예약. `Esc`: 작업 중지.
- `Ctrl+G`: 추론 자동 접기 전환. 재시작 후에도 설정 유지.
- `--print`: 최종 답변 출력. `--mode json`: 실행 이벤트를 JSONL로 출력.
- [CLI 명령과 옵션](docs/cli.md) · [TUI 사용법](docs/usage.md) · [이미지 첨부](docs/images.md)

## 도구 실행

모델은 `codemode`의 JavaScript·TypeScript 본문에서 `tools.*`로 명령·파일·이미지·스킬·브라우저·협업 기능을 호출한다. 변환기와 실행기는 바이너리에 포함된다.

- 각 호스트 호출에서 인자·대상·승인 정책 확인.
- 명시적 반환값을 모델에 전달. 반환 없이 정상 종료하면 저장된 성공 결과를 한도 안에서 자동 전달.
- LM Studio `ternary-bonsai-2.5-27b`에서는 완료된 결과의 값·구조를 유지하면서 JSON 공백·이스케이프를 정리한다. 측정한 본문 토큰이 줄어들 때 적용한다. [적용 범위](docs/model-connections.md#모델용-무손실-표현)
- [Code Mode](docs/codemode.md) · [호스트 함수](docs/tools.md#도구-목록) · [실행과 승인](docs/execution-boundary.md)

## 팀 모드

`!team` 또는 WebUI 팀 버튼·설정에서 전환한다. 두 에이전트로 시작하며 독립 작업과 실행 예산에 따라 동료를 초대한다. 참여자는 개인 문맥을 유지하고 프로젝트·공용 대화·담당 범위를 공유한다. [팀 모드](docs/team.md)

## 스킬

`!skills`로 지침을 탐색하고 `#스킬명`으로 요청에 지정한다.

| 기본 스킬 | 용도 |
| --- | --- |
| `#development` | 설계 패턴·알고리즘·자료구조·최적화·앱·UI·백엔드·검증 |
| `#create-skill` | 스킬 작성·수정과 참고 자료 구성 |

개발 참고 자료는 모델 연결 없이 검색한다.

```sh
meca develop "delayed task queue"
```

[스킬 사용과 작성](docs/skills.md) · [기본 스킬](docs/builtin-skills.md) · [검색 명령](docs/cli.md#개발-자료-검색)

## 서버

**server·full 배포본**에서 실행한다. 내장 WebUI는 full에서 제공한다.

```sh
meca /path/to/project --server               # server·full: API 서버
meca /path/to/project --server --protocol grpc
meca /path/to/project --server --ui          # full: 내장 WebUI
```

- WebUI: `http://127.0.0.1:8787/ui/`. 서버 터미널에 표시된 토큰으로 접속.
- API 전송: `sse`·`socket`·`grpc`. 동시 작업 수: `--concurrency N`.
- [WebUI 사용법](docs/webui-design.md) · [서버 API](docs/server.md)

## 문서

[전체 문서 목록](docs/README.md) · [설정·백업·복구](docs/configuration.md) · [제품 구조](SYSTEM.md) · [기능별 최적화](docs/optimization-strategies.md)

## 개발

소스 빌드에는 **Go 1.27.4 이상**, full의 UI 빌드에는 **Bun 1.4.4 이상**이 필요하다. [빌드·검증 가이드](docs/development.md)

## 기여 정책과 라이선스

[버그·기능 제안](https://github.com/keonho-kim/m.e.ca/issues) · [기여 정책](CONTRIBUTING.md) · [보안 제보](SECURITY.md)

[Apache License 2.0](LICENSE) · [저작권 고지](NOTICE) · [외부 소프트웨어 고지](THIRD_PARTY_NOTICES.md)
