# Terminal and WebUI

Run `meca [path]` for the terminal. For the browser, [start the WebUI](#web-interface). Use `!model` to [connect a model](configuration.md#model-connections) with native tool calling.

## Commands and keyboard

Type `!` for commands or `#` for [skills](skills.md). In the terminal, move through suggestions with the arrow keys. Enter selects a command and Tab inserts it.

| Command | Action | WebUI location |
| --- | --- | --- |
| `!model` | Connect a model and configure reasoning | Settings → Model |
| `!config` | Inspect the session and adjust Swarm concurrency | Settings → Execution |
| `!team` | Toggle a team for the conversation | Composer or Execution |
| `!swarm` | Toggle delegated sessions | Execution |
| `!mcp` | [Manage MCP servers](configuration.md#mcp-servers) | Settings → MCP servers |
| `!language` | Choose the interface language | Header language menu |
| `!dir [path]` | Browse files and choose references | Files tab |
| `!skills` | Browse skill instructions and references | Skills tab or composer menu |
| `!compact` | Summarize the active context of an idle conversation | Composer command |
| `!new` | Start a new terminal conversation | Use the new conversation button |
| `!quit` | Exit the terminal | Close the browser tab to disconnect |

## Execution modes

| Mode | Who handles the request | When to use it |
| --- | --- | --- |
| Single | One agent works in the selected conversation. | A focused change or question |
| Team | Two agents start together and can invite others. They share the project and public discussion while keeping private contexts. | Work that needs ongoing coordination |
| Swarm | A parent delegates assignments to private Single or Team sessions and reports back in the same chat. | Several deliverables or steps with dependencies |

### Team mode

Turn off Swarm before using `!team`. In the terminal, changing Team during a task affects the next request. Peers can inspect the project immediately. To specify a division of work, describe it in the request. For unassigned independent items, the starting peers are prompted to split the list in alternating order. They declare their work before edits and coordinate access to shared files. Conflicting changes can wait until another agent releases the target. Each peer can finish with a plain answer. The last peer reports the combined result. [Team execution](../SYSTEM.md#team-execution)

### Swarm mode

Use `!swarm` in an idle conversation to turn Swarm on or off. The setting persists for that conversation. Leaving Swarm restores its Team preference.

- Turning on Swarm or entering a local command starts no child sessions. Each message sent to the model, including a short question, requires at least two child sessions. This uses additional model calls.
- Describe the outcome and any ordering constraints. The parent chooses the assignments and their modes. Children receive skills named with `#` in your request and can look up more guidance. It can continue a child session for follow-up work.
- The parent delegates two to eight assignments in one batch per request. After all children finish, it reports the results. Send a new request for follow-up work. Each Single or Team assignment uses one session slot. Up to four run at once by default. Adjust [Swarm concurrency](configuration.md#resource-limits) to match available resources. A failed prerequisite blocks its dependents.
- The dashboard shows running, queued, finished and incomplete assignments for the request. Each row shows the assignment, latest activity and any brief progress message. The terminal prioritizes up to four rows. Longer WebUI lists scroll. Both retain a summary after the request ends.
- To leave during a task, stop the request with Esc in the terminal or Stop in the WebUI. Wait for the parent and children to finish stopping, then use `!swarm`. Files already changed remain changed.

## Session information

In the terminal, `!config` shows the session ID, mode, provider and model, input and output tokens, cache reads and writes, generation speed when available, process memory, reserved memory, session database usage, browser availability and enabled MCP servers. Enable `!swarm` before opening `!config` to edit `swarm_concurrency` with Left and Right. The value is read-only while Swarm is off. Press Enter to save or Esc to discard changes.

In the WebUI, `!config` opens execution settings. Turn on Swarm to enable the minus and plus buttons and numeric field. Select **Save** at the bottom right to apply the execution settings. Swarm must be off to edit Team. In both interfaces, the [global limit](configuration.md#resource-limits) applies to new requests and leaves active sessions unchanged. The composer status line shows usage and current work. Cache counts describe provider-reported activity. [Resource limits](configuration.md#resource-limits) explains the separate memory budget.

## During a task

In the terminal, press Enter to send or Shift+Enter for a new line. During execution, Enter steers the current request at the next safe point. Tab queues a follow-up. Messages with images join the queue.

- Shift+Up or Shift+Left edits the last queued request. Enter saves, Esc cancels the edit and Ctrl+Backspace removes the item.
- Esc closes a foreground menu or stops active work. Check for partial effects before retrying.
- Ctrl+G toggles **Fold thinking** in a single-agent conversation. Use `!model` for reasoning settings.
- Ctrl+O toggles tool output. Page Up and Page Down scroll the conversation. Large originals load in pages.

## Files and images

In `!dir`, navigate with the arrow keys, select with Space and switch focus with Shift+Tab. References supply paths. The agent reads the content it needs.

Paste an image with Alt+V or Ctrl+V on macOS. Image input requires a compatible model. Review attachments before sending them to a remote provider.

## Find and manage saved conversations

Run `meca resume` to browse projects and conversations.

| Shortcut | Action |
| --- | --- |
| Ctrl+F | Search by title, project or session ID. Esc clears the filter. |
| Ctrl+R | Rename the selected conversation. |
| Ctrl+P | Toggle its pin. Pinned conversations appear first on the next listing. |
| Ctrl+B | Branch into a separate text conversation. Choose how many completed answers to step back with Up or Down, then press Enter. |

Branching requires a completed answer. A branch carries the summary and visible user and assistant text from the active context, subject to a 16 MiB read budget. It leaves the working files in place. Tool calls, images and charges stay with the original conversation.

## Web interface

Start `meca /path/to/project --server --ui` with `full`. Open the printed URL, normally [the local WebUI](http://127.0.0.1:8787/ui/), and enter the current server token.

- Choose a workspace and conversation in the sidebar. The first request can create a conversation. Search saved messages from the chat header.
- Use Enter to send or steer, Shift+Enter for a new line and Ctrl+Enter or Cmd+Enter to queue a follow-up while a task runs.
- Open **Files** to browse, preview or edit a document. Open the folder tree to navigate or choose a move destination. Preview uses the current draft. Save or discard edits before switching away. If the file changed on disk, review the current version before saving again.
- Open **Skills** to inspect instructions or insert a mention. Use the composer menu to attach images.

### WebUI commands and settings

Press Ctrl+K or Cmd+K in the composer to open the command palette. Choose a skill to preview a linked reference, or choose an MCP server and list tools, resources or prompts. Listing can connect to the server. Inserting a reference keeps the current draft and leaves submission to you.

The [command table](#commands-and-keyboard) lists the corresponding controls. Use `!` and `#` for quick selection.

Closing the tab leaves accepted server tasks running. Reconnect to review saved results. Unsent drafts and queued browser input belong to the open page. After a server restart, sign in with the new token.

[Server access](server.md#authentication-and-network) · [Configuration](configuration.md) · [Automation](cli.md)
