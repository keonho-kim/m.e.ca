# Trace a change across boundaries
<!-- uses: refactoring modules API integration -->

Start from a concrete outcome. For example, importing a file can involve parsing, enforcing a business rule, accepting records and reporting the result. Define what the caller sees if the last row is invalid.

- For a small utility, put argument parsing and exit codes at the entry point. Put validation and conversion in a pure function. Keep file handles and writes with the code that opens them.
- If two entry points must apply the same rule, share the rule. Keep formatting and transport decisions with each caller. Avoid a general service layer that only forwards arguments.
- When a state transition spans owners, identify the source of truth and the commit point. Distinguish queued, committed and delivered. After interruption, look up the committed result before retrying side effects.
- If replacing a subsystem, list its real consumers. Change the narrow contract first, verify the connected path and remove the old path when it has no remaining consumer.

## Compare costs

For a stream of N records and a page size P, materializing every record keeps roughly N records live. A paged reader can keep roughly P live only if its consumers release prior pages. Check retained references, ordering, cancellation and what happens to an incomplete page.

Use [data structures](algorithms/data-structures.md) for lookup and update costs. For the implementation of durable commits, consult `meca:backend` with `references/storage/transactions.md`.
