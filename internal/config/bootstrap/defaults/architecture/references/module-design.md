# Modular monolith and domain boundaries
<!-- keywords: module ownership transactions DDD bounded context aggregate clean hexagonal vertical slice -->
<!-- uses: business rules refactoring order processing inventory -->

Choose the smallest unit that can own a rule and enforce it. A modular monolith deploys as one process with explicit internal contracts. A folder per entity still leaves ownership unclear when every feature writes the same tables.

## Follow a use case

1. Trace a command from caller to durable result. Mark each read, decision, write and notification. Ask which facts must be consistent at commit.
2. In domain-driven design (DDD), a bounded context gives a term one meaning. An aggregate protects a specific invariant. A context may own many aggregates. A table, team or aggregate alone gives no reason to create a service.
3. Expose the command and result to callers. Keep private tables and types behind the owner. Draw the import arrows. Break a cycle by moving orchestration to the caller or passing the fact the consumer actually needs.

For example, Checkout asks Inventory to reserve stock against an order ID. Inventory alone enforces available quantity. Checkout owns the order state. Reporting consumes a projection and can tolerate delay. If reservation and order acceptance must be atomic in one database, let one use case own the transaction across both module calls.

## Choose the organizing constraint

| Pressure | Structure | Check |
| --- | --- | --- |
| A small CRUD workflow with one store | Layered handlers, rules and queries | Can the rule run without an HTTP request? |
| Features change separately across layers | Vertical slices grouped by use case | Does a refund change stay local while reusing the stock rule? |
| Several delivery channels or volatile adapters | Hexagonal or Clean Architecture with a consumer-owned port | Can a CLI invoke the same policy without importing the web or database framework? |

These choices can coexist. Introduce a seam where substitution, effects or test control require it. Reject a new layer that only forwards identical arguments.

Review the [dependency examples](https://learn.microsoft.com/en-us/dotnet/architecture/modern-web-apps-azure/common-web-application-architectures) and use [evolution](evolution.md) before splitting deployment.
