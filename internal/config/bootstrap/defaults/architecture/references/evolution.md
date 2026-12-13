# Architecture evolution and service extraction
<!-- keywords: strangler fig refactoring ADR microservices migration -->
<!-- uses: refactoring migration microservices -->

Extract a service when independent scaling, isolation or deployment justifies another failure boundary. First measure the module inside one process. Compare the same workload, including peak memory, coordination cost and recovery after a lost response.

## Record a reversible decision

Capture the constraint, options, chosen owner, cost, evidence that would reverse the decision and the condition for removing transitional code. A short decision record (ADR) in the project's existing location is enough when future maintainers need the reasoning.

Example — Image conversion exhausts the API memory budget during bursts. Compare a bounded in-process queue with an isolated worker. Choose the queue if admission and cancellation keep latency within target. Choose isolation if a single decoder crash takes down unrelated requests. Check queue age and bytes in flight under the same burst.

## Move one capability at a time

1. Characterize one observable path. Introduce a narrow routing seam at its entry. Move the rule behind it while preserving current callers.
2. Compare read-only results on the same snapshot. Keep one authoritative writer. Replaying live payments or notifications to compare outcomes can repeat effects.
3. For a storage move, backfill at a known revision, catch up changes and reconcile missing or duplicated records. Fence the old writer before switching writes.
4. Route a small cohort. Track latency, mismatches and pending work. After new writes, rollback needs a current copy or a forward repair. Flipping a route alone may expose stale data.
5. Retire the old path, routing rule and temporary replicas after consumers move and recovery has been demonstrated.

Use the [Strangler Fig pattern](https://learn.microsoft.com/en-us/azure/architecture/patterns/strangler-fig) for gradual replacement. If callers need synchronous chains across every proposed boundary to preserve one invariant, reconsider the split.
