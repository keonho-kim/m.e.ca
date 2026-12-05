# 모델 연결과 추론 설정

[문서 목록](README.md) · [TUI](usage.md) · [설정](configuration.md) · [서버 API](server.md)

MECA는 tui·server·full에서 같은 Provider 어댑터를 사용한다. 요청에는 선택한 서빙 모델 ID를 그대로 전달하고, 기능·한도는 서버 메타데이터와 Provider API 규약으로 확인한다.

## 연결과 기본값

- TUI(tui·full): `!model`. WebUI(full): 설정 → 모델. 서버 API(server·full): `setModel`.
- 서버 모델 선택: 전역 기본값은 `defaultModel:true`, 대화별 선택은 `sessionId` 사용. 두 대상은 동시 지정하지 않는다. 목록은 `providers`·`discoverModels`, 실제 연결 진단은 `diagnoseModel`로 요청한다. [공통 명령](server.md#공통-명령)
- Base URL에는 생성 API 경로를 덧붙이지 않는다.
- 인증 없는 로컬 서버는 API Key를 비운다. 저장한 키는 [로컬 암호화 DB](configuration.md#api-key-암호화와-복구)에 보관한다.
- 코딩 도구 실행에는 모델·서버의 native tool calling 지원이 필요하다.

| Provider | 식별값 | 기본 Base URL | 생성 API |
| --- | --- | --- | --- |
| Ollama | `ollama` | `http://localhost:11434` | Ollama Chat |
| vLLM | `vllm` | `http://localhost:8000/v1` | Chat Completions |
| SGLang | `sglang` | `http://localhost:8000/v1` | Chat Completions |
| LM Studio | `lm-studio` | `http://localhost:1234` | Responses |
| LiteLLM | `litellm` | `http://localhost:4000/v1` | Chat Completions |
| OpenRouter | `openrouter` | `https://openrouter.ai/api/v1` | Chat Completions |
| OpenAI | `openai` | `https://api.openai.com/v1` | Responses |
| Claude | `claude` | `https://api.anthropic.com/v1` | Messages |
| Gemini | `gemini` | `https://generativelanguage.googleapis.com/v1beta` | GenerateContent |

- Thinking·강도: 저장값 또는 서버의 공개 기본값 표시. 확인할 수 없는 값은 `DEFAULT`.
- `DEFAULT`: 해당 `think`·`reasoning`·`reasoning_effort`·`chat_template_kwargs` 제어 필드 생략.
- temperature·출력·컨텍스트 예산: [역할별 설정](configuration.md#메인-에이전트와-보조-역할의-추론-설정).
- 연결 준비: 메타데이터 조회·클라이언트 구성·[이미지 지원 확인](images.md#지원-확인).
- 메타데이터 조회 실패: 원인을 남기고 일반 연결 준비. 사용자 취소는 즉시 전파.
- 실제 응답·Thinking 검사: `!model` 연결 진단, WebUI 모델 설정, API `diagnoseModel` 또는 tui·full의 [CLI 진단](cli.md#모델-연결-진단).

## OpenAI, Claude, Gemini

각 공급자의 API Key·모델 ID로 직접 연결한다. 별도 SDK·로컬 모델 서버는 필요하지 않다.

| Provider | 생성 경로·옵션 | 인증 |
| --- | --- | --- |
| OpenAI | /responses, store:false | Authorization: Bearer |
| Claude | /messages | x-api-key, anthropic-version:2026-10-21 |
| Gemini | /models/{model}:streamGenerateContent?alt=sse | x-goog-api-key |

| Provider | 기능·한도 확인 |
| --- | --- |
| OpenAI | Models API 목록. 공개되지 않은 한도는 설정 context length와 API 오류 적용 |
| Claude | 선택 모델의 `max_input_tokens`, `max_tokens`, 이미지 수용, adaptive Thinking·disabled·effort |
| Gemini | 생성 가능한 모델 목록, `inputTokenLimit`, `outputTokenLimit`. Thinking은 모델 기본값 |

- Claude 인증: workspace에 연결된 API Key. OAuth·Bedrock·Vertex AI·workspace 선택 헤더는 미지원.
- Gemini 인증: Google AI API Key. Base URL은 OpenAI 호환 URL이 아님.
- 인증된 원격 HTTP·다른 origin 리다이렉트 차단. API Key는 URL query에 넣지 않음.
- OpenAI·Claude temperature: 공급자 기본 sampling 사용.
- 목록: 최대 100페이지·10000개. 반복 cursor 거부.
- Thinking 표시: 공급자가 제공하는 추론 요약 사용. 추론 깊이는 임의 변경하지 않음.
- native 후속 호출에 필요한 Provider 상태는 어댑터가 보존. 미완성 호출은 실행하지 않음.

| 사용량 | 집계 필드 |
| --- | --- |
| OpenAI | `input_tokens`, `output_tokens` |
| Claude | `input_tokens` + `cache_creation_input_tokens` + `cache_read_input_tokens`, `output_tokens` |
| Gemini | `promptTokenCount`, `candidatesTokenCount + thoughtsTokenCount` |

미제공 사용량은 0으로 추정하지 않는다.

[OpenAI reasoning](https://developers.openai.com/api/docs/guides/reasoning#keeping-reasoning-items-in-context) · [Claude 스트리밍](https://platform.claude.com/docs/en/build-with-claude/streaming) · [Claude 모델 API](https://platform.claude.com/docs/en/api/models/retrieve) · [Gemini 생성 API](https://ai.google.dev/api/generate-content) · [Gemini 모델 API](https://ai.google.dev/api/models)

## OpenRouter 연결

1. `!model`에서 OpenRouter 선택, 발급한 API Key 입력.
2. 모델 ID 행의 `→`로 목록 조회, `↑/↓` 선택·`Tab` 입력 또는 ID 직접 입력.
3. Thinking·강도·저장 범위를 정한 뒤 `Enter` → `Y`로 저장.

- 인증: Bearer API Key.
- 기본 주소: `https://openrouter.ai/api/v1`. 생성 경로를 추가하지 않음.
- 데이터 처리: OpenRouter와 실제 추론 공급자의 정책 적용.
- [API 안내](https://openrouter.ai/docs/quickstart) · [공급자별 보관 정책](https://openrouter.ai/docs/guides/privacy/provider-logging) · [비용 집계](#openrouter-실제-비용)

## Thinking과 추론 강도

- `DEFAULT` 강도: 강도 필드 생략.
- 선언된 강도 문자열은 대소문자를 포함해 그대로 전송.
- OFF: 선호 강도 보존, 요청에는 생략.
- 상태 미지정에서 강도 선택: ON 지정.
- ON 전용 모델: OFF 선택 차단.
- [TUI 조작](usage.md#thinking) · [설정 저장](configuration.md#모델-연결-재사용)

| Provider | 선택지의 근거 | 요청 형식 |
| --- | --- | --- |
| Ollama | /api/show의 thinking.values·default | think boolean 또는 선언된 강도 문자열 |
| LM Studio | /api/v1/models의 reasoning.allowed_options·default | Responses의 reasoning.effort |
| vLLM | Provider API의 boolean·effort 요청 규약 | chat_template_kwargs의 enable_thinking·thinking, ON에서 최상위 reasoning_effort |
| SGLang | Provider API의 boolean·effort 요청 규약 | chat_template_kwargs의 enable_thinking·thinking·reasoning_effort |
| OpenRouter | /api/v1/models의 reasoning·supported_efforts·mandatory | reasoning.enabled와 ON에서 reasoning.effort |
| LiteLLM | 현재 어댑터에 제어 규약이 없는 경우 서버 기본값 | 추론 제어 인자 생략; 수신된 reasoning은 별도로 표시 |
| OpenAI | 모델 목록에 확인 가능한 제어 선언이 없으면 서버 기본값 | 추론 제어 인자 생략; 암호화 reasoning은 후속 Responses에 보존 |
| Claude | 선택 모델의 adaptive·disabled·effort capability | thinking.type과 ON에서 output_config.effort |
| Gemini | 현재 모델의 기본 Thinking | 추론 제어 인자 생략; thoughtSignature 보존 |

- vLLM·SGLang 후보: `minimal`, `low`, `medium`, `high`, `xhigh`, `max`. 적용 여부는 서버 버전·template·parser·라우팅·모델에 따름.
- Ollama·LM Studio: 서버 공개 선택지 우선. 추론 수신만으로 ON/OFF 제어 지원을 판정하지 않음.
- OpenRouter `mandatory=true`: OFF 차단. `supported_efforts=null`: 게이트웨이 강도 제공. 필드 생략: 강도 선택 없음.
- OpenRouter `reasoning_details`: 순서·서명·암호화 상태를 같은 연결·모델의 후속 도구 대화에 보존. 중단된 응답 상태는 재사용하지 않음.
- 표시 가능한 reasoning만 출력하며 같은 문자열을 중복 표시하지 않음.

- vLLM: [reasoning](https://docs.vllm.ai/en/stable/features/reasoning_outputs/) · [요청 형식](https://github.com/vllm-project/vllm/blob/main/vllm/entrypoints/openai/chat_completion/protocol.py)
- [SGLang 요청](https://github.com/sgl-project/sglang/blob/main/python/sglang/srt/entrypoints/openai/protocol.py) · [Ollama Thinking](https://docs.ollama.com/capabilities/thinking) · [LM Studio Responses](https://lmstudio.ai/docs/developer/openai-compat/responses)
- OpenRouter: [추론](https://openrouter.ai/docs/guides/best-practices/reasoning-tokens) · [모델 API](https://openrouter.ai/docs/api/api-reference/models/list-all-models-and-their-properties) · [스트리밍](https://openrouter.ai/docs/api_reference/streaming)

## OpenRouter 실제 비용

- `usage.cost`를 USD로 수집. 스트리밍은 마지막 SSE usage, 비스트리밍은 응답 usage 사용.
- 0·미제공 구분. 음수·유한하지 않은 값 거부. 다른 Provider의 동명 필드는 비용으로 수집하지 않음.
- 호출 중 최신값으로 교체, 종료·재시도·취소 경계에서 한 번 저장.
- 세션·작업 합계는 재시도·압축 포함, 연결 진단 제외.
- 미제공 비용의 단가 추정·추가 generation 조회 없음.
- [Usage Accounting](https://openrouter.ai/docs/cookbook/administration/usage-accounting) · [화면 표시](usage.md#화면과-사용량)

## 연결 진단

- 일반 응답: 내용·완료 확인.
- ON: 분리된 추론과 완료 답변 확인. OFF: 같은 문제에서 추론 미출력 확인.
- 명시한 강도: 별도 요청의 수락·추론·완료 확인.
- 제어 무시·실패: 구체적인 오류 반환. 적용 중 설정은 유지.
- 진단 범위: 요청·제어 계약. 추론 품질·강도별 성능·도구 능력·가중치 동일성은 검증하지 않음.
- LM Studio: 전체 역할별 문맥을 Responses로 전송, `store:false`·`truncation:disabled`. 원격 응답 ID 대신 로컬 기록 사용.

## 서버 원본 표시

`!model`은 별칭 옆에 서버가 선언한 단일 원본명을 표시한다. 모델 정보에서 요청 ID·출처·한도·제어 옵션을 확인한다.

| Provider | 조회 | 표시 근거 |
| --- | --- | --- |
| vLLM | /v1/models | 선택한 id의 root·parent·owned_by |
| OpenRouter | /api/v1/models | 선택한 id의 canonical_slug·name |
| SGLang | /model_info | 일치하는 served_model_name의 model_path·아키텍처·tokenizer 경로 |
| Ollama | /api/show | 원본 저장소·모델군·아키텍처·파라미터·양자화·manifest digest·Thinking 값 |
| LM Studio | /api/v1/models | key 또는 loaded_instances.id 일치, publisher·아키텍처·양자화·규모 |
| LiteLLM | /model/info, 불가하면 /model_group/info | 선택한 model_name의 upstream·Provider 선언 |
| OpenAI | /v1/models | 선택한 id의 root·parent·owned_by 선언. 비공개 가중치의 동일성은 검증하지 않음 |
| Claude·Gemini | 별도 원본 식별 조회 없음 | 선택한 모델 ID와 기능·한도를 사용하며 원본 체크포인트를 추측하지 않음 |

- 단일 원본·모델군·복수/동적 라우팅·식별 불가 구분.
- 저장소 ID·정확한 URL·캐시 경로는 표시용 정규화. 일반 파일명으로 체크포인트 추정 없음.
- 원본 표시는 추론 옵션 선택에 영향 없음.
- 조회는 설정한 서버와 같은 origin에서 수행. 응답의 URL·경로를 따라가지 않음.
- 인증정보·프롬프트·Modelfile·template 원문 제외. 알려진 비밀값·터미널 제어 문자 제거.
- 식별 근거는 세션 모델 선택에 저장.

| 메타데이터 조회 | 제한 |
| --- | --- |
| 연속 무수신 | 3분 |
| 일시적 연결 실패·HTTP 408/425/429/5xx | 최초 포함 4회, 기본 대기 1·3·5초 |
| 더 긴 `Retry-After` | 최대 30초 안에서 우선 |
| 인증·잘못된 요청·미지원 경로 4xx | 재시도 없음 |
| 응답 / 목록 | 16MiB / 10000개 |
| 보존 근거 | 64개·값당 2048바이트 |

복구 후에도 조회할 수 없으면 모델 정보에 원인을 표시한다.

## 서빙 한도

| Provider | 적용 값 |
| --- | --- |
| vLLM·SGLang | `max_model_len` |
| Ollama | `/api/ps`의 로드된 컨텍스트 |
| LM Studio | 선택 인스턴스의 `config.context_length` |
| LiteLLM | 같은 별칭의 모든 배포가 공개한 입력·출력 상한 각각의 최솟값 |
| OpenRouter | 양수 `context_length`·`top_provider.context_length`의 최솟값, `top_provider.max_completion_tokens` |

- 출력 예산에는 설정과 확인된 서버 상한을 함께 적용.
- vLLM 텍스트 요청: 같은 template·메시지·도구 정의를 `/tokenize`로 검사해 남은 공간 계산. 화면 usage에는 사용하지 않음.
- 입력 초과·서버 context 초과는 `ContextLimitError`로 전달해 [압축 복구](configuration.md#메인-에이전트와-보조-역할의-추론-설정) 수행. 실측 한도는 압축 문맥에도 적용.
- Provider 출력 계산에 다른 Provider의 입력 토큰 추정치를 사용하지 않음.
- Ollama `num_ctx`: 확인된 context 지정. 서버 내부 이력 잘림은 공개 Chat API만으로 검출·방지 불가.
- 미공개 한도·실행 중 설정 변경·라우팅 변경은 서버가 최종 검증.

## 모델용 무손실 표현

완료된 Code Mode 결과를 모델에 보낼 때 불필요한 JSON 공백·문자열 이스케이프를 정리한다. 객체·배열·자료형·값·필드 순서·숫자 표기는 유지한다. 문자열 값에 포함된 빈 줄·들여쓰기·개행도 보존한다.

| 항목 | 동작 |
| --- | --- |
| 적용 모델 | LM Studio의 서빙 ID `ternary-bonsai-2.5-27b` |
| 대상 | native 호출과 짝을 이룬 완료된 `codemode` 결과 |
| 적용 조건 | JSON 동등성 검사 통과, 같은 모델의 본문 토큰 측정에서 32토큰 이상 감소 |
| 원문 사용 | 미지원 모델·형식, 이미지·미열람 관찰, 예산 부족·측정 실패, 감소량 미달 |
| 설정 | 지원 조건에 따라 자동 적용. 별도 설정 키 없음 |

토큰 비교는 설정한 LM Studio origin과 자격 증명을 사용한다. 원문과 후보 본문을 비교용 API에 보내며 모델 추론은 실행하지 않는다. 측정에 실패하면 해당 실행의 후속 변환을 건너뛴다.

저장 원문·내보내기·JavaScript 계산·승인은 원래 결과를 사용한다. 대화 이력의 요약 압축과 출력 캡처·자동 전달의 발췌 한도는 별도로 적용한다. 본문 토큰 측정은 화면 사용량이나 전체 요청 토큰 수가 아니며, 처리 시간·총 통신량 감소를 보장하지 않는다.

[문맥과 저장](runtime.md) · [구현과 처리 한도](optimization-strategies.md#모델용-무손실-표현) · [개발 검증](development.md#모델-입력-표현-검증)

## Native tool calling

모델에 노출하는 실행 도구는 `codemode` 하나다. 모델은 `code`에 JS·TS 함수 본문을 작성하고 내장 실행기가 `tools.*`를 처리한다.

| API | 호출·결과 형식 |
| --- | --- |
| Chat Completions | `tools`, `tool_calls` |
| Ollama Chat | 객체형 인자 |
| LM Studio·OpenAI Responses | `function_call`, `function_call_output` |
| Claude | `tool_use`, `tool_result` |
| Gemini | `functionCall`, `functionResponse` |

- vLLM 자동 도구 선택: `--enable-auto-tool-choice`와 모델에 맞는 `--tool-call-parser` 필요.
- Reasoning parser는 별도 설정. 모델의 공식 구성을 사용하며 별칭만으로 추측하지 않음.
- [Code Mode](codemode.md) · [도구 등록](tools.md#코어-등록과-실행) · [vLLM Tool Calling](https://docs.vllm.ai/en/latest/features/tool_calling/) · [Ollama Tool Calling](https://docs.ollama.com/capabilities/tool-calling)
