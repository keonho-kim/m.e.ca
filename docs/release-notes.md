# Usage and throughput across Single, Team and Swarm

The terminal and WebUI now include Team peers and Swarm children in the parent request’s token counts, throughput and reported cost. The status line shows conversation totals. The completion summary covers the current request, including retries and context compaction.

**Upgrading an existing installation?** Stop MECA, back up `~/.meca` and run `meca upgrade`, even if you installed an earlier build with today’s tag. Keep at least 1 GiB free on the state filesystem. The installer updates supported session databases so they can preserve partial Swarm costs.

## Read the counters

- Live TPS combines recent output rates across active calls. A dash means there is no recent measurement. Some providers report usage only at completion.
- Final TPS divides output tokens by the time at least one model call was active. Overlapping calls count once. Time spent only waiting for a slot, running tools or backing off between retries is excluded.
- Open `!config` to inspect token counts, cache activity, reported charges and time to first output.
- A trailing `+` marks a subtotal when only some calls reported a cost. A reported zero means free. MECA leaves missing prices unknown. OpenRouter, LiteLLM and external hosts can supply charges.

## Choose a mode and follow delegated work

- In the terminal, open `!mode` or `!config` and use the arrow keys to select Single, Team or Swarm. All three choices remain available on narrow screens.
- In the WebUI, choose **Settings → Execution** before sending the first message. Saving preserves the draft, and the first reply stays visible when saved history takes over.
- Team runs two equal peers. Swarm delegates to Single or Team sessions. Change the Swarm concurrency limit from 1 to 8 while Swarm is selected. Enter or leave Swarm while idle.
- The Swarm board keeps assignments and activity above the conversation. Select an assignment to read its instructions. In the terminal, press **F2** to focus the board, **Tab** to switch lists and **End** to follow activity.

## Connect a model

- Select **Unsloth Studio** in `!model`. The default endpoint is `http://127.0.0.1:8888/v1`. Supply an API key if required and select the exact ID served by Studio.
- For **OpenRouter**, choose Standard (Balanced), Fastest (Nitro) or Cheapest (Floor). Search model IDs using terms in any order, such as `deepseek flash 1214`.

## API clients

Replace displayed conversation totals with each `statistics.sessionUsage` snapshot, including after reconnecting. It already includes the current request. Use `statistics.usage` for the request alone. A progress event can carry aggregate statistics without per-call usage.

[Usage counters](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md#reading-the-counters) · [Server contract](https://github.com/keonho-kim/m.e.ca/blob/main/docs/server.md#common-commands) · [Upgrade and recovery](https://github.com/keonho-kim/m.e.ca/blob/main/docs/cli.md#upgrade)
