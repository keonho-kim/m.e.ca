# M.E.CA

- **WebUI 추론·답변 표시:** 추론의 글자 표시와 Markdown 해석을 마친 뒤 본문을 표시한다. 공백·줄바꿈만 받은 동안은 추론을 유지하고, 수동으로 접으면 본문 대기를 해제한다. 축소 모션·저장 이력에서도 같은 표시 순서를 적용한다. [WebUI 사용법](https://github.com/keonho-kim/m.e.ca/blob/main/docs/webui-design.md#작업-상태와-출력)
- **TUI 추론 자동 접기:** `Ctrl+G`로 전환하고 전역 설정에 저장한다. 의미 있는 본문 도착이나 생성 완료·중단 시 추론을 접으며 원문은 보존한다. 기본값은 꺼짐이고 재시작 후에도 저장한 선택을 사용한다. 저장 실패는 `미저장`으로 알리며 입력·새 대화·종료는 계속 처리한다. [추론 설정](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md#thinking)
- **단축키 안내:** `Ctrl+`·`Shift+`와 대문자 키 이름으로 표시한다. 현재 가능한 동작을 최대 두 줄에 배치하고, 확인 화면은 `Y / Shift+N`으로 진행·취소를 구분한다. macOS TUI도 Control 키를 사용한다. [키보드 조작](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md#내부-명령과-키보드)
- **TUI 표시·입력 처리:** 높이 계산·화면 표시·완료 이력에서 Markdown 결과를 재사용한다. 추론 접기는 가벼운 높이 정보를 보존하고 응답 여백은 원문 복사 없이 표시한다. 키맵은 프레임당 한 번 배치하며 입력 분류는 편집 revision에 맞춰 갱신한다. 예약 초안 복원도 새 revision을 사용한다. [TUI 구현](https://github.com/keonho-kim/m.e.ca/blob/main/docs/optimization-strategies.md#tui-입력과-표시)
- **WebUI Markdown 자원:** 스트리밍 완료 시 확정된 일반 문법 노드를 재사용하고 증분 작업 캐시를 해제한다. 빈 목록 항목·표 후보·원문 위치를 최종 문법으로 보존하며 문법 확장에는 전체 최종 파싱을 적용한다. [렌더링 구현](https://github.com/keonho-kim/m.e.ca/blob/main/docs/optimization-strategies.md#webui-상태와-렌더링)
- **문서:** README는 빠른 시작과 기능을, 개별 가이드는 명령·설정·한도·API·구현을 항목별로 안내한다. [문서 목록](https://github.com/keonho-kim/m.e.ca/blob/main/docs/README.md)
