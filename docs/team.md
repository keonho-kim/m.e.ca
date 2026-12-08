# Team mode

Teams let agents share a project, public discussion and assigned scopes while retaining private conversations and context. All distributions support teams.

- [TUI](usage.md) · [Execution boundaries](execution-boundary.md).

## Startup and membership

```text
!team
Split API implementation and testing, then review the combined result.
```

- Toggle through TUI `!team`, WebUI controls/settings or API `setSettings:{sessionId,team:true|false}`. Save per conversation; active work adopts changes on its next request.
- Start with two private sessions sharing project/model connections. Invitations and recovery follow request budgets and resources; server `--concurrency` limits user requests.
- Before inviting, read team state/discussion, coordinate with peers and select immediately actionable, unassigned independent work.
- `tools.add_team_member.domain` is a reusable work key; pass an existing proposal sequence as `work_ref`.
- Keys/proposal references overlapping owners or pending invitations return existing state. Invitations appear in public discussion.

## Development workflow

- Agree on requirements, scopes, shared contracts and dependencies in public discussion.
- `tools.set_work.domains` lists work keys and confirmed `work_ref` values; one participant may own multiple domains. Omission retains assignments, an empty array releases them, and `paths` identifies file-change scope.
- Assign shared-boundary/dependency owners; share changes, failures and validation outcomes.

## Discussion and tools

```javascript
return await tools.list_team_members({});
```

- Team `tools.*` calls inside `codemode` share ordinary approval, storage and return contracts.
- Fallback output uses persisted results without repeating assignments, messages or invitations.
- `tools.leave_team` ends execution; do not place follow-up work after it.
- Public speech retains author/provenance; `reply_to` links answers and `mentions` identifies peers to notify. Speech is separate from assignments, execution and user approval.
- Private Thinking/model context never enters the public discussion stream. Read peers' changes/progress/results to avoid duplicate work.
- Host-enabled server requests freeze app context for the request and its peers. Private execution calls carry the participant identity independently of public discussion. [External hosts](host.md#model-selection-and-request-context).
- [Host functions](tools.md#tool-catalog) · [Return and termination](codemode.md).

## Shared project and approval

- Coordinate overlapping files/paths at execution; reconsider stale, unexecuted candidates.
- Independent work may run concurrently. Installation, builds and shell effects on shared resources require team coordination.
- Projects are not OS isolation. File, shell and outbound operations retain the [ordinary approval policy](execution-boundary.md).

## Termination and resumption

- Check active commands, feedback and results before leaving.
- Stops, budgets and errors retain confirmed partial results without replaying uncertain effects.
- The last participant may publish once peers are committed to leaving; request termination still waits for every participant's cleanup.
- Cleanup failure retains a published answer and marks the request failed.
- Resumption restores team selection and participant records; new work uses the new request and current project state.

## Presentation

- Attribute public answers, work and tool results to their author.
- Keep retries, skill notices and completion statistics distinct from answers; joins/departures are control data.
- Aggregate actual reported tokens and supported costs.
- The TUI header shows the most recently started active participant and its call rate. Team completion TPS is measured output tokens divided by summed call time.
- [Usage aggregation](usage.md#presentation-and-usage).

## Prompts and storage

- Team system prompts own shared work/collaboration rules. The common development skill and team references own domain boundaries, contracts and integration checks.
- Persist user conversation, shared records and private participant databases as one session group. Shared originals use references.
- [Saved-memory scope](memory.md#index-lifecycle-and-team-scope) follows each participant's private context and received public evidence. Shared-room reads, public writes and process admission remain contention boundaries.
- Backups include the user DB and team subdirectory. [Prompts](configuration.md#prompts-and-compaction) · [Backups](configuration.md#session-storage-and-restoration).

## Resource management

| Resource | Budget/behavior |
| --- | --- |
| Model calls/time | Shared user-request budget |
| Model-facing overview | UTF-8 256KiB; prioritize active participants, work references and commands |
| Public inbox | 16MiB text/images; one larger original is allowed in an otherwise empty batch |
| Shared cache | 2MiB including images/collaboration metadata |
| Changed-path tracking | Release detail before 1MiB; recheck current files for old decisions |

- Read truncated overviews through `tools.list_team_members` and `tools.read_team_messages`.
- Assemble overviews on demand and release derived results while waiting after a response.
- Invitations reserve the first model call while leaving existing participants a next-decision budget.
- Defer on budget/memory pressure; return reservations when joining is cancelled or execution ends before the first call.
- When every remaining call is reserved, existing members wait for release, consumption or cancellation. Idle members refresh public records on resumption.
- Independent private-session preparation may run concurrently; recheck instructions and assignments before joining. If a peer takes the work meanwhile, release unused resources/reservations.
- [Resource status](memory.md#inspect-current-resources) reports each participant's context and current shared-call availability; admission remains authoritative as peers reserve or consume calls.
- [Execution budgets](configuration.md#automatic-approval-and-execution-budgets) · [Implementation](optimization-strategies.md#team-execution-and-shared-records).
