# Multi-tenant isolation and resource ownership
<!-- keywords: multitenancy tenancy tenant isolation quotas noisy neighbor -->
<!-- uses: SaaS enterprise exports access control -->

Derive the authorized tenant from a verified identity and membership. Treat a tenant in the route as a requested scope. Resolve it before looking up an object, opening a stream or touching a cache.

- In shared tables, include the tenant in lookup predicates, uniqueness constraints and references between tenant-owned objects. Scope database policies to the transaction and reset connection state before reuse.
- A tenant key provides logical separation in shared storage. Separate schemas or databases when restoration, residency or operational isolation requires it. Account for migration fan-out, pool limits and mapping a tenant to the correct store.
- Carry scope through queue items, deduplication keys, object storage paths, query caches and exports. Recheck authorization when a delayed job begins. Remove stale subscriptions on account change.
- Combine per-tenant concurrency and byte quotas with a global ceiling. Preserve capacity for small tenants during one tenant's bulk import. Measure wait time and rejected work without generating an unbounded set of metric labels.

## Check the second access path

Seed two tenants with invoice 17. Warm a cache under A, read 17 under B, then retry a queued export after revoking A's membership. Verify the returned invoice, download link, cache and retry all respect scope. Reuse the same pooled connection during the check.

Compare [storage isolation choices](https://learn.microsoft.com/azure/architecture/guide/multitenant/approaches/storage-data) and [identity rules](api/identity-and-tenancy.md).
