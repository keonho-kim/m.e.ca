# Image input and viewing

Images are immutable snapshots sent only to confirmed vision-capable models. Attachments, `view_image` and skill images share decoders and size limits.

- All distributions share capability checks and original storage. TUI attachment requires `tui`/`full`; WebUI requires `full`; attachment APIs require `server`/`full`.
- [Connections](model-connections.md) · [Tools](tools.md#tool-catalog) · [Server API](server.md).

## Capability detection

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

## User attachments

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
- [Stored-image access](webui-api.md#file-and-image-pages).

## Browser attachment previews

- Keep original Files separate from derived previews; upload originals on request admission.
- Follow capabilities `imageTypes`, `imagePixels`, `previewDecodePixels` and `thumbnailEdge`.
- Resize small images serially in the browser; large/unsupported local decodes use authenticated `POST /v1/ui/thumbnail`.
- Preview PNGs have a 256px maximum edge and no attachment DB entry. Removing cards revokes derived URLs.
- [Budgets and cleanup](webui-api.md#attachment-previews-and-static-assets).

## view_image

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

## Resources and persistence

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
- [Implementation](optimization-strategies.md#images-and-previews) · [Observation lifetime](tools.md#observations-and-continuation).

## Server history attachments

- Include image-only messages; derive metadata from envelopes without restoring pixels.
- Restore one original at a time through authenticated `/v1/sessions/{id}/images/{sequence}/{index}`.
- Temporary uploads and durable sessions have independent lifetimes.
- Team public-image references verify length/hash and use typed values to avoid duplicate Base64 JSON construction/parsing.
