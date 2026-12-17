# Execution modes, Swarm board and model connections

Choose **Single**, **Team** or **Swarm** for each conversation. If you installed an earlier build of this release, run `meca upgrade` to get the mode selection and first-message fixes.

## Choose a mode before the first message

- In the terminal, `!mode` and `!config` show all three choices, even on narrow screens. Use the arrow keys to select a mode, then press **Enter** to save or **Esc** to cancel.
- In the WebUI, select a workspace and open **Settings → Execution**. Saving a mode change creates the conversation if needed and keeps your draft. The status line below the composer shows the active mode beside memory usage.
- The WebUI keeps the empty-chat prompt from reappearing during the first submission. The reply stays visible as streaming ends and saved history takes over.

## Coordinate work in the current conversation

- **Single** runs one agent. **Team** starts two equal peers who coordinate changes in the same workspace. Switching between these modes during a task affects the next request.
- **Swarm** delegates two to eight assignments per request to private Single or Team sessions. The parent reports the combined result. Children share an initial skill catalog and can read additional instructions as needed.
- Set the global Swarm concurrency limit from 1 to 8 while Swarm is selected. The default is four sessions. Changes apply to new requests.
- Enter or leave Swarm while the conversation is idle. Stopping a request cancels active children and preserves file changes already made.

## Follow the Swarm board

The board sits above the parent conversation in the terminal and WebUI. Assignments and activity scroll independently, with up to five visible rows each. Completed assignments fold into a count. Select a row to read the parent’s instructions in Markdown.

Each view retains up to 48 recent updates for the current batch. Scroll back to pause following. In the terminal, press **F2** to focus the board, **Tab** to switch lists and **End** in activity to follow the latest update. In the WebUI, select **Follow latest**.

## Connect a model

- Select **Unsloth Studio** in `!model`. The default endpoint is `http://127.0.0.1:8888/v1`. Supply an API key if required and select the exact ID served by Studio.
- For **OpenRouter**, choose Standard (Balanced), Fastest (Nitro) or Cheapest (Floor) above the model ID. MECA preserves the routing choice when you reopen settings.
- Find models with several parts of an ID in any order, such as `deepseek flash 1214`.

## Tools, history and API clients

- MCP tool search matches input field names and descriptions. MECA masks registered secrets inside structured MCP responses, including escaped JSON strings.
- `meca resume` searches conversation titles, paths and session IDs. The terminal reuses rendered Markdown where possible during streaming, including documents with reference links.
- Large Code Mode results share storage across messages and events. Expand an entry to inspect its original content.
- API clients should keep the assignment title from the initial snapshot or replacement batch when applying status updates. Reload the snapshot if a revision is missing. See the [server contract](https://github.com/keonho-kim/m.e.ca/blob/main/docs/server.md#common-commands).

## Run WebUI checks from source

The Chromium test suite uses locally installed Chrome Stable when available. CI and runs with `PLAYWRIGHT_BROWSERS_PATH` use Playwright-managed browsers. The first run needs network access if a required browser is missing. This change does not affect MECA's browser tool.

## Upgrade existing installations

Stop MECA, back up `~/.meca` and run `meca upgrade` with at least 1 GiB free on the state filesystem. The installer migrates supported sessions to one stored execution mode per conversation and preserves titles and pins. Conflicting mode settings stop the affected migration.

Cancellation rolls back the open database transaction. Completed migrations and a published executable can remain in place. Check the reported failure before retrying.

[Conversation controls](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md) · [Model setup](https://github.com/keonho-kim/m.e.ca/blob/main/docs/configuration.md) · [Upgrade and recovery](https://github.com/keonho-kim/m.e.ca/blob/main/docs/cli.md#upgrade)
