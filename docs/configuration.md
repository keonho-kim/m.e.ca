# Configuration and conversation storage

Settings, conversations, skills and model credentials live in `~/.meca` and are shared by all distributions. Server-specific files are created when needed.

| Path relative to `~/.meca` | Contents |
| --- | --- |
| `config.toml` | Language, default model, role inference, loop/compaction budgets and TUI preferences |
| `prompts/single/`, `prompts/team/` | Execution-profile instructions |
| `sessions/` | Project conversations and private team databases |
| `credentials.db` | Encrypted model API keys |
| `credential-keys/keys.db` | Versioned encryption keys |
| `server.token` | Default server token; override with `--token-file` |
| `server-requests/<project-scope>/requests.db` | Admission digests, sessions and terminal states |
| `logs/` | Diagnostic logs; level selected by `MECA_LOG_LEVEL` |
| `skills/<name>/SKILL.md` | Personal skills |

- Saves update only selected fields in the latest configuration file.
- Supply listen, protocol, TLS, Host and Origin through [startup options](server.md#startup).
- `server` preserves `[ui]` settings without applying terminal presentation. Use `setModel`/`setSettings` for model, language and conversation team selection.
- [Diagnostics](diagnostics.md) · [Skills](skills.md) · [Bundled files](skills.md#bundled-distribution-and-initialization).

## Interface language

- `language`: `"auto"` (default), `"en"`, `"ko"`, `"zh-CN"`, `"ja"`, `"fr"`, `"de"`, `"es"` or `"pt-BR"`; reject other values.
- WebUI supports English, Korean, Simplified Chinese, Japanese, French, German, Spanish and Brazilian Portuguese. Automatic selection uses the first supported entry in the browser’s ordered language preferences, then English.
- TUI supports the same eight languages. Automatic terminal selection follows the host locale and falls back to English. Chinese locales select Simplified Chinese; Portuguese locales select Brazilian Portuguese.
- Explicit language overrides the system locale.
- Command names and syntax are identical across languages. Presentation labels and measurements are localized; user/model content, code and paths remain literal.
- TUI `!language` applies immediately and to later conversation selection. Server/WebUI `setSettings.language` updates subsequent API state.
- Direct file changes apply after restart. Model responses follow the user's request.
- [Automatic selection](usage.md#interface-language).

## TUI Thinking presentation

```toml
[ui]
auto_collapse_thinking = false
```

- Default `false`; controls folding of live and completed Thinking.
- `Ctrl+G` updates only this global field; new conversations, restoration and restart reuse it.
- Generation and source storage remain independent. [Thinking controls](usage.md#thinking).

## Reusing model connections

- Session selection takes precedence over the global model.
- Direct-provider `[model]`: `provider`, `endpoint`, `name` (serving ID), `credential_ref`, optional `thinking` and `reasoning_effort`.
- App-provided models store the serving ID in `[model].name` and the stable `app`, `ref` and catalog `version` in `[model.external]`. Omit direct provider, endpoint and credential fields. MECA stores optional reasoning controls separately from the app’s provider credentials.
- Start the server with `--external-host` and connect the matching app to use its saved model. The flag, live connection ID and preparation tickets are process state. App tools are selected per request through [`start.hostContext`](host.md#model-selection-and-request-context).
- API key bodies are stored only in encrypted `credentials.db`.
- TUI `!model` saves for the current conversation or globally. WebUI model settings save the global default; conversations without overrides adopt it on their next request.
- Restoring connections rechecks identity, capabilities and effort metadata. Omitted Thinking uses server defaults.

| Persistence outcome | Connection behavior |
| --- | --- |
| Confirmed commit | Apply the stored connection even if cancellation was requested |
| Confirmed rejection | Keep the existing connection |
| Unknown outcome | Disconnect and require reconnection |
| Session commit succeeds, global save fails | Keep the session connection and report global failure |

- [Model connections](models.md).

### API key encryption and recovery

- Encryption: AES-256-GCM in `credentials.db`.
- Key store: immutable version records in `credential-keys/keys.db`, 4096-byte pages, maximum 16MiB.
- Installation verifies atomic creation, persistence, lookup and permissions through the actual adapter.
- The same local store supports macOS, Linux, WSL, SSH and containers.
- State/key directories use `0700`; both databases use `0600` and belong to the execution account.
- Access to the whole state directory permits decryption because the key DB contains the encryption keys.
- Back up both databases together after stopping MECA. A complete `~/.meca` backup can restore on another device.

| Condition | Action |
| --- | --- |
| Restore | Restore both databases, permissions and ownership |
| Rotate keys | Retain old records for historical backups |
| Lose required key and backup | Re-enter API keys |
| Permission/ownership error | Inspect the reported directory/database |
| Write failure | Check free space, permissions and filesystem support |
| Process dies during key write | SQLite journal recovery runs on next access |

- `meca uninstall` removes local API keys and encryption keys. [Removal and mount recovery](cli.md#uninstall).

## Inference settings by role

- Roles use `[agent]`, `[compaction]` and `[diagnostics]`; omitted fields use defaults. Direct edits apply after restart.

```toml
language = "auto"
context_length = 262144
# thinking = true or false: global preference; omit for the server default.

[agent]
thinking = "inherit"
temperature = 1.0
max_output_tokens = 0

[compaction]
thinking = "off_if_supported"
temperature = 0.2
max_output_tokens = 0
keep_recent_tokens = 20000
max_summary_bytes = 16777216
max_input_bytes = 16777216

[diagnostics]
thinking = "inherit"
temperature = 0.2
max_output_tokens = 12800
```

| Role | Purpose | Temperature | Default output limit |
| --- | --- | ---: | ---: |
| agent | Tools, conversation and final answer | 1.0 | 75% of effective context |
| compaction | Conversation summary | 0.2 | 7% of effective context |
| diagnostics | Connection, Thinking and effort checks | 0.2 | 12800 tokens |

- `temperature`: finite 0–2; explicitly configured zero is transmitted when supported.
- Wire fields: Ollama `options.temperature`; compatible Chat and LM Studio Responses `temperature`; Gemini `generationConfig.temperature`.
- OpenAI/Claude use provider sampling defaults without a temperature field.
- `max_output_tokens`: 0–1073741824. Positive values are manual caps; zero uses rounded-down 7% for compaction and 75% for agent/diagnostics.
- `context_length` covers model input and output together; `max_output_tokens` caps one generation. Increasing the output cap requires enough context for the selected input and does not require the model to use the full cap.
- Provider limits and remaining context clamp output. Input that fills or exceeds the effective context triggers context recovery or an error.
- Agent and compaction accept `thinking="inherit"` or `"off_if_supported"`. Inherit preserves the selected model's Thinking/effort. The off policy disables Thinking and omits effort only when the connection confirms OFF support; it never mutates the saved selection. Diagnostics choose ON/OFF/effort explicitly for their probes and apply their configured temperature/output limits.
- Diagnostics compare actual ON/OFF/effort behavior through `!model` or `meca --diagnose`.
- Pre-generation context rejection allows one recovery for HTTP 400/422 token-budget rejection or a context-limit code:
  1. Stop the current decision and compact prior history.
  2. Reduce recent-source retention according to confirmed output reservation.
  3. Rebuild context from the summary and recent messages; resume with the original output setting.
  4. Report repeated rejection or absence of compactable history.

## Execution budgets

Tools and commands execute directly. Request and process budgets retain their own admission and cleanup rules. [Execution boundaries](execution-boundary.md).

```toml
[loop]
max_model_calls = 1024
max_seconds = 14400
max_model_seconds = 600
max_context_bytes = 268435456
max_argument_bytes = 268435456
```

| Budget | Scope |
| --- | --- |
| `max_model_calls` | Model attempts and compaction within one request |
| `max_seconds` | Request deadline; tools receive it, model/compaction completion checks it at the next boundary |
| `max_model_seconds` | Consecutive receive-idle time, reset on data |
| Tool calls | Counted in history. The loop has no separate request-wide tool count cap. Each [Code Mode call](codemode.md#resource-limits) has its own limits. |
| Teams | Participants share call and deadline budgets |

- Completion, exhaustion, errors and inability to proceed retain actual results and termination reasons. Incomplete answers identify blockers and required user input.

## Prompts and compaction

```text
~/.meca/prompts/
  single/
    system.md
    compaction.md
  team/
    system.md
    compaction.md
```

- `system.md` defines intent, scope, technology selection, communication and completion. Unspecified choices favor a safe, maintained foundation that meets the project's constraints.
- The single and team prompts direct the agent to publish a **Preflight Summary** immediately before each planned batch of code changes. It covers scope, planned changes, impact and considerations in the user's language. The agent proceeds without waiting for confirmation. Read-only tasks skip the report. This is a prompt instruction. Tool execution proceeds even if the model omits the summary.
- `compaction.md`: intent, agreements, actual results and pending decisions.
- Project instructions: root `AGENTS.md`. Engineering guidance comes from the architecture, backend, frontend and design skills. Collaboration guidance: team system prompt.
- Tool specifications come from the [Code Mode catalog](codemode.md#code-and-tool-contract).
- Ordinary startup publishes missing files; each request rereads edited prompts. `install`/`upgrade` refresh bundled prompts and skills. Review [skill ownership and backups](skills.md#bundled-distribution-and-initialization) and keep personal instructions separately.
- [Lossless JSON representation](models.md#lossless-model-representation) is automatic under its support conditions and has no configuration key. It is distinct from history compaction.
- Automatic compaction starts when the next request reaches 75% of the effective context window: 196608 tokens for a 262144-token window.
- Use actual vLLM text tokenization when available; otherwise extend the latest usage/estimate with newly added context estimates.
- Persist the summary, then reconstruct context from it and post-boundary source history.
- `keep_recent_tokens` controls retained source; `max_input_bytes`/`max_summary_bytes` control compaction bytes. Generation retains its assigned output budget.
- `!compact` compacts an idle conversation with the current model, without automatic threshold/recent-retention rules. It reports no new history before calling the model.
- Manual compaction preserves unread images/observations, their calls, current instructions, actual results, native call/result relationships and the original DB. Team participants manage their own contexts.
- Use the summary on the next request. Required content exceeding budget or failed compaction preserves originals and reports an error.
- [Continue observations](codemode.md#tool-observations-and-continuation).

## Session storage and restoration

Explicit installation and `meca upgrade` remove the retired execution setting and apply supported database revisions. Ordinary startup preserves unsupported configuration and reports an error.

- User databases: `sessions/<project-key>/<session-id>.db`; private team records: `.team/<user-session-id>/` under the same project.
- Persist conversations, Thinking, results, usage and resumption state. Large originals use compression/references.
- Back up the complete related session directory, including teams, after stopping MECA. Credential backups require both databases.
- Deleting a conversation removes its owned team records while preserving project files.
- Resume from stored state and observed partial effects; never replay effects automatically.
- Current session compatibility schema is 29. `schema_revisions` records required additions within that version; ordinary opening rejects missing or changed revisions. `meca upgrade` runs registered migrations in the new executable and applies pending revisions even when its release is already installed. Schema 28 advances to 29, including private team databases. Each database change is atomic; rerun `meca upgrade` after resolving a stopped batch.
- Reject unsupported formats with originals preserved; ordinary startup never silently migrates a session.

- Process reservation policy and `MECA_MEMORY_BUDGET_MIB` belong to the [memory guide](memory.md#resource-ownership); acceptance limits below are separate.

## Body limits

- Only defined TOML keys, types and ranges are accepted. Byte acceptance is separate from model tokens, display excerpts and memory reservations.

| Body | Limit |
| --- | ---: |
| Project instructions, prompts, compaction input and summary | 16MiB each |
| Model response, execution context and arguments | 256MiB by default |
| Nested JSON storage event | 512MiB |
| Server native control / input text | 17MiB / 16MiB |
| One image | 64MiB and 64M pixels |

- Responses count answer, Thinking, native state and completed calls before appending.
- The 256MiB limit also covers OpenAI/Claude/Gemini frames and continuation state.
- Reject image Base64 that alone exceeds the request limit before conversion.
- Paths, IDs, enums and collection sizes have separate limits.
- [Server limits](server.md#events-reconnection-and-lifetimes) · [Images](models.md#image-input).

## Image capability state

- Connection and reconnection verify vision through metadata or a small image request and retain the evidence in the session model selection. [Formats, state and limits](models.md#image-input).
