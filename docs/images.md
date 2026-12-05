# 이미지 입력과 보기

[문서 목록](README.md) · [모델 연결](model-connections.md) · [도구](tools.md#도구-목록) · [서버 API](server.md)

이미지는 불변 스냅샷으로 읽고 비전 지원이 확인된 모델에 전송한다. 첨부·`view_image`·스킬 이미지에 공통 디코더와 크기 한도를 적용한다.

이미지 입력·원본 저장·비전 지원 확인은 세 배포본이 공유한다. TUI 첨부는 `tui`·`full`, WebUI 첨부는 `full`, 서버 첨부·이미지 조회 API는 `server`·`full`에서 사용한다.

## 지원 확인

- 상태: 지원·미지원·확인 불가. 모델 이름으로 추정하지 않음.
- TUI: `!model`의 모델 ID 옆과 모델 정보에 표시.
- `view_image`: 지원 확인된 연결에만 제공하고 실행 직전 재검사.
- 메타데이터 누락·조회 실패는 미지원과 구분. LiteLLM의 일부 배포만 지원하거나 값이 없으면 확인 불가.

| Provider | 메타데이터 근거 |
| --- | --- |
| OpenRouter | /api/v1/models의 architecture.input_modalities에 image 포함 |
| Ollama | /api/show의 capabilities에 vision 포함 |
| LM Studio | /api/v1/models의 capabilities.vision |
| SGLang | 선택한 served_model_name과 일치하는 /model_info의 has_image_understanding |
| LiteLLM | /model/info의 선택한 별칭에 속한 모든 배포가 supports_vision을 명시했을 때 공통 값 |
| vLLM | 일반 모델 목록에 확정 정보가 없으면 이미지 입력 검사 |
| OpenAI | 모델 목록이 이미지 수용을 선언하지 않으므로 이미지 입력 검사 |
| Claude | Models API의 capabilities.image_input.supported; 필드가 없으면 이미지 입력 검사 |
| Gemini | 모델 목록이 이미지 수용을 선언하지 않으므로 이미지 입력 검사 |

**OpenRouter는 메타데이터만 사용한다. 나머지 Provider는 확인 불가이면 내장 PNG로 입력 수용을 검사한다.**

| 검사 항목 | 동작 |
| --- | --- |
| 요청 | 실제 작업과 같은 인코더·엔드포인트·스트림 파서. 사용자 대화·파일·도구 제외 |
| 설정 | Thinking·컨텍스트 설정 유지, 출력 32토큰 |
| 시간 | 수신 유휴 15초, 전체 45초 |
| 재시도 | 일시적 전송 실패에 최초 포함 4회, 대기 1·3·5초. 전체 마감·취소 우선 |
| 지원 | 정상 완료 또는 실제 생성 후 출력 한도 종료 |
| 미지원 | 명시적인 이미지 미지원 응답 |
| 확인 불가 | 인증·통신·시간 제한·기타 오류. HTTP 200 이후 스트림 오류도 검사 |

- 연결 준비에서 한 번 검사. 모델·주소·인증 변경·재연결 시 재확인.
- 사용자 취소는 연결 준비 취소. 검사 답변의 인식 정확도는 평가하지 않음.
- 동적 라우팅의 성공은 해당 요청의 수용 결과.
- 실제 작업에서 미지원이 확인되면 해당 클라이언트·요청의 이미지 기능을 해제하고 미전달 사실 안내. 텍스트 연결은 유지.

## 사용자 이미지 첨부

| 화면 | 첨부·제거 |
| --- | --- |
| TUI | `Alt+V`, macOS `Ctrl+V`. 본문 맨 앞 `Backspace` 또는 `Alt+Backspace`로 마지막 이미지 제거 |
| WebUI | `+`·드롭·붙여넣기. 썸네일 X로 제거 |
| 서버 API | `POST /v1/attachments` 후 반환한 ID를 `start.attachmentIds`에 지정 |

- 이미지 전용 요청 가능. TUI는 파란색 `[IMAGE:1]` 등으로 표시.
- 비전 미확인 모델: 초안 유지·전송 거절.
- 실행 중 이미지 입력: 후속 요청 예약. 예약 편집·취소·실패 복원에도 스냅샷 유지.
- 작성 중·예약·저장 초안 합계: 최대 8개·128MiB.
- 비동기 붙여넣기 중 초안이 바뀌면 새 초안에 첨부하지 않음.

TUI 클립보드는 붙여넣기 요청 시에만 읽는다.

| 환경 | 구현 |
| --- | --- |
| macOS | AppKit, 같은 바이너리의 일회성 자식 프로세스 |
| Linux | Go 라이브러리의 Wayland 데이터 제어 또는 X11. `wl-paste`·`xclip`·Python·CGO 불필요 |
| WSL | Linux 바이너리와 Windows `powershell.exe`의 이미지·파일 API. WSLg 불필요 |
| SSH | 데스크톱 클립보드 읽기 거절 |

- 클립보드 이미지 또는 복사한 로컬 이미지 파일 한 개 허용. 일반 텍스트의 경로·URL은 조회하지 않음.
- WSL은 [상호운용](https://learn.microsoft.com/en-us/windows/wsl/wsl-config#interop-settings) 필요. Windows PATH가 없어도 시스템 경로 탐색. 실행 불가 시 오류.
- WSL 파일은 Windows 로컬 절대경로만 허용하고 UNC 거절.
- 자식·브리지는 길이 지정 바이너리 파이프 사용. 이미지 임시 파일·Base64 중간 문자열 생성 없음.
- 읽기 마감 5초. 취소 시 연결·파이프 종료, 최대 1초 후 미종료 자식 강제 종료·회수.
- WSL은 변환 전 Job Object 메모리 제한과 PNG 버퍼 증가 한도 적용. 보호 설정 실패 시 읽기 거절.
- WebUI는 브라우저 클립보드·파일 API 사용.

서버 업로드는 압축 이미지 바이트와 실제 이미지 `Content-Type`을 사용한다.

- `GET /v1/attachments/{id}`: 메타데이터. `DELETE`: 임시 참조 해제.
- 보관: 최대 16개·합계 256MiB·5분. 실행이 빌린 바이트는 해제·만료 뒤에도 해당 작업이 소유.
- 만료 이미지는 재업로드. 이미 접수한 작업은 작업 ID로 조회.
- 원격 URL·텍스트 Base64를 이미지로 추측하지 않음. 서버 이벤트·상세 API에는 원본 바이트 제외.
- [서버 API](server.md) · [저장 이미지 조회](webui-api.md#파일이미지-페이지)

## 브라우저 첨부 미리보기

- 원본 File과 표시용 파생 이미지 분리. 요청 접수 시 원본 업로드.
- 기준: capabilities의 `imageTypes`, `imagePixels`, `previewDecodePixels`, `thumbnailEdge`.
- 작은 이미지는 브라우저에서 직렬 축소. 크거나 로컬 디코더가 지원하지 않으면 인증된 `POST /v1/ui/thumbnail` 사용.
- 표시용 PNG: 최대 변 256px. 썸네일 요청은 첨부 DB 저장 없음.
- 카드 제거 시 파생 이미지 URL 해제.
- [미리보기 예산·정리](webui-api.md#첨부-미리보기와-정적-자산)

## view_image

모델이 이미지 픽셀을 확인하는 호스트 함수다.

```javascript
await tools.view_image({path: "screenshots/result.png"});
```

- `path`: 절대경로 또는 세션 `project_root` 기준 상대경로. 셸 `cd`와 독립.
- 일반 파일만 허용. 경로 정규화·symlink 해석·개인 비밀 경로 보호 적용.
- 파일 내용으로 형식 판별. 확장자가 달라도 정상 이미지이면 허용.
- 이미지·메타데이터는 `needs_model`로 모델에 전달. 확인에 의존하는 작업은 다음 코드 호출에서 수행.
- 텍스트 파일은 `tools.execute_command`의 `cat`·`sed` 등으로 조회.

| 파일 형식 | 모델 전달 |
| --- | --- |
| PNG, JPEG/JPG, 정지 WebP | 검증한 원본 압축 데이터 |
| APNG | 기본 정지 이미지 |
| GIF | 대표 첫 프레임을 PNG로 변환 |
| BMP | PNG로 변환 |
| TIFF/TIF | 첫 페이지를 PNG로 변환 |
| 애니메이션 WebP | 대표 첫 프레임을 PNG로 변환 |

- SVG·AVIF·HEIC 등 표 밖 형식은 오류.
- 대표 프레임·페이지 사용 여부를 모델 결과와 TUI에 표시.
- 전송 대상: 선택한 모델 Provider. 별도 업로드 URL·서버 생성 없음.
- TUI 표시: 경로·형식·해상도·대표 프레임 여부. 이미지 픽셀의 터미널 렌더링은 미지원.
- 스킬 이미지도 같은 디코더 사용. 비전 미지원 요청·서버 참고 파일 API·기타 바이너리는 메타데이터만 반환.
- [모델 판단 경계](codemode.md#모델-판단이-필요한-입력) · [스킬 자료](skills.md)

## 자원과 저장

| 대상 | 한도 |
| --- | ---: |
| 원본 / 변환 결과 | 각각 64MiB |
| 디코딩 | 67108864픽셀 |
| 사용자 요청 | 8개·압축 바이트 합계 128MiB |
| 이미지 Base64의 요청 합계 | 256MiB, 인코딩 전 검사 |

- 같은 스냅샷의 반복 전송도 각 Base64 길이에 합산. 전체 JSON·Provider 한도는 별도 적용.
- 형식·크기·파일 변경·디코딩 예산 검사. 처리 중 파일 변경은 오류.
- 모델 입력을 임의 축소하지 않으며 더 작은 Provider 한도는 요청 오류로 반환.
- 이미지는 텍스트와 별도 메시지 필드에 저장. content-addressed payload·압축·복원 사용.
- 재시도는 읽은 시점의 같은 스냅샷 전송. 원문 이력·export에 이미지 보존.
- TUI 이력·입력 이력·압축 자료 조회는 이미지 본문 복원 생략.
- 팀 사용자 이미지는 공용 대화에 한 번 저장, 개인 DB에는 검증 가능한 참조 저장.
- 아직 읽지 않은 사용자·도구 이미지는 완료된 모델 응답이 따를 때까지 압축 경계 밖에 유지.
- 요약에는 경로·메타데이터·관찰 결과 사용. 새 파일 상태는 `view_image`로 다시 읽기.
- 비전 미지원 모델로 전환하면 원본 DB를 유지하고 문맥에 미제공 사실 표시. 다시 비전 연결을 쓰면 보존된 원문 전달 가능.
- 이미지 속 글자는 관찰 자료이며 시스템 지시로 취급하지 않음.
- 토큰·비용은 Provider 실제 사용량 사용. 압축용 텍스트 추정에서 이미지 바이너리 제외.
- vLLM 텍스트 `/tokenize`는 이미지 요청에 적용하지 않고 실제 context 초과 응답으로 압축 복구.

[이미지 구현](optimization-strategies.md#이미지와-미리보기) · [브라우저 관찰 수명](tools.md#관찰-결과와-이어-읽기)

## 서버 이력의 첨부

- 이미지 전용 메시지도 history에 포함. 메타데이터는 픽셀 복원 없이 envelope에서 구성.
- 저장 원본: 인증된 `/v1/sessions/{id}/images/{sequence}/{index}`에서 한 장씩 복원.
- 임시 업로드와 세션 저장 수명은 독립.
- 팀의 공용 이미지 참조는 길이·해시 검증 후 typed 값으로 연결해 Base64 JSON 중복 구성·파싱 방지.
