# Technology selection for a service
<!-- keywords: stack foundation framework language deployment technology choices -->
<!-- uses: new project stack selection deployment -->

Start with the user's explicit choices and the project's supported toolchain. Inspect the runtime, deployment target, versions, operating constraints and existing data. Fix the requirements before comparing technologies.

1. Eliminate candidates that cannot meet mandatory access controls, data integrity, accessibility, licensing, maintenance, recovery or runtime limits. Verify uncertain support from current primary documentation.
2. Estimate active users, payload sizes, peak reads and writes, latency, allowed staleness, memory and outage tolerance. State uncertain assumptions. A familiar product name describes an experience and does not establish its traffic.
3. Compare the smallest viable candidates using the same representative operation. Include operational ownership, update policy, backups, observability, migration cost and the easiest way to remove the choice.
4. Select a default and explain the decisive constraint in the preflight. Ask only when an unresolved requirement changes what is safe to build. Treat future scale as a trigger to revisit the choice.

## Practical starting points

| Workload | Start with | Reconsider when |
| --- | --- | --- |
| Read-mostly published content | Static output, validators and small interactive regions | Per-request access or frequent updates change the result |
| Single-host transactional state | One process and a local transactional store | Independent writers or multiple hosts require coordination |
| Shared mutable records | One authority, local transactions and indexed queries | Contention or isolation exceeds measured capacity |
| Large immutable payloads | [Streaming](streaming.md), staged storage and bounded transforms | Repeated transfer or geography justifies edge caching |
| Many readers of shared updates | Indexed reads and bounded [aggregation](fan-out.md) | Read amplification or hot keys exceed targets |
| Deferred effects | A durable job and an idempotent worker | Multiple subscribers or replay justify [messaging](messaging.md) infrastructure |

For example, measure the oldest pending job and the peak decoded bytes per worker before increasing concurrency. If memory is already saturated, reduce buffer sizes or batch width before adding workers.

See [module design](module-design.md), [evolution](evolution.md) and [execution budgets](execution.md).
