# Model connections and reasoning controls

All distributions share provider adapters. Requests use the selected serving model ID; capabilities and limits follow endpoint metadata and protocol contracts.

- [TUI](usage.md) · [Configuration](configuration.md) · [Server API](server.md).

## Connection and defaults

- TUI: `!model`; WebUI: Settings → Model; API: `setModel`.
- API global selection uses `defaultModel:true`; conversation selection uses `sessionId`. Do not combine them. Use `providers`, `discoverModels` and `diagnoseModel` for discovery/diagnostics.
- Base URLs exclude generation paths. Leave API keys empty for unauthenticated local servers; saved keys use the [encrypted store](configuration.md#api-key-encryption-and-recovery).
- Tool execution requires native tool calling from the model and serving endpoint.

| Provider | ID | Default base URL | Generation API |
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

- Thinking/effort displays saved values or advertised defaults; unavailable values show `DEFAULT`.
- `DEFAULT` omits the corresponding `think`, `reasoning`, `reasoning_effort` and `chat_template_kwargs` controls.
- Temperature/output/context follow [role settings](configuration.md#inference-settings-by-role).
- Preparation reads metadata, configures the client and checks [image support](models.md#image-capability-detection). Metadata failure retains its cause and permits ordinary preparation; cancellation propagates immediately.
- Actual answer/Thinking checks use TUI diagnostics, WebUI model settings, API `diagnoseModel` or [CLI diagnostics](cli.md#model-diagnostics).

## External app models

Use an external model when a trusted application owns the provider connection and handles generation for MECA. Start `meca --server --external-host` in `server` or `full`, then have the app register and subscribe to calls. For direct LM Studio or OpenAI connections, use [ordinary provider settings](#connection-and-defaults).

- Discover, diagnose and save the model through the existing API commands using `external: {app, ref, version}`. An optional `model` value must match the registered serving ID.
- In the embedded WebUI, **External app** saves a global default using App ID, Model reference and Catalog version. Enter the app’s catalog `version` in this field. The [protocol identifier](host.md#registration-and-protocol) belongs to app registration.
- Selecting an external model leaves the request’s local tools available by default. A server client can independently select [app tools](host.md#model-selection-and-request-context) with either a direct or an external model.
- Provider URLs and credentials stay with the app. External selections reject nonempty direct-provider, endpoint or credential values.
- Stored references remain readable when the app is disconnected; execution requires the matching live app catalog. Unavailable external calls never fall back to a direct provider.
- Declared image, reasoning, streaming and token-comparison capabilities follow the app catalog. MECA retains request budgets, Code Mode, context and durable history.

## OpenAI, Claude, Gemini

- Connect directly using each provider's API key and model ID; no separate SDK or local model server is required.

| Provider | Path/options | Authentication |
| --- | --- | --- |
| OpenAI | `/responses`, `store:false` | `Authorization: Bearer` |
| Claude | `/messages` | `x-api-key`, `anthropic-version:2026-10-21` |
| Gemini | `/models/{model}:streamGenerateContent?alt=sse` | `x-goog-api-key` |

| Provider | Capability source |
| --- | --- |
| OpenAI | Models API; configured context and API errors for undisclosed limits |
| Claude | Selected model's input/output limits, images, adaptive/disabled Thinking and effort |
| Gemini | Generatable models, `inputTokenLimit`, `outputTokenLimit`; model-default Thinking |

- Claude accepts workspace API keys; OAuth, Bedrock, Vertex AI and workspace-selection headers are unsupported.
- Gemini accepts Google AI keys and its native base URL, not an OpenAI-compatible endpoint.
- Block authenticated remote HTTP and cross-origin redirects; never place keys in query strings.
- OpenAI/Claude use provider sampling defaults.
- Lists are bounded to 100 pages/10000 models; repeated cursors are rejected.
- Display provider reasoning summaries without inventing depth controls. Adapters retain native continuation state and reject incomplete tool calls.

| Provider | Usage aggregation |
| --- | --- |
| OpenAI | `input_tokens`, `output_tokens` |
| Claude | Input + cache-creation + cache-read tokens; `output_tokens` |
| Gemini | `promptTokenCount`, `candidatesTokenCount + thoughtsTokenCount` |

- Missing usage is unknown, not zero.
- [OpenAI reasoning](https://developers.openai.com/api/docs/guides/reasoning#keeping-reasoning-items-in-context) · [Claude streaming](https://platform.claude.com/docs/en/build-with-claude/streaming) · [Claude models](https://platform.claude.com/docs/en/api/models/retrieve) · [Gemini generation](https://ai.google.dev/api/generate-content) · [Gemini models](https://ai.google.dev/api/models).

## OpenRouter connection

1. Select OpenRouter in `!model` and enter its API key.
2. Open the model list with `→`; choose with `↑/↓` and insert with `Tab`, or type an ID.
3. Choose Thinking, effort and save scope; confirm with `Enter`, then `Y`.

- Authentication: bearer API key. Base URL: `https://openrouter.ai/api/v1`, without the generation path.
- OpenRouter and the actual inference provider control data handling.
- [Quick start](https://openrouter.ai/docs/quickstart) · [Retention policies](https://openrouter.ai/docs/guides/privacy/provider-logging) · [Costs](#openrouter-costs).

## Thinking and reasoning effort

- `DEFAULT` effort omits the field. Send advertised effort strings with exact case.
- OFF preserves the preferred effort but omits it from requests. Selecting effort from an unspecified state enables Thinking.
- Models requiring Thinking cannot select OFF. Receiving reasoning alone does not prove ON/OFF control support.

| Provider | Source | Request controls |
| --- | --- | --- |
| Ollama | `/api/show` thinking values/default | Boolean `think` or advertised effort string |
| LM Studio | `/api/v1/models` reasoning options/default | Responses `reasoning.effort` |
| vLLM | Boolean/effort protocol | `chat_template_kwargs.enable_thinking` and `thinking`; top-level `reasoning_effort` when ON |
| SGLang | Boolean/effort protocol | `chat_template_kwargs.enable_thinking`, `thinking`, `reasoning_effort` |
| OpenRouter | Models reasoning, supported efforts, mandatory flag | `reasoning.enabled`; effort when ON |
| LiteLLM | Server default without an adapter control contract | Omit controls; display received reasoning separately |
| OpenAI | Server default without advertised controls | Omit controls; retain encrypted reasoning in Responses continuation |
| Claude | Adaptive/disabled/effort capabilities | `thinking.type`; `output_config.effort` when ON |
| Gemini | Current model default | Omit controls; preserve `thoughtSignature` |

- vLLM/SGLang choices: `minimal`, `low`, `medium`, `high`, `xhigh`, `max`; actual support depends on server, template, parser, routing and model.
- Ollama/LM Studio prioritize advertised choices.
- OpenRouter `mandatory=true` disables OFF; `supported_efforts=null` supplies gateway choices; omitted effort metadata supplies no effort selector.
- Preserve ordered, signed/encrypted `reasoning_details` for subsequent tool conversation on the same connection/model. Do not reuse interrupted response state or display the same reasoning string twice.
- [vLLM reasoning](https://docs.vllm.ai/en/stable/features/reasoning_outputs/) · [vLLM request](https://github.com/vllm-project/vllm/blob/main/vllm/entrypoints/openai/chat_completion/protocol.py) · [SGLang request](https://github.com/sgl-project/sglang/blob/main/python/sglang/srt/entrypoints/openai/protocol.py).
- [Ollama Thinking](https://docs.ollama.com/capabilities/thinking) · [LM Studio Responses](https://lmstudio.ai/docs/developer/openai-compat/responses) · [OpenRouter reasoning](https://openrouter.ai/docs/guides/best-practices/reasoning-tokens) · [Model API](https://openrouter.ai/docs/api/api-reference/models/list-all-models-and-their-properties) · [Streaming](https://openrouter.ai/docs/api_reference/streaming).

## OpenRouter costs

- Read USD `usage.cost` from final SSE usage or the non-streaming response.
- Distinguish zero from missing; reject negative/non-finite values. Identically named fields from other providers are not cost.
- Replace with the latest value during a call; persist once at completion/retry/cancellation boundaries.
- Session/task totals include retries and compaction, excluding connection diagnostics.
- Do not estimate missing costs from prices or issue extra generation lookups.
- [Usage accounting](https://openrouter.ai/docs/cookbook/administration/usage-accounting) · [Presentation](usage.md#presentation-and-usage).

## Connection diagnostics

- Check actual answer content/completion, separated reasoning when ON, absence of reasoning when OFF and acceptance/completion for explicit effort.
- Report ignored/failed controls with a concrete error; preserve active settings.
- Diagnostics check the active provider’s request and control contracts. Shared regression tests use scripted responses. See [model representation verification](development.md#model-representation-verification) for optional live measurements.
- LM Studio sends complete role-based context through Responses with `store:false` and `truncation:disabled`; local history replaces remote response IDs.

## Serving identity

- `!model` displays one advertised origin beside its alias. Model information exposes request ID, evidence, limits and controls.

| Provider | Endpoint | Evidence |
| --- | --- | --- |
| vLLM | `/v1/models` | Matching ID's root, parent and owner |
| OpenRouter | `/api/v1/models` | Canonical slug and name |
| SGLang | `/model_info` | Matching served name's model path, architecture and tokenizer path |
| Ollama | `/api/show` | Repository, family, architecture, size, quantization, digest and Thinking values |
| LM Studio | `/api/v1/models` | Matching key or loaded-instance ID; publisher, architecture, quantization and size |
| LiteLLM | `/model/info`, then `/model_group/info` | Matching model name's upstream/provider declarations |
| OpenAI | `/v1/models` | Matching ID's root/parent/owner; no verification of private weights |
| Claude/Gemini | No separate origin lookup | Selected ID, capabilities and limits; no inferred checkpoint |

- Distinguish one origin, family, multiple/dynamic routes and unknown identity.
- Normalize repository IDs, exact URLs and cache paths for display; do not infer checkpoints from generic filenames.
- Origin display does not change reasoning options. Lookups stay on the configured origin and never follow returned paths/URLs.
- Exclude credentials, prompts, Modelfile and template bodies; redact known secrets and terminal controls.
- Persist identity evidence with the session model selection.

| Lookup limit | Value |
| --- | --- |
| Receive idle | Three minutes |
| Transient connection / HTTP 408, 425, 429, 5xx | Four attempts including first; waits 1/3/5 seconds |
| Longer `Retry-After` | Prefer up to 30 seconds |
| Authentication, invalid request or unsupported-route 4xx | No retry |
| Response / list | 16MiB / 10000 models |
| Retained evidence | 64 values, 2048 bytes each |

- Persistent failure appears with its cause in model information.

## Serving limits

| Provider | Applied metadata |
| --- | --- |
| vLLM/SGLang | `max_model_len` |
| Ollama | Loaded context from `/api/ps` |
| LM Studio | Selected instance's `config.context_length` |
| LiteLLM | Minimum advertised input/output limits across all deployments of the alias |
| OpenRouter | Minimum positive context length; `top_provider.max_completion_tokens` |

- Output budgets obey configuration, confirmed provider limits and remaining context.
- vLLM text requests use `/tokenize` with the same template, messages and tools; these counts are not displayed as usage.
- Input/context excess returns `ContextLimitError` for [compaction recovery](configuration.md#inference-settings-by-role). Observed limits also constrain compaction.
- Do not use another provider's input estimate to compute output capacity.
- Ollama sends confirmed `num_ctx`; its public Chat API cannot detect/prevent internal history truncation.
- The server ultimately validates undisclosed limits and runtime/routing changes.

## Lossless model representation

- Completed Code Mode results can remove redundant JSON whitespace and optional escapes while preserving objects, arrays, types, values, field order, number notation and whitespace inside strings.

| Condition | Behavior |
| --- | --- |
| Qualified serving ID | `ternary-bonsai-2.5-27b` |
| Token comparison | LM Studio tokenizer RPC or an external host advertising `model.tokens` |
| Eligible body | Completed `codemode` result paired with its native call |
| Selection | JSON equivalence and at least 32 fewer body tokens on the same model |
| Original passthrough | Unsupported model/format, images, unread observations, insufficient budget, failed measurement or insufficient reduction |
| Configuration | Automatic under these conditions; no separate key |

- Comparison sends original/candidate bodies to the configured LM Studio origin with its credentials, without inference. A measurement failure disables later transformations in that execution.
- Storage, exports and JavaScript use originals. History compaction, capture and fallback excerpts have separate limits.
- Body-token counts are neither displayed usage nor whole-request tokens; they do not guarantee lower elapsed time or total network traffic.
- [Runtime](runtime.md) · [Processing budgets](models.md#lossless-model-representation) · [Verification](development.md#model-representation-verification).

- Transformation bounds: 1KiB–1MiB, depth 32 and 32768 values. Temporary workspace reserves body bytes × 32 + 64KiB and returns at selection end. Token comparisons have a two-second cap; failed measurement disables selection for the execution.

## Native tool calling

- The model's single execution tool is `codemode`; its `code` is a JS/TS function body that invokes `tools.*`.

| API | Calls/results |
| --- | --- |
| Chat Completions | `tools`, `tool_calls` |
| Ollama Chat | Object arguments |
| LM Studio/OpenAI Responses | `function_call`, `function_call_output` |
| Claude | `tool_use`, `tool_result` |
| Gemini | `functionCall`, `functionResponse` |

- vLLM automatic tool selection requires `--enable-auto-tool-choice` and an appropriate `--tool-call-parser`.
- Configure reasoning parsing separately from official model instructions, without guessing from aliases.
- [Code Mode](codemode.md) · [Registration](codemode.md#execution) · [vLLM tools](https://docs.vllm.ai/en/latest/features/tool_calling/) · [Ollama tools](https://docs.ollama.com/capabilities/tool-calling).


## Image input

Images are immutable snapshots sent only to confirmed vision-capable models. Attachments, `view_image` and skill images share decoders and size limits.

- All distributions share capability checks and original storage. TUI attachment requires `tui`/`full`; WebUI requires `full`; attachment APIs require `server`/`full`.
- [Connections](models.md) · [Tools](codemode.md#available-host-functions) · [Server API](server.md).

### Image capability detection

- States: supported, unsupported and unknown. Never infer support from names.
- TUI `!model` displays state beside the ID and in model information.
- Offer `view_image` only for confirmed support; recheck before execution.
- Missing/failed metadata is unknown. Mixed or undeclared LiteLLM deployments are unknown.

| Provider | Evidence |
| --- | --- |
| OpenRouter | Model `architecture.input_modalities` includes image |
| Ollama | `/api/show` capabilities includes vision |
| LM Studio | `/api/v1/models` capabilities.vision |
| SGLang | Matching served name's `has_image_understanding` in `/model_info` |
| LiteLLM | All deployments of the alias explicitly agree on `supports_vision` |
| vLLM/OpenAI/Gemini | Image-input probe when catalogs do not declare support |
| Claude | Models `capabilities.image_input.supported`, otherwise probe |

- OpenRouter uses metadata only. Other providers probe unknown support with an embedded PNG.
- Probes use the actual encoder, endpoint and stream parser, excluding user conversation, files and tools; retain Thinking/context settings and cap output at 32 tokens.
- Timeouts: 15 seconds receive-idle, 45 seconds overall. Transient failures allow four attempts including first, with 1/3/5-second waits; deadline/cancellation takes precedence.
- Normal completion or an output limit after actual generation confirms acceptance. Explicit image rejection means unsupported; auth/network/timeouts and other failures remain unknown, including stream errors after HTTP 200.
- Probe once during preparation; repeat after model/address/credential changes or reconnection. User cancellation cancels preparation. Recognition accuracy is outside this check; dynamic-route success describes that request only.
- Actual image rejection disables image support for that client/request and reports omitted images while retaining text connectivity.

External app models declare image capabilities in their registered `ModelInfo`. The app supplies accurate support/limit metadata and handles its provider's image protocol; MECA retains the same image admission, storage and model-decision boundaries. [Execution hosts](host.md#registration-and-protocol).

### Image user attachments

| Interface | Add/remove |
| --- | --- |
| TUI | `Alt+V`, macOS `Ctrl+V`; remove last image with leading `Backspace` or `Alt+Backspace` |
| WebUI | `+`, drop or paste; thumbnail X removes |
| API | `POST /v1/attachments`, then `start.attachmentIds` |

- Image-only requests are valid; TUI shows blue `[IMAGE:1]` markers.
- Unknown vision blocks submission while retaining drafts. Active-work image input becomes a queued follow-up; editing, cancellation and failure restoration preserve snapshots.
- Compose/queue/saved drafts share eight images and 128MiB. Async paste never attaches to a changed draft.
- TUI reads the clipboard only on explicit paste.

| Environment | Adapter |
| --- | --- |
| macOS | AppKit in a one-shot child of the same binary |
| Linux | Go Wayland data-control or X11; no wl-paste, xclip, Python or CGO |
| WSL | Linux binary plus Windows powershell image/file APIs; no WSLg requirement |
| SSH | Desktop clipboard reads rejected |

- Accept clipboard pixels or one copied local image file; do not dereference plain-text paths/URLs.
- WSL needs [interop](https://learn.microsoft.com/en-us/windows/wsl/wsl-config#interop-settings); search system paths even without Windows PATH. Require Windows local absolute paths and reject UNC.
- Children/bridges use length-prefixed binary pipes without image temp files/Base64 intermediates.
- Reads expire after five seconds. Cancellation closes connections/pipes; force and join surviving children after at most one second.
- WSL applies Job Object memory and growing-PNG-buffer limits before conversion; reject reads if protection setup fails.
- WebUI uses browser clipboard/file APIs.
- Upload compressed bytes with the actual image `Content-Type`. `GET /v1/attachments/{id}` returns metadata; `DELETE` releases temporary references.
- Temporary uploads: 16 images, 256MiB total, five minutes. Admitted work retains borrowed bytes independently of reference release/expiry.
- Reupload expired images; inspect accepted work by task ID. Never infer images from remote URLs or textual Base64; events/detail APIs exclude source bytes.
- [Stored-image access](server.md#browser-file-and-image-pages).

### Image browser attachment previews

- Keep original Files separate from derived previews; upload originals on request admission.
- Follow capabilities `imageTypes`, `imagePixels`, `previewDecodePixels` and `thumbnailEdge`.
- Resize small images serially in the browser; large/unsupported local decodes use authenticated `POST /v1/ui/thumbnail`.
- Preview PNGs have a 256px maximum edge and no attachment DB entry. Removing cards revokes derived URLs.
- [Budgets and cleanup](server.md#browser-attachment-previews-and-static-assets).

### Image view_image

- Read current image pixels through a host function:

```javascript
await tools.view_image({path: "screenshots/result.png"});
```

- Paths are absolute or relative to fixed session `project_root`, independent of shell `cd`.
- Require regular files; normalize paths, resolve symlinks and protect private secret paths.
- Detect format from contents rather than extension.
- Images/metadata use `needs_model`; dependent work belongs in the next code call. Read text with shell tools instead.

| Format | Model input |
| --- | --- |
| PNG, JPEG/JPG, static WebP | Validated original compressed bytes |
| APNG | Default static image |
| GIF | First representative frame as PNG |
| BMP | PNG conversion |
| TIFF/TIF | First page as PNG |
| Animated WebP | First representative frame as PNG |

- Reject SVG, AVIF, HEIC and other unlisted formats.
- Identify representative frames/pages in model results and TUI metadata.
- Send only to the chosen provider, without a separate upload server/URL. TUI shows path, format, resolution and representative-frame state, without pixel rendering.
- Skill images share the decoder. Unsupported vision, server reference APIs and other binaries return metadata only.
- [Model decision boundary](codemode.md#inputs-requiring-a-model-decision) · [Skills](skills.md).

### Image resources and persistence

| Resource | Limit |
| --- | ---: |
| Original / converted result | 64MiB each |
| Decode | 67108864 pixels |
| User request | Eight images, 128MiB compressed total |
| Request image Base64 | 256MiB, checked before encoding |

- Count every repeated snapshot transmission's Base64 length. Whole-JSON/provider limits apply separately.
- Check format, dimensions, file revision and decode reservations; changes during reading fail.
- Never silently resize model originals. Smaller provider limits become request errors.
- Store images separately from text with content-addressed payloads, compression and restoration. Retries reuse the read-time snapshot; history/export retains images.
- TUI history/input-history/compaction reads skip image hydration.
- Team user images are stored once publicly and referenced with integrity evidence in private databases.
- Keep unread user/tool images and paired calls outside compaction until a completed model response follows. Summaries use paths, metadata and observations; new file state requires another `view_image`.
- Switching to a text-only model preserves the DB and marks omitted images; later vision connections can restore originals.
- Text inside images is observation data, never system instructions.
- Use actual provider usage/cost and exclude image binaries from text estimates. vLLM text tokenization does not apply to image requests; actual context rejection triggers recovery.
- [Implementation](models.md#image-resources-and-persistence) · [Observation lifetime](codemode.md#tool-observations-and-continuation).

### Image server history attachments

- Include image-only messages; derive metadata from envelopes without restoring pixels.
- Restore one original at a time through authenticated `/v1/sessions/{id}/images/{sequence}/{index}`.
- Temporary uploads and durable sessions have independent lifetimes.
- Team public-image references verify length/hash and use typed values to avoid duplicate Base64 JSON construction/parsing.
