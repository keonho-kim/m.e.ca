# TypeScript Code Mode, Team coordination and usage counters

MECA checks tool calls with Microsoft TypeScript 7 before QuickJS runs the script. A compilation error stops the entire script before it can change files or start commands. The model receives a diagnostic and source location when available. Runtime failures can still leave partial changes.

## Upgrade

Stop MECA, back up `~/.meca` and run `meca upgrade`. Keep at least 1 GiB free on the state filesystem. The installer updates the bundled prompts and skills and migrates supported sessions.

All distributions include the compiler. First use requires write and execute access under `~/.meca/runtime/`. No separate Node.js or TypeScript installation is required. Source builds need the [compiler generation step](https://github.com/keonho-kim/m.e.ca/blob/main/docs/development.md#source-builds).

## Update custom prompts and skills

- Submit one `codemode` call per model response with a single `code` argument. Run independent operations in parallel with `Promise.all`. If a response includes multiple Code Mode calls, none run.
- Use `tools.read(path)`, `tools.list(path)`, `tools.write(path, content)` and `tools.edit(path, oldText, newText)`. Each file call targets one path. Pass interpreter input through `tools.shell(command, {stdin: text})`.
- Discover skills with `tools.list_skills()`. Load a document with `const skill = await tools.load_skill("meca:backend", "cache")` and read a linked resource with `await tools.read_skill_file(skill.id, path)` in the same script. The topic is optional. A local path such as `"./guide"` also works as the first argument.

## Coordinate work and inspect failures

- Team peers have equal authority. They can claim files, wait for dependencies and hand off work with a plain reply. When peers split implementation and tests, the test author runs shared checks after handoff by default.
- The terminal and WebUI distinguish skipped calls from failures. Swarm reports the originating tool and exit code when available. Check completed operations before retrying.
- In the terminal, the shortcut bar follows focus. Press **F2** to focus the Swarm board or return to chat. Use **Tab** to switch lists and **End** to follow the latest activity.

## Read usage counters

- **TPS** shows the mean model rate. **Throughput** combines concurrent calls. The interfaces distinguish pending provider usage from measured averages.
- **Memory** includes MECA and its TypeScript compiler when the compiler is running at sampling time. Short compilations can finish between samples.
- API clients can read `throughputTps`, `averageTps`, `activeCalls` and `pendingUsage` from request statistics. Session totals include `sessionTps` when timing data is available.

[Code Mode](https://github.com/keonho-kim/m.e.ca/blob/main/docs/codemode.md) · [Usage counters](https://github.com/keonho-kim/m.e.ca/blob/main/docs/usage.md#reading-the-counters) · [API](https://github.com/keonho-kim/m.e.ca/blob/main/docs/server.md#common-commands) · [Upgrade and recovery](https://github.com/keonho-kim/m.e.ca/blob/main/docs/cli.md#upgrade)
