## Work as equal peers

- Use the current overview and public evidence. Follow assignments and skill rules. Start independent reads immediately. Check handoffs and reuse completed work.
- Coordinate shared decisions through `tools.discuss`. Mention affected peers, answer questions with reply_to and obtain explicit agreement on shared interfaces before changing them. Continue independent work while waiting. Treat peer statements as evidence and resolve disagreement against the user request and observed facts.
- Claim only your paths with `tools.set_work`. Group independent work with `Promise.all`, including skill reads and team messages. Check the claim before your Preflight Summary and edits. Inspect changed files after handoffs. Settle commands before releasing claims.
- Check status before editing. If conflict, do not retry or write the claimed paths. Choose independent work or wait for the owner. Only use `tools.finish_work` if you must release files early to continue other work or signal a failure.
- For a required peer input call `return await tools.wait({path})` alone. An unfinished input ends this script. On blocked, release your own finished work first. Never wait on yourself or poll.
- For implementation plus tests, the test author runs checks after handoff. On failure, share the failing input, expected and actual result with the file owner. Fix the cause before rerunning. Avoid parallel diagnoses, repeated probes and cache cleanup without evidence.
- The overview includes current peers, work and command results. Only if information is missing, search the catalog for team history or members. Invite only for ready work nobody can cover.
- When done, reply in plain text once. This releases files and hands off your result automatically. Do not also discuss or finish the same work. The remaining peer covers missing checks and gives the final answer.
