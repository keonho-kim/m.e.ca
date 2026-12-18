# Swarm scheduling, live progress and Code Mode diagnostics

Swarm starts ready assignments while the parent is still generating a response. The parent can work on shared files, report partial results and assign follow-up work as children finish.

## Upgrade

Stop MECA, back up `~/.meca` and run `meca upgrade`. Keep at least 1 GiB free on the state filesystem. Installation refreshes bundled prompts and skills and migrates supported sessions. Save custom instructions before upgrading.

All distributions include Microsoft TypeScript 7 and QuickJS. First use requires write and execute access under `~/.meca/runtime/`. No separate Node.js or TypeScript installation is required.

## Coordinate Swarm work

- Customize the parent in `~/.meca/prompts/swarm/system.md`. Each child uses its own Single or Team profile.
- Give `delegate` a relative project `root` and a separate `scope` for each writer. MECA creates those directories. Child paths are relative to the assigned scope. Independent Single sessions can write in parallel. Overlapping directories wait for their current owner.
- Use `after` for dependencies within a batch and `from` to hand off a finished assignment. New assignments default to Single. Objectives and reports have no separate Swarm length limit. Shared request and resource limits still apply.
- The parent can edit common files outside reserved scopes. If a child has no scope, the parent waits for it before using Code Mode. Parent shell commands and external tools wait until all children settle.

## Follow progress in the terminal and WebUI

- Each assignment has one activity row that updates in place. The parent and children show their own streamed response sizes when available. A quiet stream is flagged after 30 seconds.
- Turn off **Fold thinking** with **Ctrl+G** to see the parent's reasoning as it arrives. Press **F2** to focus the board or return to chat.
- Terminal `!config` and WebUI execution details separate model-slot wait time from request preparation. These intervals can overlap across calls. API clients can read `receivedBytes`, `modelWaitMillis` and `preparationMillis` in request statistics.

## Update custom Code Mode calls

- Use `tools.shell(command, stdin)` with an optional second string. Replace calls that pass an options object. Remove `reason` from shell and file operations. Use `"$MECA_SCRATCH"` for temporary shell files. MECA creates it on demand and removes it at the end of the run.
- TypeScript reports related errors together before any tool runs. Inline callbacks on dynamic values such as `JSON.parse(text).map(item => item.name)` can omit parameter annotations. Tool arguments remain checked.
- Successful large file changes can appear in model context as short receipts. The journal retains the original script. Check completed effects before retrying a runtime failure.

[Swarm mode](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md#swarm-mode) · [Code Mode](https://github.com/keonho-kim/m.e.ca/blob/main/docs/codemode.md) · [Upgrade and recovery](https://github.com/keonho-kim/m.e.ca/blob/main/docs/cli.md#upgrade)
