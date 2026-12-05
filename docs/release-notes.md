# M.E.CA

M.E.CA는 TUI·CLI·API 서버·내장 WebUI에서 설계·구현·검증을 지원하는 코딩 에이전트다.

- **배포와 실행:** macOS·Linux·WSL의 amd64·arm64에서 사용한다. `tui`·`server`·`full` 배포본을 제공하며, 배포 바이너리는 Go·Bun·Node 설치 없이 실행한다. [설치와 배포 선택](https://github.com/keonho-kim/m.e.ca/blob/main/docs/releases.md#배포-파일)
- **모델 연결:** Ollama·vLLM·SGLang·LM Studio·LiteLLM·OpenRouter·OpenAI·Claude·Gemini를 지원한다. 모델·서버가 제공하는 추론 설정·컨텍스트 한도·이미지 지원을 확인한다. [모델 연결](https://github.com/keonho-kim/m.e.ca/blob/main/docs/model-connections.md)
- **도구 실행:** 내장 JavaScript·TypeScript 실행기에서 명령·파일·이미지·브라우저·웹 조회 도구를 호출한다. 각 호스트 호출에 승인 정책을 적용하고 결과와 부분 효과를 기록한다. [Code Mode](https://github.com/keonho-kim/m.e.ca/blob/main/docs/codemode.md)
- **모델 입력:** LM Studio `ternary-bonsai-2.5-27b`에서 완료된 Code Mode 결과의 값·구조를 유지하며 JSON 공백·이스케이프를 정리한다. 측정한 본문 토큰이 줄어들 때 적용하고, 미지원 형식이나 측정 실패는 원문으로 전달한다. [적용 범위](https://github.com/keonho-kim/m.e.ca/blob/main/docs/model-connections.md#모델용-무손실-표현)
- **대화와 문맥:** 실행 중 방향 수정·후속 요청 예약·작업 중지·저장 대화 재개를 지원한다. 긴 대화는 자동 또는 수동으로 요약하며 원본 기록을 보존한다. [사용법](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md)
- **팀과 스킬:** 독립 문맥을 가진 에이전트가 프로젝트·공용 대화·담당 범위를 공유한다. 기본 개발 스킬과 스킬 작성 지침을 제공하며, `meca develop`으로 개발 참고 자료를 검색한다. [팀 모드](https://github.com/keonho-kim/m.e.ca/blob/main/docs/team.md) · [스킬](https://github.com/keonho-kim/m.e.ca/blob/main/docs/skills.md)
- **서버와 WebUI:** server·full에서 HTTP JSON·SSE·WebSocket·gRPC API를 제공한다. full의 내장 WebUI에서는 대화·파일 편집·승인·모델 설정을 처리한다. [서버 API](https://github.com/keonho-kim/m.e.ca/blob/main/docs/server.md) · [WebUI](https://github.com/keonho-kim/m.e.ca/blob/main/docs/webui-design.md)
- **저장과 업데이트:** 대화·실행 기록·설정을 로컬에 보관하고 API Key를 암호화해 저장한다. `meca upgrade`는 현재 배포 종류·플랫폼을 유지해 체크섬 검증 후 업데이트한다. 배포 기본 프롬프트·스킬은 갱신한다. [설정과 백업](https://github.com/keonho-kim/m.e.ca/blob/main/docs/configuration.md) · [업데이트](https://github.com/keonho-kim/m.e.ca/blob/main/docs/cli.md#업데이트)

[전체 문서](https://github.com/keonho-kim/m.e.ca/blob/main/docs/README.md)
