# Terminal and WebUI

Open a project with `meca [path]`. Choose `!model` to [connect a model](configuration.md#model-connections), then enter a request. Use a model and endpoint that support tool calls.

## Commands and keyboard

Type `!` to find a command or `#` to choose a skill. Use the arrow keys to move through suggestions. Enter selects a command and Tab inserts it.

| Command | Action |
| --- | --- |
| `!model` | Choose a provider, model and reasoning settings |
| `!mcp` | [Add or manage MCP servers](configuration.md#mcp-servers) |
| `!language` | Choose the interface language |
| `!dir [path]` | Browse files and select references |
| `!skills` | Browse and preview [skills](skills.md) |
| `!team` | Toggle team mode for the next request |
| `!compact` | Compact an idle conversation |
| `!new` | Start another conversation in this project |
| `!quit` | Exit |

## During a task

- Press Enter to send and Shift+Enter for a new line. While MECA is working, Enter steers the current request at the next safe point. Tab queues a follow-up. Messages with images join the queue.
- Use Shift+Up or Shift+Left to edit the last queued request. Enter saves it, Esc cancels the edit and Ctrl+Backspace deletes the item.
- Esc closes the foreground menu or stops active work. Completed changes remain in place. Check the result before retrying a command.
- Ctrl+G toggles **Fold thinking** during a single-agent conversation. It changes what you see. Model reasoning is configured separately in `!model`.
- Ctrl+O toggles tool output. Page Up and Page Down scroll the conversation. MECA loads large originals as you read them.

## Files and images

In `!dir`, use arrows to navigate, Space to select and Shift+Tab to switch focus. File references supply paths. The agent reads the content it needs.

Attach a clipboard image with Alt+V or Ctrl+V on macOS. Image input requires a compatible model. Inspect attachments before sending them to a remote provider.

## Team mode

Turn on `!team` for work that can be divided into independent parts. Two agents start together and can invite others. They share files and public discussion while keeping separate working contexts. [Team execution](../SYSTEM.md#team-execution)

## Web interface

Start `meca /path/to/project --server --ui` using `full`. Open [the local WebUI](http://127.0.0.1:8787/ui/) and sign in with the server token. Use the printed URL if the server has a different address.

Choose a workspace and conversation in the sidebar. Use the header tabs for chat, files and skills. Open Settings to choose a model, manage MCP servers or change execution settings.

### WebUI commands and settings

| Command | UI |
| --- | --- |
| !model | Settings → Model |
| !mcp | Settings → MCP servers |
| !team | Composer team toggle / Execution settings |
| !language | Header language menu |
| !dir [path] | Files tab |
| !skills | Skills tab / plus menu |
| !compact | Idle-conversation compaction |

Closing the browser leaves accepted tasks running. Reconnect to the same workspace to review results. Unsent drafts and queued browser input belong to the open page. If the server restarts, sign in with the new token.

[Server access](server.md#authentication-and-network) · [Configuration](configuration.md) · [Automation](cli.md)
