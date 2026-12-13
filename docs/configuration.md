# Configuration and recovery

Use `!model` in the terminal or Settings in the WebUI to choose a provider and save a default model. A conversation can have its own selection. Choose the interface language with `!language`.

## Model connections

Enter a base URL without a generation path. Supply an API key if the provider requires one, then select the model by its serving ID. For local models, start the provider first and confirm the loaded context size.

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

Tool use requires native tool calling. Images require image input support. Reasoning controls depend on the selected model and provider. Folding Thinking in the terminal only changes its display.

To use a registered application's model, follow [external host setup](host.md#model-selection-and-request-context).

## MCP servers

Open `!mcp` in the terminal or WebUI. Choose **Add MCP server** or open **MCP servers** to inspect and edit an entry. In the terminal, Right or Enter opens an item and Left or Escape goes back.

1. Choose STDIO for a local command or Streamable HTTP for a remote endpoint. You can also search the registry or import one JSON definition.
2. Choose a name and scope. A project entry is available in that project. A global entry is available across projects. Use distinct names for [direct tool selection](codemode.md#mcp-tools).
3. Check the command or URL before saving. Enabled servers can run code and receive task data automatically. Enable Roots or Sampling only when the server needs the project path or access to model generation.
4. Open the saved server, test the connection and select `tools/list` to inspect its tools. Use the returned cursor to fetch another page. Paging an already displayed response does not repeat the operation.

Example HTTP import

```json
{"name":"learn","scope":"project","transport":"http","target":"https://learn.microsoft.com/api/mcp"}
```

HTTP requires HTTPS except on loopback. Use the secret field for a bearer token or `{"auth":"oauth"}`. For interactive authorization, open the displayed link and paste the complete redirect URL into the pending prompt. The default redirect is `http://127.0.0.1:49152/callback`. MECA does not open a callback listener.

STDIO starts in the project directory on the MECA host. Supply arguments as a JSON array of strings. Enter the environment variable name in the STDIO form and its value in the secret field. Leaving a secret blank preserves it. Clear or replace it when changing destinations.

## Resource limits

Edit `~/.meca/config.toml` while MECA is stopped. Restart for changes to take effect. These examples show the default context and output settings.

```toml
context_length = 262144

[agent]
max_output_tokens = 0
```

The context includes both input and output. Zero selects automatic output sizing. Set a positive output limit below the available context to reserve room for input. The serving endpoint can impose smaller limits.

- `[compaction]` controls summarization and `[diagnostics]` controls connection checks.
- `[loop]` controls request limits, including `max_model_calls`, `max_seconds` and `max_model_seconds`. The last setting measures model receive inactivity.
- `MECA_MEMORY_BUDGET_MIB` controls the process reservation budget. It defaults to 512 MiB. For example, run `MECA_MEMORY_BUDGET_MIB=1024 meca` to allow more work on a machine with available RAM. [Memory and context](../SYSTEM.md#resource-ownership)

## Local state

| Path relative to `~/.meca` | Contents |
| --- | --- |
| `config.toml` | Language, default model, role inference, loop/compaction budgets and TUI preferences |
| `prompts/single/`, `prompts/team/` | Execution-profile instructions |
| `sessions/` | Project conversations and private team databases |
| `credentials.db` | Encrypted model API keys |
| `credential-keys/keys.db` | Versioned encryption keys |
| `server.token` | Default server token, configurable with `--token-file` |
| `server-requests/<project-scope>/requests.db` | Admission digests, sessions and terminal states |
| `logs/` | Diagnostic logs, with level set by `MECA_LOG_LEVEL` |
| `skills/<name>/SKILL.md` | Personal skills |
| `mcp/servers.json` | MCP registrations, with secrets stored separately |

### API key encryption and recovery

Stop MECA and back up the entire `~/.meca` directory. Keep `credentials.db` and `credential-keys/keys.db` together. Anyone with both can decrypt the saved credentials.

Restore files under the account that runs MECA. Use private directories (`0700`) and database files (`0600`). If a required encryption key is lost and no backup exists, re-enter the affected credentials.

Run `meca upgrade` for supported database migrations. Keep personal instructions in project `AGENTS.md` or [separate skills](skills.md). Installation and upgrade refresh bundled prompts and skills.

## Troubleshooting

- **Model unavailable** — Run `meca --diagnose` in `tui` or `full`. Check the endpoint, model ID and credentials.
- **MCP connection failed** — Check the executable or URL and authentication. Reconnect after a transport failure. Inspect any partial effects before retrying.
- **Storage error** — Check ownership, permissions and disk space. Preserve the original files before attempting recovery.
- **Logs** — Server and CLI diagnostics go to stderr. Terminal logs live under `~/.meca/logs/run-<id>/current.jsonl`. Set `MECA_LOG_LEVEL=debug` for more detail. Remove private data before sharing reports.
