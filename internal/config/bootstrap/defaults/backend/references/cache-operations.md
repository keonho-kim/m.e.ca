# Cache-aside implementation and stampede protection
<!-- keywords: caching TTL jitter stale while revalidate singleflight invalidation hot key dogpile -->
<!-- uses: catalog cache stampede flash sales availability -->

Specify the source, tolerated age, maximum retained bytes and fallback cost before implementing a cache. For pattern selection see `meca:architecture` and `references/caching.md`.

## Read a hot object

1. Resolve authorized scope. Key by tenant, audience, normalized request, representation and source generation where relevant. Avoid global entries for user-specific output.
2. Serve a fresh hit satisfying the minimum required revision. If soft expiry has passed and stale display is permitted, serve only within a hard age limit while one loader refreshes.
3. Coalesce misses by key. Recheck after acquiring loader ownership. Bound loaders, waiters, bytes and time. Let individual waiters cancel. Local singleflight still permits one load per process.
4. Read the authority with a deadline. Admit only values worth retaining. Apply TTL jitter within the freshness limit to spread expiry. Negative-cache proven absence briefly and invalidate on creation.
5. Before installation, reject a result older than the current generation. A writer can commit and invalidate while a miss is in flight. Follow the [stale-fill protocol](storage/cache-consistency.md).

## Fail without overwhelming the database

When a shared cache is slow, cap origin reads independently of request concurrency. Coalesce hot keys, defer optional fragments or reject excess work. Give required authorization checks a safe failure response. Use a [breaker](circuit-breaker.md) to stop repeated slow attempts.

Example — A flash sale may serve a bounded-stale product description. Price, stock and final eligibility are rechecked in the purchase transaction. A miss must never become an unlimited origin retry loop.

Inspect hit rate by bytes and requests, load amplification per key, evictions, stale age, memory and tail latency. Reproduce a cold burst, a slow fill racing a write and a full cache outage. See [Redis ownership](storage/redis.md) when using a shared instance.
