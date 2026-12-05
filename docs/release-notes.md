# M.E.CA

- **세 가지 정식 배포본:** `tui`·`server`·`full`로 배포한다. tui는 TUI·비대화형 CLI, 새 server는 순수 API 서버, full은 TUI·CLI·API·내장 WebUI를 제공한다. Provider·도구·팀·스킬·설정·대화 저장 형식은 공유한다. [배포 선택](https://github.com/keonho-kim/m.e.ca/blob/main/docs/releases.md#배포-파일)
- **순수 API 서버:** server는 TUI·클립보드 입력·데스크톱 폴더 선택·브라우저 자동 열기·WebUI 자산·쿠키 인증·UI 전용 경로를 빌드에서 제외한다. 공통 HTTP JSON·SSE·WebSocket·gRPC 계열 API, 이미지·모델 진단·브라우저 자동화 도구는 제공한다. [서버 API](https://github.com/keonho-kim/m.e.ca/blob/main/docs/server.md)
- **시작과 지원 명령:** `meca [path] --server`로 실행한다. server의 인자 없는 TUI 시작, `resume`, `--print`, `--mode json`, `--export`, `--diagnose`, `--ui`는 설정·저장소 초기화 전에 거절한다. 설치·삭제·업그레이드·도움말·`meca develop`은 세 종류에서 사용할 수 있다. [지원 명령](https://github.com/keonho-kim/m.e.ca/blob/main/docs/cli.md#지원-명령)
- **설치와 종류 전환:** `./install.sh server`는 Bun·프론트 산출물 없이 서버를 빌드한다. `meca upgrade --server`로 종류를 전환하고, 옵션 없는 `meca upgrade`는 현재 종류·플랫폼을 유지한다. 체크섬 검증 후 설치하며 설정·인증정보·대화를 보존한다. server 설치는 로그인 셸을 자동 실행하지 않는다. [설치·업데이트](https://github.com/keonho-kim/m.e.ca/blob/main/docs/cli.md#설치업데이트삭제)
- **릴리스 파일과 검증:** macOS·Linux의 amd64·arm64에 종류별 4개, 총 12개 아카이브와 공용 `checksums.txt`를 생성한다. WebUI 고지는 full에 포함한다. UI 빌드 전후 배포 경계와 아카이브의 태그·OS·CPU·CGO 설정·라이선스를 검사한다. [릴리스 절차](https://github.com/keonho-kim/m.e.ca/blob/main/docs/releases.md#자동-배포)
- **문서 정합성:** 배포 선택·지원 명령·공통 기능·WebUI 전용 인증 범위를 현재 빌드·파서·API 계약에 맞춰 정리했다. [문서 목록](https://github.com/keonho-kim/m.e.ca/blob/main/docs/README.md)
