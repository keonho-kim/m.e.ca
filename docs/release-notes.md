# Swarm, session management and local credentials

Use `!swarm` to let MECA split a request across private Single and Team sessions. Follow assignments in the current chat and receive a combined report from the parent agent.

## Coordinate work

- The parent can assign up to eight tasks per batch, set dependencies and continue a child session. Two Single sessions can run together. A Team session uses both slots.
- Child sessions share the parent's model-call allowance and coordinate workspace access. A failed prerequisite blocks dependent work.
- Finish or stop the active request before switching Swarm off. Stopping cancels active children and leaves completed file changes in place. Turning Swarm off restores the conversation's Team preference.

## Find conversations and inspect usage

- Run `meca resume` to search, rename, pin or branch a saved conversation. Branching copies text context through a selected answer and leaves project files in place.
- In the terminal, `!config` shows the active mode, model, token and cache usage, generation speed, memory, storage and connected services. Use `!model` to change the model.
- In the WebUI, `!config` opens execution settings. The composer shows session usage and active Swarm assignments. API clients can read `state.swarm`, `state.assignments` and `sessionUsage`.

## Use skills, MCP servers and tools

- Press Ctrl+K or Cmd+K in the WebUI composer to preview linked skill references or browse MCP tools, resources and prompts. Insert a reference without sending the draft.
- Edit STDIO arguments as ordered rows or a JSON array. MCP input requests appear in arrival order. Invalid form responses remain open for correction.
- Code Mode warns the model when selected lookups or failed calls repeatedly return the same result. Persistent repetition can stop the request. Commands that redirect output to the same detected file run separately.

## Protect credentials and upgrade

Set `MECA_CREDENTIAL_KEYRING=1` when saving credentials to protect newly created keys with the OS keyring. Preserve keyring access when moving or restoring state. Database backups alone cannot recover wrapped keys.

Stop MECA, back up `~/.meca` and run `meca upgrade` with at least 1 GiB free on the state filesystem. The installer refreshes bundled prompts and skills and migrates supported session databases. Keep custom instructions in project `AGENTS.md` files or separate skills.

Cancellation rolls back the open database transaction. Completed migrations and a published executable can remain in place. Check the reported failure before retrying. Builds with a pinned release key also require a valid signature on `checksums.txt`.

[Conversation controls](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md) · [Setup and recovery](https://github.com/keonho-kim/m.e.ca/blob/main/docs/configuration.md) · [Server API](https://github.com/keonho-kim/m.e.ca/blob/main/docs/server.md) · [Release verification](https://github.com/keonho-kim/m.e.ca/blob/main/docs/releases.md)
