# Swarm progress, recovery and session handoffs

Swarm can share findings before all children finish. As results arrive, the parent can assign follow-up work in free slots, stop an individual child or retry a failed assignment. It can explain failures even when no child succeeds.

**Upgrade existing installations** by stopping MECA, backing up `~/.meca` and running `meca upgrade`. Run it even if you installed an earlier build with today’s tag. Keep at least 1 GiB free on the state filesystem. The installer applies required session database revisions.

## Follow work in Swarm

- The board keeps one activity row per assignment. Each update replaces its status, time and progress. Select a row to read the original instructions and current progress or failure.
- A retry retains the assignment number. A handoff between Single and Team starts a new session and points back to the source assignment. The new session receives the previous objective, report and up to eight observed file paths.
- The parent can inspect and repair the workspace through Code Mode after all children settle. Check for partial changes before retrying a stopped task. Shell commands can change files outside the recorded paths.
- Enter or leave Swarm while idle. In the WebUI, use **Settings → Execution**. The terminal and WebUI share the same concurrency setting.

## Plan for concurrency limits

Swarm starts with at least one assignment. Set the limit from 1 to 16 for new requests. The default is four. Each queued or running Single or Team session occupies one slot. Each request allows 48 assignments including retries, with up to three attempts per board row.

Model calls share four process-wide slots, including at most two for local connections. The parent can wait for a free model slot before reporting. Unrestricted shell commands hold exclusive workspace access while running, so commands from separate children can run sequentially. The model decides how to group assignments and when to share updates.

## Terminal controls

- Press **F1** during a session to see shortcuts for the current screen. Press **F1** or **Esc** to return without changing the draft.
- Open `!mode` and use **Up** or **Down** to choose Single, Team or Swarm. On Swarm, press **Tab** or **Right** to adjust the session limit with **Up** and **Down**. Press **Enter** to save or **Esc** to cancel.
- Press **F2** to focus the Swarm board, **Tab** to switch lists and **End** in Activity to follow the latest update.
- In `!dir`, press **Enter** or **Right** to open a folder. In `!skills`, press **Esc** or **Left** to return from a document to its list.

## Usage and API clients

The terminal and WebUI include Team peers and Swarm children in request and conversation totals. Open `!config` to inspect usage. In the terminal this screen is read-only. Final TPS counts overlapping model time once. A dash means no recent rate is available. A trailing `+` marks partial cost coverage.

API clients should replace totals with each `statistics.sessionUsage` snapshot and use `statistics.usage` for the current request. Apply assignment revisions by ID, retain the original title and use `sourceTask` to identify handoffs. Reload the snapshot on a revision gap.

[Swarm controls](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md#swarm-mode) · [Usage counters](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md#reading-the-counters) · [Server contract](https://github.com/keonho-kim/m.e.ca/blob/main/docs/server.md#common-commands) · [Upgrade and recovery](https://github.com/keonho-kim/m.e.ca/blob/main/docs/cli.md#upgrade)
