# Swarm, Team and Code Mode

Use `!swarm` in an idle conversation to delegate work to private Single and Team sessions. The terminal and WebUI show progress in the current chat. The parent returns one combined answer.

## Run and monitor assignments

- The parent submits one batch of two to eight assignments through `delegate` or `codemode`. Children handle tools and skill discovery, including skills named with `#`. The parent can resume earlier children and specify dependencies. A failed prerequisite blocks dependent work.
- The dashboard shows each assignment’s status, current tool and public progress. Waiting states distinguish dependencies, model capacity and memory pressure.
- With Swarm enabled, use `!config` to set `swarm_concurrency` from 1 to 8. The default is 4. This global setting applies to new requests. Single and Team each occupy one session slot.
- MECA shares up to four simultaneous model requests per process, including at most two local requests. Memory pressure can delay new assignments. Children share the request budget and leave the final model call for the parent.
- Finish or stop active work before switching Swarm off. Stopping cancels children and preserves completed file changes. Switching off restores the conversation’s Team preference.

## Work in Single and Team

- If the model tries to finish while a command is running, MECA waits for completion or new instructions without repeatedly querying the model.
- Team starts with two equal peers. They can inspect immediately and are prompted to split unassigned independent items in alternating order. A plain answer completes a contribution. The last peer reviews handoffs and reports to the user.
- Peers declare paths before editing. Team checks detected literal output redirects in simple commands against those paths. Arbitrary shell programs can have additional effects.

## Use tools and manage conversations

- Code Mode exposes functions through `tools.*`. Use `tools.load_skill(...)` inside `codemode`. Catalog search returns paths usable with `catalog.describe(path)` and `tools[path](args)`. Repeated identical lookups or failures can stop a request.
- Run `meca resume` to search, rename, pin or branch conversations. Branching copies text through a selected answer and leaves project files in place.
- Use `!config` for session information and execution settings. Use `!model` for model connections. The WebUI composer shows token usage and active assignments.
- Press Ctrl+K or Cmd+K in the WebUI composer to preview skill references or browse MCP tools, resources and prompts. Edit STDIO arguments as ordered rows or a JSON array. MCP input requests appear in arrival order and invalid form responses remain open for correction.

## Update API clients

Regenerate Protobuf bindings. Read structured rows from `state.assignments` and apply `swarm_changed.assignmentUpdate` in cursor order. Reload the session snapshot on an unknown row or a revision gap. Send changed execution preferences through `setSettings`. See the [server contract](https://github.com/keonho-kim/m.e.ca/blob/main/docs/server.md#common-commands).

## Protect credentials and upgrade

Set `MECA_CREDENTIAL_KEYRING=1` when saving credentials to protect newly created keys with the OS keyring. Preserve keyring access when moving or restoring state. Database backups alone cannot recover wrapped keys.

Stop MECA, back up `~/.meca` and run `meca upgrade` with at least 1 GiB free on the state filesystem. The installer refreshes bundled prompts and skills and migrates supported session databases. Keep custom instructions in project `AGENTS.md` files or separate skills.

Cancellation rolls back the open database transaction. Completed migrations and a published executable can remain in place. Check the reported failure before retrying. Builds with a pinned release key also require a valid signature on `checksums.txt`.

[Conversation controls](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md) · [Setup and recovery](https://github.com/keonho-kim/m.e.ca/blob/main/docs/configuration.md) · [Server API](https://github.com/keonho-kim/m.e.ca/blob/main/docs/server.md) · [Release verification](https://github.com/keonho-kim/m.e.ca/blob/main/docs/releases.md)
